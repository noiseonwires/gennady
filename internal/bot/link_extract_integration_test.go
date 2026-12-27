// SPDX-License-Identifier: AGPL-3.0-only
// Copyright (c) 2025 Kirill aka Noiseonwires
package bot

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"gennadium/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// publicTarget is a target URL whose host is a public IP literal. Using an IP
// literal means validateLinkTargetURL does not perform a DNS lookup, keeping
// the link-extraction tests fully offline. The actual fetch is redirected to
// the test server by the injected transport.
const publicTarget = "https://93.184.216.34/article"

func TestLinkRewriteRules_PrivateOrigin(t *testing.T) {
	var requests atomic.Int32
	extractor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		assert.Empty(t, r.Header.Get("Cookie"))
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/extract", http.StatusFound)
			return
		}
		assert.Equal(t, "/extract", r.URL.Path)
		_, _ = w.Write([]byte("<html><title>Local extractor</title><main>Extracted locally.</main></html>"))
	}))
	t.Cleanup(extractor.Close)

	b, _, rt := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/article", r.URL.Path)
		assert.Equal(t, "test=value", r.Header.Get("Cookie"))
		_, _ = w.Write([]byte("<html><title>Original</title><main>Original article.</main></html>"))
	})
	b.config.ProxyURL = "http://127.0.0.1:1"
	cfg := &b.config.AI.LinkSummaries
	cfg.Cookies = "test=value"
	cfg.URLRewriteRules = []string{`^https://93\.184\.216\.34/article$ => ` + extractor.URL + "/extract"}
	cfg.PrivateRewriteOrigins = []string{strings.Replace(extractor.URL, "127.0.0.1", "127.0.0.2", 1)}

	content, _, _, err := b.fetchAndExtractLinkContent(publicTarget)
	require.NoError(t, err)
	assert.Contains(t, content, "Original article.")
	assert.Zero(t, requests.Load())

	cfg.PrivateRewriteOrigins = []string{extractor.URL}
	content, title, _, err := b.fetchAndExtractLinkContent(publicTarget)
	require.NoError(t, err)
	assert.Equal(t, "Local extractor", title)
	assert.Contains(t, content, "Extracted locally.")
	assert.EqualValues(t, 1, requests.Load())
	assert.Equal(t, 1, rt.count(), "local extraction must not go through the shared client")

	_, _, _, err = b.fetchAndExtractLinkContent(extractor.URL + "/extract")
	require.ErrorContains(t, err, "blocked private or reserved address")
	assert.EqualValues(t, 1, requests.Load(), "direct links are still blocked")

	cfg.URLRewriteRules[0] = `^https://93\.184\.216\.34/article$ => ` + extractor.URL + "/redirect"
	content, _, _, err = b.fetchAndExtractLinkContent(publicTarget)
	require.NoError(t, err)
	assert.Contains(t, content, "Original article.")
	assert.EqualValues(t, 2, requests.Load(), "private extractor redirects must not be followed")
}

func TestLinkRewriteRules_FallBackToOriginalURL(t *testing.T) {
	for _, tc := range []struct {
		name, rule string
		wantFirst  string
	}{
		{name: "provider failure", rule: `^https://93\.184\.216\.34/article$ => https://api.fxtwitter.com/jack/status/20`, wantFirst: "api.fxtwitter.com"},
		{name: "blocked rewrite target", rule: `^https://93\.184\.216\.34/article$ => http://127.0.0.1/rewritten`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, _, rt := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/article" {
					assert.Empty(t, r.Header.Get("Cookie"))
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				assert.Equal(t, "test=value", r.Header.Get("Cookie"))
				_, _ = w.Write([]byte("<html><title>Original</title><main>Original article text.</main></html>"))
			})
			b.config.AI.LinkSummaries.Cookies = "test=value"
			b.config.AI.LinkSummaries.URLRewriteRules = []string{tc.rule}
			content, _, _, err := b.fetchAndExtractLinkContent(publicTarget)
			require.NoError(t, err)
			assert.Contains(t, content, "Original article text.")
			if tc.wantFirst != "" {
				require.Equal(t, 2, rt.count())
				assert.Equal(t, tc.wantFirst, rt.requests[0].Host)
			} else {
				require.Equal(t, 1, rt.count(), "blocked rewrite must not issue an HTTP request")
			}
			assert.Equal(t, "/article", rt.last().Path)
		})
	}
}

