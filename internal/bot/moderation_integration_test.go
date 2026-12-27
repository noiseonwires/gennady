// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2025 Kirill aka Noiseonwires
package bot

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"gennadium/internal/config"
	"gennadium/internal/database"
	"gennadium/internal/i18n"

	tgbotapi "gennadium/internal/telegram"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testMessage builds a minimal inbound message in the given chat from the given
// user with the given text - enough for the moderation/auto-action helpers.
func testMessage(chatID int64, userID int64, messageID int, text string) *tgbotapi.Message {
	return &tgbotapi.Message{
		MessageID: messageID,
		Chat:      tgbotapi.Chat{ID: chatID, Type: "supergroup"},
		From:      &tgbotapi.User{ID: userID, FirstName: "Test", Username: "tester"},
		Text:      text,
	}
}

// --- matchModerationRules (pure rule dispatch) --------------------------------

func TestMatchModerationRules(t *testing.T) {
	b, _ := newMockBot(t)
	b.config.AI.ContentModeration.Rules = []config.ModerationRule{
		{Trigger: "спам", Action: "report", Description: "spam"},
		{Trigger: "мат", Action: "warn", Description: "profanity"},
		{Trigger: "мат", Action: "report", Description: "profanity report"},
	}

	// First line "мат" matches both "мат" rules in declaration order.
	matched, details := b.matchModerationRules("мат\nthis is the reason")
	require.Len(t, matched, 2)
	assert.Equal(t, "warn", matched[0].Action)
	assert.Equal(t, "report", matched[1].Action)
	assert.Equal(t, "this is the reason", details)

	// "нет" matches nothing.
	matched, _ = b.matchModerationRules("нет")
	assert.Empty(t, matched)

	// Empty response -> nothing.
	matched, _ = b.matchModerationRules("   ")
	assert.Empty(t, matched)
}

func TestMatchModerationRules_LegacyBanNormalized(t *testing.T) {
	b, _ := newMockBot(t)
	b.config.AI.ContentModeration.Rules = []config.ModerationRule{
		{Trigger: "bad", Action: "ban"}, // legacy "ban" -> "mute"
	}
	matched, _ := b.matchModerationRules("bad")
	require.Len(t, matched, 1)
	assert.Equal(t, config.ModerationActionMute, matched[0].Action)
}

func TestMatchContentSecurityRules(t *testing.T) {
	b, _ := newMockBot(t)
	b.config.AI.ContentModeration.Rules = []config.ModerationRule{
		{Trigger: "content-security", Action: "report", Description: "cs"},
		{Trigger: "спам", Action: "report"},
	}
	matched := b.matchContentSecurityRules()
	require.Len(t, matched, 1)
	assert.Equal(t, "report", matched[0].Action)
}

// --- analyzeMessageContentWith{Light,Full}Model via transport -----------------

func moderationConfig(b *Bot) {
	b.config.AI.Enabled = true
	b.config.AI.ContentModeration.Enabled = true
	b.config.AI.ContentModeration.Prompt = config.PromptPair{
		System: "system {{chat_rules}} {{user_profile}} {{reply_to}}",
		User:   "analyze {{message}}",
	}
	b.config.AI.FullModel = fullModelConfigs()
	b.config.AI.LightModel = fullModelConfigs()
	b.config.AI.ContentModeration.Rules = []config.ModerationRule{
		{Trigger: "мат", Action: "warn", Description: "profanity"},
	}
	b.config.Moderation.ChatIDs = config.ChatIDList{IDs: []int64{-100}}
}

func TestAnalyzeMessageContentWithLightModel_Match(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"мат\nprofanity detected"}}]}`))
	})
	moderationConfig(b)

	rules, details, err := b.analyzeMessageContentWithLightModel("bad text", 7, -100, "")
	require.NoError(t, err)
	require.Len(t, rules, 1)
	assert.Equal(t, "warn", rules[0].Action)
	assert.Equal(t, "profanity detected", details)
}

func TestAnalyzeMessageContentWithFullModel_NoMatch(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"нет"}}]}`))
	})
	moderationConfig(b)

	rules, _, err := b.analyzeMessageContentWithFullModel("clean text", 7, -100, "")
	require.NoError(t, err)
	assert.Empty(t, rules)
}

