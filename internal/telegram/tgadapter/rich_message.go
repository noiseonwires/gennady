// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2026 Kirill aka Noiseonwires

package tgadapter

import (
	"log"
	"strings"

	"github.com/go-telegram/bot/models"
)

func messageText(m *models.Message) string {
	if m.Text != "" || m.RichMessage == nil {
		return m.Text
	}
	return richBlocksText(m.RichMessage.Blocks)
}

func joinRichText(parts ...string) string {
	var nonempty []string
	for _, part := range parts {
		if part != "" {
			nonempty = append(nonempty, part)
		}
	}
	return strings.Join(nonempty, "\n")
}

func richTextPointer(text *models.RichText) string {
	if text == nil {
		return ""
	}
	return richText(*text)
}

func richLink(text, target string) string {
	if target == "" || strings.Contains(text, target) {
		return text
	}
	if text == "" {
		return target
	}
	return text + " (" + target + ")"
}

func richText(text models.RichText) string {
	switch {
	case text.RichTextBold != nil:
		return richText(text.RichTextBold.Text)
	case text.RichTextItalic != nil:
		return richText(text.RichTextItalic.Text)
	case text.RichTextUnderline != nil:
		return richText(text.RichTextUnderline.Text)
	case text.RichTextStrikethrough != nil:
		return richText(text.RichTextStrikethrough.Text)
	case text.RichTextSpoiler != nil:
		return richText(text.RichTextSpoiler.Text)
	case text.RichTextDateTime != nil:
		return richText(text.RichTextDateTime.Text)
	case text.RichTextTextMention != nil:
		return richText(text.RichTextTextMention.Text)
	case text.RichTextSubscript != nil:
		return richText(text.RichTextSubscript.Text)
	case text.RichTextSuperscript != nil:
		return richText(text.RichTextSuperscript.Text)
	case text.RichTextMarked != nil:
		return richText(text.RichTextMarked.Text)
	case text.RichTextCode != nil:
		return richText(text.RichTextCode.Text)
	case text.RichTextCustomEmoji != nil:
		return text.RichTextCustomEmoji.AlternativeText
	case text.RichTextMathematicalExpression != nil:
		return text.RichTextMathematicalExpression.Expression
	case text.RichTextURL != nil:
		return richLink(richText(text.RichTextURL.Text), text.RichTextURL.URL)
	case text.RichTextEmailAddress != nil:
		return richLink(richText(text.RichTextEmailAddress.Text), text.RichTextEmailAddress.EmailAddress)
	case text.RichTextPhoneNumber != nil:
		return richLink(richText(text.RichTextPhoneNumber.Text), text.RichTextPhoneNumber.PhoneNumber)
	case text.RichTextBankCardNumber != nil:
		return richLink(richText(text.RichTextBankCardNumber.Text), text.RichTextBankCardNumber.BankCardNumber)
	case text.RichTextTonAddress != nil:
		return richLink(richText(text.RichTextTonAddress.Text), text.RichTextTonAddress.Address)
	case text.RichTextMention != nil:
		return richLink(richText(text.RichTextMention.Text), "@"+text.RichTextMention.Username)
	case text.RichTextHashtag != nil:
		return richLink(richText(text.RichTextHashtag.Text), text.RichTextHashtag.Hashtag)
	case text.RichTextCashtag != nil:
		return richLink(richText(text.RichTextCashtag.Text), text.RichTextCashtag.Cashtag)
	case text.RichTextBotCommand != nil:
		return richLink(richText(text.RichTextBotCommand.Text), text.RichTextBotCommand.BotCommand)
	case text.RichTextButton != nil:
		return richButtonText(text.RichTextButton.Button)
	case text.RichTextAnchor != nil:
		return ""
	case text.RichTextAnchorLink != nil:
		return richText(text.RichTextAnchorLink.Text)
	case text.RichTextReference != nil:
		return richText(text.RichTextReference.Text)
	case text.RichTextReferenceLink != nil:
		return richText(text.RichTextReferenceLink.Text)
	case text.Type != "":
		log.Printf("Telegram: unsupported rich text type %q", text.Type)
		return "<unsupported rich text: " + string(text.Type) + ">"
	}
	var result strings.Builder
	result.WriteString(text.PlainText)
	for _, part := range text.Array {
		result.WriteString(richText(part))
	}
	return result.String()
}