func TestLinkRewriteRules_SkipDisabledRules(t *testing.T) {
	rules := append([]string{`# ^https://x\.com/.*$ => https://other.example/`}, config.DefaultLinkRewriteRules...)
	got, err := rewriteLinkURL("https://x.com/jack/status/20", rules)
	require.NoError(t, err)
	assert.Equal(t, "https://x.com/jack/status/20", got)

	enabled := make([]string, len(config.DefaultLinkRewriteRules))
	for i, rule := range config.DefaultLinkRewriteRules {
		enabled[i] = strings.TrimSpace(strings.TrimPrefix(rule, "#"))
	}
	for original, want := range map[string]string{
		"https://twitter.com/jack/status/20/photo/1":    "https://api.fxtwitter.com/jack/status/20",
		"https://youtu.be/dQw4w9WgXcQ?t=40":             "https://www.youtube.com/oembed?url=https%3A%2F%2Fyoutu.be%2FdQw4w9WgXcQ&format=json",
		"https://www.youtube.com/shorts/dQw4w9WgXcQ":    "https://www.youtube.com/oembed?url=https%3A%2F%2Fyoutu.be%2FdQw4w9WgXcQ&format=json",
		"https://m.youtube.com/watch?v=dQw4w9WgXcQ&t=1": "https://www.youtube.com/oembed?url=https%3A%2F%2Fyoutu.be%2FdQw4w9WgXcQ&format=json",
	} {
		got, err := rewriteLinkURL(original, enabled)
		require.NoError(t, err)
		assert.Equal(t, want, got, original)
	}
}
func TestLinkRewriteRules_UseFirstMatch(t *testing.T) {
	rules := []string{
		`^https://x\.com/([^/]+)/status/([0-9]+)([?#].*)?$ => https://api.fxtwitter.com/${1}/status/${2}`,
		`^https://x\.com/.*$ => https://other.example/`,
		`^https://youtu\.be/([A-Za-z0-9_-]{11})([?#].*)?$ => https://www.youtube.com/oembed?url=https%3A%2F%2Fyoutu.be%2F${1}&format=json`,
	}
	for original, want := range map[string]string{
		"https://x.com/jack/status/20?s=20": "https://api.fxtwitter.com/jack/status/20",
		"https://youtu.be/dQw4w9WgXcQ?t=40": "https://www.youtube.com/oembed?url=https%3A%2F%2Fyoutu.be%2FdQw4w9WgXcQ&format=json",
		"https://example.org/article":       "https://example.org/article",
	} {
		got, err := rewriteLinkURL(original, rules)
		require.NoError(t, err)
		assert.Equal(t, want, got)
	}
}

func TestLinkRewriteRules_FetchRewrittenURLWithoutCookiesAndKeepOriginal(t *testing.T) {
	b, tg, rt := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/rewritten" {
			assert.Empty(t, r.Header.Get("Cookie"))
			_, _ = w.Write([]byte("<html><title>Example</title><main>Article from rewritten URL.</main></html>"))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Summary of rewritten article."}}]}`))
	})
	b.config.Moderation.ChatIDs = config.ChatIDList{IDs: []int64{-100}}
	b.config.AI.Enabled = true
	b.config.AI.LightModel = fullModelConfigs()
	cfg := &b.config.AI.LinkSummaries
	cfg.Enabled = true
	cfg.Cookies = "test=value"
	cfg.URLRewriteRules = []string{`^https://example\.test/article$ => https://93.184.216.34/rewritten`}
	cfg.Prompt = config.PromptPair{User: "{{url}} {{content}}"}
	message := testMessage(-100, 7, 55, "https://example.test/article")
	assert.True(t, b.extractAndStoreLinksContent(message))
	require.Len(t, tg.SentMessages, 1)
	require.Equal(t, 2, rt.count())
	assert.Contains(t, rt.last().Body, "https://example.test/article")
	assert.NotContains(t, rt.last().Body, "93.184.216.34")
	assert.Contains(t, rt.last().Body, "Article from rewritten URL.")
}