func TestAnalyzeMessageContent_Disabled(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {})
	b.config.AI.ContentModeration.Enabled = false
	_, _, err := b.analyzeMessageContentWithLightModel("x", 7, -100, "")
	require.Error(t, err)
}

func TestAutomaticWarningReceivesLightAndFullVerdicts(t *testing.T) {
	call := 0
	var paths []string
	b, tg, rt := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		call++
		paths = append(paths, r.URL.Path)
		content := `мат\nlight reason`
		if call == 2 {
			content = `мат\nfull reason`
		} else if call == 3 {
			content = "warning"
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"` + content + `"}}]}`))
	})
	moderationConfig(b)
	b.config.AI.LightModel.Configs[0].DeploymentName = "light-model"
	b.config.AI.FullModel.Configs[0].DeploymentName = "full-model"
	useFull := false
	b.config.AI.ContentModeration.WarningUseFullModel = &useFull
	b.moderatedMsgs = make(map[string]time.Time)
	b.config.AI.ContentModeration.WarningPrompt = config.PromptPair{
		System: "light={{light_verdict}}",
		User:   "full={{full_verdict}} decision={{moderation_verdict}}",
	}
	message := testMessage(-100, 7, 55, "bad text")
	mc := b.newInboundContext(message, false)
	mc.Enhanced = message.Text

	assert.True(t, b.analyzeMessage(mc))
	assert.Equal(t, []string{
		"/openai/deployments/light-model/chat/completions",
		"/openai/deployments/full-model/chat/completions",
		"/openai/deployments/light-model/chat/completions",
	}, paths)
	require.Len(t, tg.SentMessages, 1)
	assert.Contains(t, rt.last().Body, `light=мат\nlight reason`)
	assert.Contains(t, rt.last().Body, `full=мат\nfull reason`)
	assert.Contains(t, rt.last().Body, `decision=мат\nfull reason`)
}

func TestAutomaticWarningReplacesFilteredMessageWithSafetyFlags(t *testing.T) {
	for _, fullFiltered := range []bool{false, true} {
		t.Run(map[bool]string{false: "light filtered full confirms", true: "full filtered"}[fullFiltered], func(t *testing.T) {
			calls := 0
			b, tg, rt := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if (!fullFiltered && calls == 1) || (fullFiltered && calls == 2) {
					w.WriteHeader(http.StatusBadRequest)
					_, _ = w.Write([]byte(`{"error":{"code":"content_filter","innererror":{"content_filter_result":{"violence":{"filtered":true,"severity":"high"}}}}}`))
					return
				}
				if calls < 3 {
					_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"мат\nspecific reason"}}]}`))
					return
				}
				_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"warning"}}]}`))
			})
			moderationConfig(b)
			b.moderatedMsgs = make(map[string]time.Time)
			b.config.AI.ContentModeration.Rules = append(b.config.AI.ContentModeration.Rules,
				config.ModerationRule{Trigger: ContentSecurityTrigger, Action: "warn"})
			b.config.AI.ContentModeration.WarningPrompt = config.PromptPair{
				System: "{{message}} {{moderation_verdict}}",
				User:   "{{user_message}} {{light_verdict}} {{full_verdict}}",
			}
			message := testMessage(-100, 7, 55, "original blocked content")
			mc := b.newInboundContext(message, false)
			assert.True(t, b.analyzeMessage(mc))
			assert.Equal(t, 3, calls, "the warning must not first retry the original blocked text")
			require.Len(t, tg.SentMessages, 1)
			assert.NotContains(t, rt.last().Body, "original blocked content")
			assert.Contains(t, rt.last().Body, "violence: high")
			assert.NotContains(t, rt.last().Body, "{{")
		})
	}
}

func TestAutomaticWarningPersistsLabelOnlyVerdict(t *testing.T) {
	b, _, rt := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"мат"}}]}`))
	})
	moderationConfig(b)
	b.moderatedMsgs = make(map[string]time.Time)
	b.config.AI.ContentModeration.WarningPrompt = config.PromptPair{User: "{{moderation_verdict}}"}
	message := testMessage(-100, 7, 55, "bad text")

	assert.True(t, b.analyzeMessage(b.newInboundContext(message, false)))
	assert.Contains(t, rt.last().Body, "мат")
	stored, err := b.db.GetMessageInfo(55, -100)
	require.NoError(t, err)
	assert.Equal(t, "мат", stored.ModerationReason)
	assert.Equal(t, "мат", warningVerdictsFromMessage(stored).Decision)
}

