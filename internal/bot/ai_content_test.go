// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2025 Kirill aka Noiseonwires
package bot

import (
	"strings"
	"testing"
	"time"

	"gennadium/internal/database"
	"gennadium/internal/i18n"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreativeReplyContext_HidesDeletedMessagesAndMarksVisibleModeration(t *testing.T) {
	b, _ := newMockBot(t)
	now := time.Now()
	first, deleted := 1, 2

	require.NoError(t, b.db.StoreMessageInfo(&database.MessageInfo{
		MessageID: 1, ChatID: -100, UserID: 5, Username: "alice", Text: "visible first message", Timestamp: now,
		ModerationReason: "recorded AI explanation",
	}))
	require.NoError(t, b.db.StoreMessageInfo(&database.MessageInfo{
		MessageID: 2, ChatID: -100, UserID: 5, Username: "alice", Text: "deleted parent text",
		ReplyToMessageID: &first, Timestamp: now,
	}))
	require.NoError(t, b.db.StoreMessageInfo(&database.MessageInfo{
		MessageID: 4, ChatID: -100, UserID: 5, Username: "alice", Text: "visible reply",
		ReplyToMessageID: &deleted, QuoteText: "deleted parent quote", Timestamp: now,
	}))
	require.NoError(t, b.db.LogAction(&database.Action{
		UserID: 5, ActionType: "delete", ChatID: -100, MessageID: 2, Timestamp: now,
	}))
	require.NoError(t, b.db.AddWarning(&database.Warning{
		UserID: 5, ChatID: -100, WarnedAt: now, MessageID: 1,
	}))
	require.NoError(t, b.db.LogAction(&database.Action{
		UserID: 5, ActionType: "mute", ChatID: -100, MessageID: 1, Timestamp: now,
	}))
	chain, entries := b.buildReplyChainFromMessageID(4, -100, nil, nil, 5)
	require.Len(t, entries, 2)

	recent, err := b.db.GetRecentMessagesWithUsernames(-100, 3, 0)
	require.NoError(t, err)
	user, err := b.db.GetRecentUserMessages(5, -100, 5, 3)
	require.NoError(t, err)
	for _, section := range [][]string{chain, recent, user} {
		joined := strings.Join(section, "\n")
		assert.Contains(t, joined, "visible first message")
		assert.Contains(t, joined, "recorded AI explanation")
		assert.Contains(t, joined, i18n.T("ai.mark_warned"))
		assert.Contains(t, joined, i18n.T("ai.mark_muted"))
		assert.NotContains(t, joined, "deleted parent")
	}
	results, count, err := b.db.SearchMessagesForAI(database.AIMessageSearchOptions{ChatID: -100})
	require.NoError(t, err)
	assert.Equal(t, 2, count)
	require.Len(t, results, 2)
	assert.Equal(t, first, results[1].MessageID)
	assert.Equal(t, "recorded AI explanation", results[1].ModerationReason)
}

func TestBuildCreativeReplyContext_CurrentTopicOnly(t *testing.T) {
	b, _ := newMockBot(t)
	enabled := true
	b.config.AI.CreativeReplies.ContextOnlyCurrentTopic = &enabled
	b.config.AI.CreativeReplies.ReplyChainAdjacentWindow = 5
	now := time.Now()
	replyToSameTopic := 2
	replyToOtherTopic := 1

	require.NoError(t, b.db.StoreMessageInfo(&database.MessageInfo{
		MessageID: 1, ChatID: -100, UserID: 7, Username: "alice", Text: "other topic secret",
		MessageThreadID: 99, Timestamp: now,
	}))
	require.NoError(t, b.db.StoreMessageInfo(&database.MessageInfo{
		MessageID: 2, ChatID: -100, UserID: 7, Username: "alice", Text: "same topic earlier",
		ReplyToMessageID: &replyToOtherTopic, MessageThreadID: 42, Timestamp: now.Add(time.Second),
	}))
	require.NoError(t, b.db.StoreMessageInfo(&database.MessageInfo{
		MessageID: 3, ChatID: -100, UserID: 8, Username: "bob", Text: "same topic current",
		ReplyToMessageID: &replyToSameTopic, MessageThreadID: 42, Timestamp: now.Add(2 * time.Second),
	}))
	replyText := "same topic earlier"

	context := b.buildCreativeReplyContext("same topic current", 3, 8, -100, &replyText, 0)

	assert.Contains(t, context, "same topic earlier")
	assert.Contains(t, context, "same topic current")
	assert.NotContains(t, context, "other topic secret")
}

func TestBuildCreativeReplyContext_DoesNotLeakAcrossChatsWithCollidingMessageIDs(t *testing.T) {
	b, _ := newMockBot(t)
	now := time.Now()
	replyTo := 1
	for _, message := range []database.MessageInfo{
		{MessageID: 1, ChatID: -100, UserID: 7, Username: "alice", Text: "wanted parent", Timestamp: now},
		{MessageID: 2, ChatID: -100, UserID: 8, Username: "bob", Text: "wanted current", ReplyToMessageID: &replyTo, Timestamp: now.Add(time.Second)},
		{MessageID: 1, ChatID: -200, UserID: 7, Username: "alice", Text: "other chat secret parent", Timestamp: now},
		{MessageID: 2, ChatID: -200, UserID: 8, Username: "bob", Text: "other chat secret current", ReplyToMessageID: &replyTo, Timestamp: now.Add(time.Second)},
	} {
		require.NoError(t, b.db.StoreMessageInfo(&message))
	}
	replyText := "wanted parent"

	context := b.buildCreativeReplyContext("wanted current", 2, 8, -100, &replyText, 0)

	assert.Contains(t, context, "wanted parent")
	assert.Contains(t, context, "wanted current")
	assert.NotContains(t, context, "other chat secret")
}

func TestBuildCreativeReplyContext_DiscussionThread(t *testing.T) {
	b, _ := newMockBot(t)
	enabled := true
	b.config.AI.CreativeReplies.ContextOnlyCurrentTopic = &enabled
	b.config.AI.CreativeReplies.ReplyChainAdjacentWindow = 10
	now := time.Now()
	root, parent, otherRoot, missing := 100, 101, 200, 999
	for _, message := range []database.MessageInfo{
		{MessageID: 101, ChatID: -100, UserID: 7, Username: "alice", Text: "thread parent", ReplyToMessageID: &root, Timestamp: now},
		{MessageID: 102, ChatID: -100, UserID: 8, Username: "bob", Text: "thread current", ReplyToMessageID: &parent, Timestamp: now.Add(time.Second)},
		{MessageID: 103, ChatID: -100, UserID: 7, Username: "alice", Text: "thread sibling", ReplyToMessageID: &root, Timestamp: now.Add(2 * time.Second)},
		{MessageID: 107, ChatID: -100, UserID: 8, Username: "bob", Text: "user sibling", ReplyToMessageID: &root, Timestamp: now.Add(2 * time.Second)},
		{MessageID: 104, ChatID: -100, UserID: 8, Username: "bob", Text: "unrelated thread", ReplyToMessageID: &otherRoot, Timestamp: now.Add(3 * time.Second)},
		{MessageID: 105, ChatID: -100, UserID: 8, Username: "bob", Text: "unconnected message", ReplyToMessageID: &missing, Timestamp: now.Add(4 * time.Second)},
		{MessageID: 106, ChatID: -200, UserID: 7, Username: "alice", Text: "other chat", ReplyToMessageID: &root, Timestamp: now.Add(5 * time.Second)},
	} {
		require.NoError(t, b.db.StoreMessageInfo(&message))
	}
	replyText := "thread parent"
	context := b.buildCreativeReplyContext("thread current", 102, 8, -100, &replyText, root)
	assert.Contains(t, context, "thread parent")
	assert.Contains(t, context, "thread current")
	assert.Contains(t, context, "thread sibling")
	assert.Contains(t, context, "user sibling")
	assert.Contains(t, context, i18n.T("ai.context_reply_chain"))
	assert.Contains(t, context, i18n.T("ai.context_adjacent_messages"))
	assert.Contains(t, context, i18n.T("ai.context_user_messages"))
	assert.NotContains(t, context, "unrelated thread")
	assert.NotContains(t, context, "unconnected message")
	assert.NotContains(t, context, "other chat")

	context = b.buildCreativeReplyContext("thread current", 102, 8, -100, nil, root)
	assert.Contains(t, context, i18n.T("ai.context_reply_chain"))

	enabled = false
	context = b.buildCreativeReplyContext("thread current", 102, 8, -100, &replyText, root)
	assert.Contains(t, context, "unrelated thread")
}

func TestBuildCreativeReplyContext_DiscussionRootDoesNotQuoteOutsideThread(t *testing.T) {
	b, _ := newMockBot(t)
	root, outside := 100, 50
	now := time.Now()
	for _, message := range []database.MessageInfo{
		{MessageID: 50, ChatID: -100, UserID: 7, Text: "outside secret", Timestamp: now},
		{MessageID: 100, ChatID: -100, UserID: 7, Text: "thread root", ReplyToMessageID: &outside, Timestamp: now},
		{MessageID: 101, ChatID: -100, UserID: 8, Text: "thread reply", ReplyToMessageID: &root, Timestamp: now},
	} {
		require.NoError(t, b.db.StoreMessageInfo(&message))
	}
	replyText := "thread root"
	context := b.buildCreativeReplyContext("thread reply", 101, 8, -100, &replyText, root)
	assert.Contains(t, context, "thread root")
	assert.NotContains(t, context, "outside secret")
}