func TestFetchLinkMetadata_ReadsStructuredProviderResponses(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "application/json", r.Header.Get("Accept"))
		assert.Empty(t, r.Header.Get("Cookie"))
		switch r.URL.Path {
		case "/jack/status/20":
			_, _ = w.Write([]byte(`{"code":200,"tweet":{"text":"just setting up my twttr","lang":"en",
				"created_at":"Tue Mar 21 20:50:14 +0000 2006","author":{"name":"Jack","screen_name":"jack"},
				"likes":12,"retweets":4,"replies":0,"media":{"all":[{"type":"video","url":"https://video.twimg.com/sample.mp4"}]},
				"quote":{"text":"Quoted contents"}}}`))
		case "/oembed":
			assert.Equal(t, "https://youtu.be/dQw4w9WgXcQ", r.URL.Query().Get("url"))
			_, _ = w.Write([]byte(`{"title":"Never Gonna Give You Up","author_name":"Rick Astley","html":"embed markup"}`))
		default:
			_, _ = w.Write([]byte(`{"code":404,"message":"Not found"}`))
		}
	})
	b.config.AI.LinkSummaries.Cookies = "not-for-metadata=endpoints"
	fx := "https://api.fxtwitter.com/jack/status/20"
	content, title, language, err := b.fetchLinkMetadata(fx, linkMetadataKind(fx))
	require.NoError(t, err)
	assert.Equal(t, "X post by @jack", title)
	assert.Equal(t, "en", language)
	for _, field := range []string{"just setting up my twttr", "Jack @jack", "Tue Mar 21", "Likes: 12", "Reposts: 4", "Replies: 0", "https://video.twimg.com/sample.mp4", "Quoted contents"} {
		assert.Contains(t, content, field)
	}

	youtube := "https://www.youtube.com/oembed?url=https%3A%2F%2Fyoutu.be%2FdQw4w9WgXcQ&format=json"
	content, title, _, err = b.fetchLinkMetadata(youtube, linkMetadataKind(youtube))
	require.NoError(t, err)
	assert.Equal(t, "Never Gonna Give You Up", title)
	assert.Contains(t, content, "Channel: Rick Astley")
	assert.Contains(t, content, "transcript unavailable")
	assert.NotContains(t, content, "embed markup")

	_, _, _, err = b.fetchLinkMetadata("https://api.fxtwitter.com/missing/status/1", "FxTwitter")
	require.ErrorContains(t, err, "no post")

	content, _, _, err = parseFxTwitterPost([]byte(`{"code":200,"status":{"text":"v2 post","reposts":5,"created_timestamp":1704067200}}`))
	require.NoError(t, err)
	assert.Contains(t, content, "Reposts: 5")
	assert.Contains(t, content, "Posted: 2024-01-01T00:00:00Z")
}

// --- pure helpers -------------------------------------------------------------

func TestExtractDomain(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {})
	assert.Equal(t, "example.com", b.extractDomain("https://example.com/path"))
	assert.Equal(t, "sub.example.com:8080", b.extractDomain("http://sub.example.com:8080/x"))
	assert.Equal(t, "", b.extractDomain("not a url"))
}

func TestIsDomainExcluded(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {})
	b.config.AI.LinkSummaries.ExcludedDomains = []string{"t.me", "example.com"}

	assert.True(t, b.isDomainExcluded("example.com"))
	assert.True(t, b.isDomainExcluded("www.example.com"))
	assert.True(t, b.isDomainExcluded("sub.example.com"))
	assert.False(t, b.isDomainExcluded("notexample.com"))
	assert.False(t, b.isDomainExcluded("other.org"))
}

func TestIsExtensionExcluded(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {})
	b.config.AI.LinkSummaries.ExcludedExtensions = []string{".pdf", ".doc*"}

	assert.True(t, b.isExtensionExcluded("https://x.com/file.pdf"))
	assert.True(t, b.isExtensionExcluded("https://x.com/file.doc"))
	assert.True(t, b.isExtensionExcluded("https://x.com/file.docx"))
	assert.False(t, b.isExtensionExcluded("https://x.com/page.html"))
	assert.False(t, b.isExtensionExcluded("https://x.com/noext"))
}