func TestAutomaticWarningNewUserContentFilterUsesSafetyFlags(t *testing.T) {
	calls := 0
	b, _, rt := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 2 {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":"content_filter","innererror":{"code":"ResponsibleAIPolicyViolation","content_filter_result":{"hate":{"filtered":true,"severity":"medium"},"jailbreak":{"detected":false,"filtered":false},"self_harm":{"filtered":false,"severity":"safe"},"sexual":{"filtered":false,"severity":"safe"},"violence":{"filtered":false,"severity":"safe"}}}}}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"ok"}}]}`))
	})
	moderationConfig(b)
	b.moderatedMsgs = make(map[string]time.Time)
	b.config.AI.ContentModeration.FullModelFirstMessages = 1
	b.config.AI.ContentModeration.Rules = []config.ModerationRule{{Trigger: ContentSecurityTrigger, Action: "warn"}}
	b.config.AI.ContentModeration.WarningPrompt = config.PromptPair{
		System: "{{moderation_verdict}}",
		User:   "{{message}}\n{{user_message}}",
	}

	assert.True(t, b.analyzeMessage(b.newInboundContext(testMessage(-100, 7, 55, "original blocked content"), false)))
	assert.Equal(t, 3, calls)
	var request struct{ Messages []Message }
	require.NoError(t, json.Unmarshal([]byte(rt.last().Body), &request))
	require.Len(t, request.Messages, 2)
	assert.Contains(t, request.Messages[0].Content, ContentSecurityTrigger+"\n")
	assert.Contains(t, request.Messages[0].Content, "hate: medium")
	assert.Contains(t, request.Messages[0].Content, "not to moderate the message again")
	assert.Contains(t, request.Messages[0].Content, "Only filtered categories indicate a safety-filter violation")
	assert.Contains(t, request.Messages[1].Content, "hate: medium")
	assert.NotContains(t, rt.last().Body, "original blocked content")
}