func richButtonText(button models.RichMessageButton) string {
	target := button.URL
	if button.LoginURL != nil {
		target = button.LoginURL.URL
	} else if button.WebApp != nil {
		target = button.WebApp.URL
	}
	return richLink(richText(button.Text), target)
}

func richCaptionText(caption *models.RichBlockCaption) string {
	if caption == nil {
		return ""
	}
	return joinRichText(richText(caption.Text), richTextPointer(caption.Credit))
}

func richBlocksText(blocks []models.RichBlock) string {
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		parts = append(parts, richBlockText(block))
	}
	return joinRichText(parts...)
}

func richBlockText(block models.RichBlock) string {
	switch {
	case block.RichBlockParagraph != nil:
		return richText(block.RichBlockParagraph.Text)
	case block.RichBlockSectionHeading != nil:
		return richText(block.RichBlockSectionHeading.Text)
	case block.RichBlockPreformatted != nil:
		return richText(block.RichBlockPreformatted.Text)
	case block.RichBlockFooter != nil:
		return richText(block.RichBlockFooter.Text)
	case block.RichBlockThinking != nil:
		return richText(block.RichBlockThinking.Text)
	case block.RichBlockDivider != nil:
		return "---"
	case block.RichBlockAnchor != nil:
		return ""
	case block.RichBlockMathematicalExpression != nil:
		return block.RichBlockMathematicalExpression.Expression
	case block.RichBlockList != nil:
		var items []string
		for _, item := range block.RichBlockList.Items {
			text := richBlocksText(item.Blocks)
			if item.Label != "" {
				text = item.Label + " " + text
			}
			items = append(items, text)
		}
		return joinRichText(items...)
	case block.RichBlockBlockQuotation != nil:
		quote := block.RichBlockBlockQuotation
		return joinRichText(richBlocksText(quote.Blocks), richTextPointer(quote.Credit))
	case block.RichBlockExpandableBlockQuotation != nil:
		quote := block.RichBlockExpandableBlockQuotation
		return joinRichText(richBlocksText(quote.Blocks), richTextPointer(quote.Credit))
	case block.RichBlockPullQuotation != nil:
		quote := block.RichBlockPullQuotation
		return joinRichText(richText(quote.Text), richTextPointer(quote.Credit))
	case block.RichBlockDetails != nil:
		details := block.RichBlockDetails
		return joinRichText(richText(details.Summary), richBlocksText(details.Blocks))
	case block.RichBlockTable != nil:
		table := block.RichBlockTable
		var rows []string
		for _, row := range table.Cells {
			var cells []string
			for _, cell := range row {
				cells = append(cells, richTextPointer(cell.Text))
			}
			rows = append(rows, strings.Join(cells, "\t"))
		}
		return joinRichText(richTextPointer(table.Caption), joinRichText(rows...))
	case block.RichBlockCollage != nil:
		collage := block.RichBlockCollage
		return joinRichText(richBlocksText(collage.Blocks), richCaptionText(collage.Caption))
	case block.RichBlockSlideshow != nil:
		slideshow := block.RichBlockSlideshow
		return joinRichText(richBlocksText(slideshow.Blocks), richCaptionText(slideshow.Caption))
	case block.RichBlockButtons != nil:
		var buttons []string
		for _, button := range block.RichBlockButtons.Buttons {
			buttons = append(buttons, richButtonText(button))
		}
		return joinRichText(buttons...)
	case block.RichBlockPhoto != nil:
		return joinRichText("<photo>", richCaptionText(block.RichBlockPhoto.Caption))
	case block.RichBlockVideo != nil:
		return joinRichText("<video>", richCaptionText(block.RichBlockVideo.Caption))
	case block.RichBlockAnimation != nil:
		return joinRichText("<animation>", richCaptionText(block.RichBlockAnimation.Caption))
	case block.RichBlockAudio != nil:
		return joinRichText("<audio>", richCaptionText(block.RichBlockAudio.Caption))
	case block.RichBlockDocument != nil:
		return joinRichText("<document>", richCaptionText(block.RichBlockDocument.Caption))
	case block.RichBlockVoiceNote != nil:
		return joinRichText("<voice>", richCaptionText(block.RichBlockVoiceNote.Caption))
	case block.RichBlockMap != nil:
		return joinRichText("<location>", richCaptionText(block.RichBlockMap.Caption))
	default:
		log.Printf("Telegram: unsupported rich block type %q", block.Type)
		return "<unsupported rich block: " + string(block.Type) + ">"
	}
}
