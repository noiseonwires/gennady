// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2025 Kirill aka Noiseonwires
package bot

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"gennadium/internal/config"
	"gennadium/internal/database"
	"gennadium/internal/i18n"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateDailySummary_GroupsForumTopicsAndOmitsDeletedHistory(t *testing.T) {
	b, _, rt := newIntegrationBot(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"topic summary"}}]}`))
	})
	b.config.AI.Enabled = true
	b.config.AI.LightModel = fullModelConfigs()
	b.config.AI.DailySummary.Prompt = config.PromptPair{User: "{{messages}}"}
	b.recordTopicName(-100, 42, "Release planning")

	now := time.Now()
	for i := 1; i <= 12; i++ {
		topicID := []int{0, 42, 99}[(i-1)%3]
		require.NoError(t, b.db.StoreMessageInfo(&database.MessageInfo{
			ChatID: -100, MessageID: i, UserID: 7, Username: "alice", MessageThreadID: topicID,
			Text: fmt.Sprintf("conversation entry %02d", i), Timestamp: now,
		}))
	}
	removedParent := 2
	require.NoError(t, b.db.MarkMessageDeleted(removedParent, -100))
	require.NoError(t, b.db.StoreMessageInfo(&database.MessageInfo{
		ChatID: -100, MessageID: 13, UserID: 7, Username: "alice", MessageThreadID: 42,
		Text: "reply to removed parent", ReplyToMessageID: &removedParent, Timestamp: now,
	}))
	require.NoError(t, b.db.LogAction(&database.Action{ChatID: -100, MessageID: 3, ActionType: "delete", Timestamp: now}))

	summary, err := b.generateDailySummaryForChat(-100)
	require.NoError(t, err)
	assert.Equal(t, "topic summary", summary)
	body := rt.last().Body
	for _, heading := range []string{
		i18n.T("ai.daily_summary_topic_general"),
		i18n.Tf("ai.daily_summary_topic_named", 42, "Release planning"),
		i18n.Tf("ai.daily_summary_topic_unknown", 99),
	} {
		assert.Contains(t, body, heading)
	}
	assert.Contains(t, body, i18n.T("ai.daily_summary_topic_instruction"))
	assert.NotContains(t, body, "conversation entry 02")
	assert.NotContains(t, body, "conversation entry 03")
	assert.Contains(t, body, "reply to removed parent")
	assert.Less(t, strings.Index(body, "conversation entry 10"), strings.Index(body, "conversation entry 05"), "General entries appear together before the next topic")
}

func TestComposePlainMorningGreeting(t *testing.T) {
	b, _ := newMockBot(t)

	// All sections present.
	out := b.composePlainMorningGreeting("21°C clear", "Test Holiday", "Some event")
	assert.Contains(t, out, "🎉 Test Holiday")
	assert.Contains(t, out, "📅")
	assert.Contains(t, out, "Some event")
	assert.Contains(t, out, "🌤 21°C clear")

	// Minimal (no holiday/events/weather): still has the date line.
	out = b.composePlainMorningGreeting("", "", "")
	assert.NotEmpty(t, out)
	assert.NotContains(t, out, "🎉")
	assert.NotContains(t, out, "🌤")
}

func TestSendDailySummary_Disabled(t *testing.T) {
	b, tg := newMockBot(t)
	b.config.AI.DailySummary.Enabled = false
	b.sendDailySummary()
	assert.Empty(t, tg.SentMessages)
}

func TestSendMorningGreeting_Disabled(t *testing.T) {
	b, tg := newMockBot(t)
	b.config.AI.MorningGreeting.Enabled = false
	b.sendMorningGreeting()
	assert.Empty(t, tg.SentMessages)
}

func TestDailySummaryAdjustedTimestamp(t *testing.T) {
	b, _ := newMockBot(t)
	// Valid time -> a timestamp in the past relative to next run.
	b.config.AI.DailySummary.Time = "21:00"
	ts := b.dailySummaryAdjustedTimestamp()
	assert.False(t, ts.IsZero())

	// Invalid time -> fallback (now - 25h), still non-zero.
	b.config.AI.DailySummary.Time = "not-a-time"
	ts = b.dailySummaryAdjustedTimestamp()
	assert.False(t, ts.IsZero())
}