func TestGetLinkUserAgent(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {})
	assert.Contains(t, b.getLinkUserAgent(), BotName)

	b.config.AI.LinkSummaries.UserAgent = "Custom/1.0"
	assert.Equal(t, "Custom/1.0", b.getLinkUserAgent())
}

func TestIsConsentPage(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {})
	assert.True(t, b.isConsentPage("Please accept all cookies to continue"))
	assert.False(t, b.isConsentPage("A normal article that briefly mentions cookies in a recipe."))
	// Long content with a keyword is not treated as a consent wall.
	long := "we use cookies " + string(make([]byte, 2500))
	assert.False(t, b.isConsentPage(long))
}

func TestExtractStructuredContent(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {})

	// og:description path.
	og := `<html><head><meta property="og:description" content="OG summary here"></head></html>`
	assert.Equal(t, "OG summary here", b.extractStructuredContent(og))

	// meta description path.
	meta := `<meta name="description" content="Meta summary">`
	assert.Equal(t, "Meta summary", b.extractStructuredContent(meta))

	// Nothing extractable.
	assert.Equal(t, "", b.extractStructuredContent("<html><body>plain</body></html>"))
}

func TestValidateLinkTargetURL(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {})

	// Public IP literal passes (no DNS).
	out, err := b.validateLinkTargetURL("https://93.184.216.34/x")
	require.NoError(t, err)
	assert.Equal(t, "https://93.184.216.34/x", out)

	// Private IP is rejected (SSRF guard).
	_, err = b.validateLinkTargetURL("http://127.0.0.1/x")
	require.Error(t, err)

	// Bad scheme rejected.
	_, err = b.validateLinkTargetURL("ftp://example.com/x")
	require.Error(t, err)

	// userinfo rejected.
	_, err = b.validateLinkTargetURL("https://user:pass@93.184.216.34/x")
	require.Error(t, err)

	// Missing host rejected.
	_, err = b.validateLinkTargetURL("https:///path")
	require.Error(t, err)
}

func TestIsBlockedLinkIP(t *testing.T) {
	assert.True(t, isBlockedLinkIP(net.ParseIP("127.0.0.1")))
	assert.True(t, isBlockedLinkIP(net.ParseIP("10.0.0.1")))
	assert.True(t, isBlockedLinkIP(net.ParseIP("169.254.0.1")))
	assert.True(t, isBlockedLinkIP(net.ParseIP("::1")))
	assert.True(t, isBlockedLinkIP(nil))
	assert.False(t, isBlockedLinkIP(net.ParseIP("93.184.216.34")))
	assert.False(t, isBlockedLinkIP(net.ParseIP("8.8.8.8")))
}

// --- fetchers -----------------------------------------------------------------

func TestFetchTelegramPostContent(t *testing.T) {
	b, _, rt := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<div class="tgme_widget_message_text js-message_text">Hello from channel</div>`))
	})

	content, err := b.fetchTelegramPostContent("durov", "123")
	require.NoError(t, err)
	assert.Contains(t, content, "Hello from channel")
	assert.Contains(t, rt.last().Host, "t.me")
}

func TestFetchTelegramPostContent_ErrorStatus(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	_, err := b.fetchTelegramPostContent("durov", "123")
	require.Error(t, err)
}

func TestFetchWithExtractorAPI(t *testing.T) {
	b, _, rt := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"COMPLETE","title":"Title","text":"Extracted body text"}`))
	})
	b.config.AI.LinkSummaries.ExtractorAPIKey = "k"

	content, title, err := b.fetchWithExtractorAPI(publicTarget, b.config.AI.LinkSummaries.Cookies)
	require.NoError(t, err)
	assert.Equal(t, "Title", title)
	assert.Equal(t, "Extracted body text", content)
	assert.Contains(t, rt.last().Host, "extractorapi.com")
}