func TestManualWarningUsesStoredModerationContext(t *testing.T) {
	for _, source := range []string{"telegram", "web"} {
		for _, filtered := range []bool{false, true} {
			t.Run(source+map[bool]string{false: "/text", true: "/filtered"}[filtered], func(t *testing.T) {
				b, _, rt := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
					_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"warning"}}]}`))
				})
				b.config.AI.Enabled = true
				b.config.AI.FullModel = fullModelConfigs()
				b.config.Moderation.ChatIDs = config.ChatIDList{IDs: []int64{-100}}
				b.config.AI.ContentModeration.WarningPrompt = config.PromptPair{
					System: "{{moderation_verdict}}",
					User:   "{{message}}\n{{user_message}}",
				}
				text := "original message"
				if filtered {
					text = contentPolicyPlaceholder
				}
				require.NoError(t, b.db.StoreMessageInfo(&database.MessageInfo{
					MessageID: 55, ChatID: -100, UserID: 7, Text: text,
					ModerationReason: "specific moderation reason", ExtraInfo: "violence: high", Timestamp: time.Now(),
				}))
				if source == "web" {
					require.NoError(t, b.WebWarnUser(7, -100, 55, 1, "Admin"))
				} else {
					b.handleWarningAction(testCallbackQuery(1, -100, 55, "warn_-100_55_7_0"), []string{"warn", "-100", "55", "7", "0"})
				}
				require.NotNil(t, rt.last())
				var request struct{ Messages []Message }
				require.NoError(t, json.Unmarshal([]byte(rt.last().Body), &request))
				assert.Contains(t, request.Messages[0].Content, "specific moderation reason\n\n")
				if filtered {
					assert.Contains(t, request.Messages[1].Content, "violence: high")
					assert.NotContains(t, rt.last().Body, contentPolicyPlaceholder)
				} else {
					assert.Contains(t, request.Messages[1].Content, "original message")
					assert.NotContains(t, request.Messages[1].Content, "violence: high", "unrelated extra_info must not replace the message")
				}
			})
		}
	}
}

func TestWarningVerdictsFromFilteredMessageWithoutFlags(t *testing.T) {
	for _, placeholder := range []string{i18n.T("filter.content_removed"), contentPolicyPlaceholder} {
		verdicts := warningVerdictsFromMessage(&database.MessageInfo{Text: placeholder})
		assert.NotEmpty(t, verdicts.ContentFilterDetails)
		assert.Equal(t, i18n.T("mod.content_security_details"), verdicts.ContentFilterDetails)
	}
}

// --- auto-moderation actions (assert recorded telegram calls) -----------------

func TestAutoModerateDelete(t *testing.T) {
	b, tg := newMockBot(t)
	b.config.Admin.ChatID = -999
	rule := &config.ModerationRule{Trigger: "мат", Action: "delete", Description: "profanity"}

	b.autoModerateDelete(testMessage(-100, 7, 55, "bad"), "bad", false, rule, true)

	// Message was deleted via the port.
	require.Len(t, tg.DeletedIDs, 1)
	assert.Equal(t, [2]int64{-100, 55}, tg.DeletedIDs[0])
	// Action logged.
	actions, err := b.db.GetRecentActions(10)
	require.NoError(t, err)
	require.NotEmpty(t, actions)
	assert.Equal(t, "delete", actions[0].ActionType)
}

func TestAutoModerateWarn(t *testing.T) {
	b, tg := newMockBot(t)
	b.config.Admin.ChatID = -999
	// No warning prompt -> falls back to static warn text.
	rule := &config.ModerationRule{Trigger: "мат", Action: "warn", Description: "profanity"}

	b.autoModerateWarn(testMessage(-100, 7, 55, "bad"), "bad", rule, true)

	// A warning reply was sent to the source chat.
	require.NotEmpty(t, tg.SentMessages)
	var sentToChat bool
	for _, m := range tg.SentMessages {
		if m.ChatID == -100 && m.ReplyToMessageID == 55 {
			sentToChat = true
		}
	}
	assert.True(t, sentToChat, "expected a warning reply in the source chat")

	// Warning recorded in DB.
	has, err := b.db.HasWarningForMessage(7, 55)
	require.NoError(t, err)
	assert.True(t, has)
}

func TestAutoModerateReport(t *testing.T) {
	b, tg := newMockBot(t)
	b.config.Admin.ChatID = -999
	b.config.Moderation.ChatIDs = config.ChatIDList{IDs: []int64{-100}}
	rule := &config.ModerationRule{Trigger: "спам", Action: "report", Description: "spam"}

	b.autoModerateReport(testMessage(-100, 7, 55, "spammy"), "spammy", false, rule, nil, "AI reasoning", true)

	// A reaction was set and a report card was sent to the admin chat.
	require.NotEmpty(t, tg.Reactions)
	var sentToAdmin bool
	for _, m := range tg.SentMessages {
		if m.ChatID == -999 {
			sentToAdmin = true
		}
	}
	assert.True(t, sentToAdmin, "expected a moderation card in the admin chat")
}

func TestNotifyAutoAction_RespectsNotifyAdmin(t *testing.T) {
	b, tg := newMockBot(t)
	b.config.Admin.ChatID = -999

	off := false
	ruleOff := &config.ModerationRule{Trigger: "x", NotifyAdmin: &off}
	b.notifyAutoAction(ruleOff, "should not send", true)
	assert.Empty(t, tg.SentMessages)

	on := true
	ruleOn := &config.ModerationRule{Trigger: "x", NotifyAdmin: &on}
	b.notifyAutoAction(ruleOn, "should send", true)
	require.Len(t, tg.SentMessages, 1)
	assert.Equal(t, int64(-999), tg.SentMessages[0].ChatID)
}

func TestBotActionContext(t *testing.T) {
	b, _ := newMockBot(t)
	b.botSelf.Username = "thebot"
	ctx := b.botActionContext(testMessage(-100, 7, 55, "x"))
	assert.Equal(t, int64(7), ctx.userID)
	assert.Equal(t, int64(-100), ctx.chatID)
	assert.Equal(t, 55, ctx.messageID)
	assert.Equal(t, b.botSelf.ID, ctx.adminID)
	assert.Equal(t, "thebot", ctx.adminName)
}
