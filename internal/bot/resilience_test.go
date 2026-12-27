// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2025 Kirill aka Noiseonwires
package bot

import (
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gennadium/internal/config"
	"gennadium/internal/telegram"

	tgbotapi "gennadium/internal/telegram"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests cover graceful degradation when external services fail mid-pipeline.

// A transient (non-content-filter) AI error must not lose the message and must
// not trigger any moderation action.
func TestResilience_AITransientError_RecordedNotActioned(t *testing.T) {
	b, tg, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"boom"}`))
	})
	moderationConfig(b)
	b.moderatedMsgs = make(map[string]time.Time)

	b.handleMessage(testMessage(-100, 7, 55, "anything"), false)

	stored, err := b.db.GetMessageInfo(55, -100)
	require.NoError(t, err)
	require.NotNil(t, stored, "a transient AI error must not lose the message")
	assert.Empty(t, tg.DeletedIDs, "a transient AI error must not trigger an action")
	assert.Empty(t, tg.Restrictions)
}

// When the image can't be downloaded/analyzed, enhancement falls back to the raw
// caption so the message is still moderated on its actual text.
func TestResilience_ImageDownloadFailure_FallsBackToRawText(t *testing.T) {
	b, tg := newMockBot(t)
	b.config.Moderation.ChatIDs = config.ChatIDList{IDs: []int64{-100}}
	b.config.AI.Enabled = true
	b.config.AI.ContentModeration.VisionEnabled = true
	tg.GetFileFunc = func(fileID string) (telegram.File, error) {
		return telegram.File{}, fmt.Errorf("download boom")
	}

	msg := testMessage(-100, 7, 55, "")
	msg.Caption = "raw caption text"
	msg.Photo = []tgbotapi.PhotoSize{{FileID: "abc"}}
	mc := b.newInboundContext(msg, false)

	b.stageEnhance(mc)

	assert.Equal(t, "raw caption text", mc.Enhanced, "on image failure the raw caption is used for moderation")
	assert.False(t, mc.Flagged)
}

// A failed link extraction degrades quietly: no summary is posted and nothing
// panics.
func TestResilience_LinkExtractionFailure_WebSearchFallback(t *testing.T) {
	for _, tt := range []struct {
		name, response string
		enabled        bool
		minLength      int
		wantPost       bool
	}{
		{name: "disabled"},
		{name: "repost found", enabled: true, response: webSearchSuccessResponse, wantPost: true},
		{name: "nothing found", enabled: true, response: strings.Replace(webSearchSuccessResponse, "Current answer.", "NOT_FOUND", 1)},
		{name: "citations do not count toward minimum", enabled: true, response: webSearchSuccessResponse, minLength: 25},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var searchCalls atomic.Int32
			b, tg, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/responses") {
					searchCalls.Add(1)
					_, _ = w.Write([]byte(tt.response))
					return
				}
				w.WriteHeader(http.StatusInternalServerError)
			})
			b.config.Moderation.ChatIDs = config.ChatIDList{IDs: []int64{-100}}
			b.config.AI.Enabled = true
			b.config.AI.LinkSummaries.Enabled = true
			b.config.AI.LinkSummaries.WebSearchFallbackEnabled = tt.enabled
			b.config.AI.LinkSummaries.MinSummaryLength = tt.minLength
			b.config.AI.LightModel = fullModelConfigs()
			b.config.AI.LightModel.Configs[0].UseForWebSearch = true

			msg := testMessage(-100, 7, 55, "check https://93.184.216.34/article")
			assert.Equal(t, tt.wantPost, b.extractAndStoreLinksContent(msg))
			if tt.enabled {
				assert.EqualValues(t, 1, searchCalls.Load())
			} else {
				assert.Zero(t, searchCalls.Load())
			}
			if tt.wantPost {
				require.Len(t, tg.SentMessages, 1)
				assert.Contains(t, tg.SentMessages[0].Text, "Current answer.")
				assert.Contains(t, tg.SentMessages[0].Text, "https://example.com/source")
			} else {
				assert.Empty(t, tg.SentMessages)
			}
		})
	}
}

func TestResilience_ShortLinkSummaryTriesNextModel(t *testing.T) {
	const boundarySummary = "\u0410\u0411\u0412\u0413\u0414\u0415\u0416\u0417\u0418\u041a"
	for _, tt := range []struct {
		name, secondReply, wantPost string
		searchEnabled               bool
		wantSearch                  int32
	}{
		{name: "next model meets minimum", secondReply: boundarySummary, wantPost: boundarySummary, searchEnabled: true},
		{name: "all models too short", secondReply: "Empty"},
		{name: "web search after models exhausted", secondReply: "Empty", wantPost: "Current answer.", searchEnabled: true, wantSearch: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var modelCalls, searchCalls atomic.Int32
			page := strings.Repeat("a", 738268)
			b, tg, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.URL.Path == "/v3/analyze":
					_, _ = fmt.Fprintf(w, `{"objects":[{"title":"Thread","text":%q}]}`, page)
				case strings.Contains(r.URL.Path, "/deployments/gpt-test/chat/"):
					modelCalls.Add(1)
					_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"   Empty   "}}]}`))
				case strings.Contains(r.URL.Path, "/deployments/gpt-second/chat/"):
					modelCalls.Add(1)
					_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, tt.secondReply)
				case strings.HasSuffix(r.URL.Path, "/responses"):
					searchCalls.Add(1)
					_, _ = w.Write([]byte(webSearchSuccessResponse))
				default:
					http.Error(w, "unexpected request path", http.StatusBadRequest)
				}
			})
			b.config.Moderation.ChatIDs = config.ChatIDList{IDs: []int64{-100}}
			b.config.AI.Enabled = true
			b.config.AI.LinkSummaries.Enabled = true
			b.config.AI.LinkSummaries.UseFullModel = true
			b.config.AI.LinkSummaries.LightModelThreshold = 8192
			b.config.AI.LinkSummaries.MinSummaryLength = 10
			b.config.AI.LinkSummaries.DiffbotAPIKey = "test"
			b.config.AI.LinkSummaries.WebSearchFallbackEnabled = tt.searchEnabled
			b.config.AI.LightModel = fullModelConfigs()
			b.config.AI.LightModel.Configs[0].UseForWebSearch = true
			second := fullModelConfig()
			second.DeploymentName = "gpt-second"
			b.config.AI.LightModel.Configs = append(b.config.AI.LightModel.Configs, second)

			msg := testMessage(-100, 7, 55, "check https://93.184.216.34/article")
			assert.Equal(t, tt.wantPost != "", b.extractAndStoreLinksContent(msg))
			assert.EqualValues(t, 2, modelCalls.Load())
			assert.Equal(t, tt.wantSearch, searchCalls.Load())
			if tt.wantPost == "" {
				assert.Empty(t, tg.SentMessages)
			} else {
				require.Len(t, tg.SentMessages, 1)
				assert.Contains(t, tg.SentMessages[0].Text, tt.wantPost)
			}
		})
	}
}