func TestFetchWithExtractorAPI_NotComplete(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"PENDING"}`))
	})
	b.config.AI.LinkSummaries.ExtractorAPIKey = "k"

	_, _, err := b.fetchWithExtractorAPI(publicTarget, "")
	require.Error(t, err)
}

func TestFetchWithExtractorAPI_BlockedTarget(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {})
	_, _, err := b.fetchWithExtractorAPI("http://127.0.0.1/x", "")
	require.Error(t, err)
}

func TestFetchWithDiffbot(t *testing.T) {
	b, _, rt := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"humanLanguage":"en","title":"Doc",
			"objects":[{"title":"Doc","text":"Article body"}]}`))
	})
	b.config.AI.LinkSummaries.DiffbotAPIKey = "k"

	content, title, lang, err := b.fetchWithDiffbot(publicTarget, b.config.AI.LinkSummaries.Cookies)
	require.NoError(t, err)
	assert.Equal(t, "Article body", content)
	assert.Equal(t, "Doc", title)
	assert.Equal(t, "en", lang)
	assert.Contains(t, rt.last().Host, "diffbot.com")
}

func TestFetchWithDiffbot_ContentField(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"humanLanguage":"ru","title":"Документ",
			"objects":[{"type":"other","title":"Документ","content":"Полный текст документа"}]}`))
	})
	b.config.AI.LinkSummaries.DiffbotAPIKey = "k"

	content, title, lang, err := b.fetchWithDiffbot(publicTarget, "")
	require.NoError(t, err)
	assert.Equal(t, "Полный текст документа", content)
	assert.Equal(t, "Документ", title)
	assert.Equal(t, "ru", lang)
}

func TestFetchWithDiffbot_NoObjects(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"objects":[]}`))
	})
	b.config.AI.LinkSummaries.DiffbotAPIKey = "k"

	_, _, _, err := b.fetchWithDiffbot(publicTarget, "")
	require.Error(t, err)
}

func TestFetchWithDiffbot_ErrorPayload(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"errorCode":500,"error":"Could not download page (403)"}`))
	})
	b.config.AI.LinkSummaries.DiffbotAPIKey = "k"

	_, _, _, err := b.fetchWithDiffbot(publicTarget, "")
	require.EqualError(t, err, "Diffbot error 500: Could not download page (403)")
}

func TestFetchWithCloudflare(t *testing.T) {
	b, _, rt := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"result":"# Heading\n\nMarkdown body content here"}`))
	})
	b.config.AI.LinkSummaries.CloudflareAccountID = "acct"
	b.config.AI.LinkSummaries.CloudflareAPIToken = "token"

	content, _, err := b.fetchWithCloudflare(publicTarget, b.config.AI.LinkSummaries.Cookies)
	require.NoError(t, err)
	assert.Contains(t, content, "Markdown body content")
	assert.Contains(t, rt.last().Host, "cloudflare.com")
}

func TestFetchAndExtractLinkContent_ShortCloudflareFallsBackToManual(t *testing.T) {
	b, _, rt := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/browser-rendering/markdown") {
			_, _ = w.Write([]byte(`{"success":true,"result":"` + strings.Repeat("Cloudflare error page. ", 30) + `"}`))
			return
		}
		_, _ = w.Write([]byte(`<html><head><title>Article</title></head><body><article>Manual HTTP article body.</article></body></html>`))
	})
	b.config.AI.LinkSummaries.CloudflareAccountID = "acct"
	b.config.AI.LinkSummaries.CloudflareAPIToken = "token"

	content, title, lang, err := b.fetchAndExtractLinkContent(publicTarget)
	require.NoError(t, err)
	assert.Equal(t, "Manual HTTP article body.", content)
	assert.Equal(t, "Article", title)
	assert.Empty(t, lang)
	assert.Equal(t, 2, rt.count())
}

func TestFetchWithCloudflareContent(t *testing.T) {
	b, _, _ := newIntegrationBot(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><head><title>Page Title</title>
			<meta property="og:description" content="The rendered summary"></head><body>x</body></html>`))
	})
	b.config.AI.LinkSummaries.CloudflareAccountID = "acct"
	b.config.AI.LinkSummaries.CloudflareAPIToken = "token"

	content, title, err := b.fetchWithCloudflareContent(publicTarget, b.config.AI.LinkSummaries.Cookies)
	require.NoError(t, err)
	assert.Equal(t, "Page Title", title)
	assert.Contains(t, content, "The rendered summary")
}
