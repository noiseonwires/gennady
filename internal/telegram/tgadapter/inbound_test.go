// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Kirill aka Noiseonwires
package tgadapter

import (
	"encoding/json"
	"testing"

	"github.com/go-telegram/bot/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToUpdate_RichMessage(t *testing.T) {
	var update models.Update
	require.NoError(t, json.Unmarshal([]byte(`{
		"update_id": 1,
		"message": {
			"message_id": 42, "date": 1790000000,
			"chat": {"id": -100, "type": "supergroup"},
			"from": {"id": 7, "first_name": "Alice"},
			"rich_message": {"blocks": [
				{"type": "heading", "size": 1, "text": "Title"},
				{"type": "paragraph", "text": ["Hello ", {"type": "bold", "text": {"type": "italic", "text": "world"}}, " ",
					{"type": "url", "text": "read more", "url": "https://example.com"},
					{"type": "custom_emoji", "alternative_text": ":smile:", "custom_emoji_id": "1"}]},
				{"type": "list", "items": [{"label": "1.", "blocks": [{"type": "paragraph", "text": "First item"}]}]},
				{"type": "expandable_blockquote", "blocks": [{"type": "paragraph", "text": "Hidden quote"}], "credit": "Author"},
				{"type": "details", "summary": "Details", "blocks": [
					{"type": "table", "caption": "Table", "cells": [[{"text": "A"}, {"text": "B"}], [{"text": "C"}, {"text": "D"}]]}
				]},
				{"type": "photo", "photo": [], "caption": {"text": "Image caption", "credit": "Photographer"}},
				{"type": "buttons", "buttons": [{"text": "Visit", "url": "https://example.org"}]}
			]}
		}
	}`), &update))

	message := ToUpdate(&update).Message
	require.NotNil(t, message)
	assert.Equal(t, "Title\nHello world read more (https://example.com):smile:\n1. First item\nHidden quote\nAuthor\nDetails\nTable\nA\tB\nC\tD\n<photo>\nImage caption\nPhotographer\nVisit (https://example.org)", message.Text)
	assert.Equal(t, message.Text, toSentMessage(update.Message).Text)

	update.Message.Text = "existing plain text"
	assert.Equal(t, "existing plain text", ToUpdate(&update).Message.Text)
}

func TestInboundMessage_AnalysisMediaMetadata(t *testing.T) {
	message := toInboundMessage(&models.Message{
		Animation: &models.Animation{FileID: "animation"},
		Document:  &models.Document{FileID: "gif-file", MimeType: "image/gif"},
		Sticker: &models.Sticker{
			FileID: "sticker", Emoji: "emoji", IsAnimated: true, IsVideo: true,
			Thumbnail: &models.PhotoSize{FileID: "thumbnail", Width: 100, Height: 80, FileSize: 123},
		},
	})
	require.NotNil(t, message.Animation)
	assert.Equal(t, "animation", message.Animation.FileID)
	require.NotNil(t, message.Document)
	assert.Equal(t, "gif-file", message.Document.FileID)
	assert.Equal(t, "image/gif", message.Document.MIMEType)
	require.NotNil(t, message.Sticker)
	assert.Equal(t, "sticker", message.Sticker.FileID)
	assert.Equal(t, "emoji", message.Sticker.Emoji)
	assert.True(t, message.Sticker.IsAnimated)
	assert.True(t, message.Sticker.IsVideo)
	require.NotNil(t, message.Sticker.Thumbnail)
	assert.Equal(t, "thumbnail", message.Sticker.Thumbnail.FileID)
	assert.Equal(t, 100, message.Sticker.Thumbnail.Width)
	assert.Equal(t, 80, message.Sticker.Thumbnail.Height)
	assert.Equal(t, 123, message.Sticker.Thumbnail.FileSize)

	withoutThumbnail := toInboundMessage(&models.Message{Sticker: &models.Sticker{FileID: "static"}})
	assert.Nil(t, withoutThumbnail.Sticker.Thumbnail)
	assert.Nil(t, withoutThumbnail.Animation)
}
