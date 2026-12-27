# Changelog

This project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [1.5.0] - 2026-12-27

### Added

- Search stored messages in the Web UI by case-insensitive text, including
  non-ASCII text. The search can be combined with the chat and author filters.
- Optional URL rewrites for link summaries, with disabled-by-default examples
  for X posts and YouTube metadata and support for explicitly trusted internal
  extractors. If a rewrite fails, the bot tries the original URL.
- Optional AI web-search fallback when link extraction fails. It sends only the
  URL and requires a source before posting a summary.

### Changed

- Daily AI summaries group forum messages by topic. Creative replies and their
  history tools respect discussion threads outside forums when topic-only
  context is enabled, and include moderation notes for messages still visible.
- Scheduled message cleanup sweeps all queued, unpinned messages past the
  retention cutoff, including after retention is shortened. It keeps failed
  deletions queued for retry and drops entries that Telegram reports cannot be
  deleted after 48 hours. It warns when retention exceeds 40 hours.

### Fixed

- Telegram rich-format messages now retain their text, nested blocks, captions
  and link targets in stored history and moderation instead of appearing empty.
- Web UI normal and cruel mutes now offer an explicit choice to keep existing
  messages, independently of mute duration. Cruel-mute prompts clarify that
  automatic deletion applies to new messages while the mute is active.
- AI summaries and creative replies leave out messages the bot knows were
  deleted. Moderation warnings explain the existing decision instead of
  re-evaluating the message, using safety flags when no verdict is available.
- Link summaries try another model when the response falls below the configured
  minimum length, including empty responses.

## [1.4.0] - 2026-11-13

### Added

- Opt-in compressed AES-256 ZIP backups for local, WebDAV and Bunny destinations.
  Keep the password separately; existing plaintext backups are not removed.
- Opt-in sticker and animation analysis with FFmpeg, plus persistent caching of
  successful image analyses to avoid repeated API calls.
- An optional creative-reply tool to look up a user's chat reputation and AI
  profile, independently of message-history tools.
- An optional creative-reply rate-limit exemption for administrators, whose
  replies are also excluded from the shared limit.
- Warning prompt placeholders for the message and moderation verdicts, and an
  option to generate warnings with the light model.

### Changed

- The Docker image includes FFmpeg and ffprobe and uses a writable `/app` for
  relative backup paths; it continues to run as an unprivileged user.
- Creative replies can include image analysis for mentions and replies from
  whitelisted users or in topics excluded from moderation.
- RSS logging now includes feed response and item-selection diagnostics.

### Fixed

- `web_ui.public_url` now accepts only scheme and host; both web UI prefixes
  are full paths and can be nested (e.g. `/admin2` and `/admin2/mod`) behind a
  single reverse-proxy rule. Move any existing URL path into the appropriate
  prefix. The moderator UI stays limited even with a super-admin session.
- Web UI secret fields now reveal their actual values on demand instead of the
  redaction placeholder; unchanged masked values remain preserved when saving.
- Message summaries now ignore appended image-analysis text when checking length,
  creative-reply history remains isolated by chat, and AI warning prompts can
  use the light/full moderation verdicts.
- Improved database schema upgrades, moderation links, and replies to deleted
  messages.

## [1.3.0] - 2026-09-25

### Added

- **Event-based reputation (karma)** with configurable scoring, decay and grades,
  separate AI-profile verdicts, night-mode exemptions and prompt placeholders.
- **AI tools for web search and chat-history lookup** in creative replies.
- **Richer user profiles** with five reputation grades and optional previous-days
  message context.
- **Album-aware moderation and history**, including grouped context and deletion.
- Optional Vision/OCR analysis for image history outside moderated chats and topics.

### Changed

- Long-running Web UI operations now run asynchronously with progress reporting.
- Image processing can use multimodal models, and recorded media always includes
  an attachment descriptor alongside its caption.

### Fixed

- Improved database startup and schema checks, Telegram webhook diagnostics, SPA
  caching, link extraction, timestamps, panic handling and token-usage accounting.

## [1.2.0] - 2026-07-31

### Added

- **Website watch** for AI-generated change reports from pages without RSS feeds.
- **Night mode** with scheduled message cleanup, notices and optional auto-mute.
- **Server time and timezone** on the Diagnostics page.
- **Scheduled database backups** to local storage, WebDAV or bunny.net, plus
  manual backups from the Web UI.
- **Per-model `enabled` flag** for temporarily disabling AI models.
- **User profile and reputation placeholders** for creative-reply prompts.
- **Message reporting by `t.me` link** within the same chat.

### Fixed

- Moderation audit events now record the actual moderator.
- Duplicate Telegram deliveries no longer generate multiple creative replies.

## [1.1.0] - 2026-07-01

### Added

- **Isolated moderator Web UI** on its own URL prefix (`web_ui.moderator_path_prefix`,
  default `/mod`): moderation, messages, profiles and read-only diagnostics only.
  Moderators sign in with a one-time link + OTP from the bot's `/start` menu — no
  shared super-admin credentials. New `web_ui.public_url` sets the login base URL.
- **Moderation funnel stats** (received → light-flagged → full-confirmed →
  auto/cleared/manual) with today/yesterday/day-before/all-time columns, in the
  `/start` admin menu and Web UI diagnostics.
- **Full-model double-check for a user's first N messages**
  (`ai.content_moderation.full_model_first_messages`, default off) and
  **full-model new-user profile screening**
  (`ai.content_moderation.new_user_profile_use_full_model`, default off).
- **Tunable long-polling concurrency** via `update_processing.workers`, with
  periodic worker-pool utilization logging.

### Changed

- **Message-processing pipeline rebuilt under the hood** into a modular
  router/staged pipeline — same behavior, but more robust, flexible and
  maintainable.
- Refreshed Web UI with mobile optimizations; funnel percentages are now
  stage-relative; lower memory footprint.

### Fixed

- Duplicate Telegram deliveries no longer wipe a message's saved moderation verdict.
- Bot mentions/replies aimed at the bot's own messages now get a creative reply
  instead of the moderation path; caption mentions are detected.

[1.5.0]: https://github.com/noiseonwires/gennady/releases/tag/v1.5.0
[1.4.0]: https://github.com/noiseonwires/gennady/releases/tag/v1.4.0
[1.3.0]: https://github.com/noiseonwires/gennady/releases/tag/v1.3.0
[1.2.0]: https://github.com/noiseonwires/gennady/releases/tag/v1.2.0
[1.1.0]: https://github.com/noiseonwires/gennady/releases/tag/v1.1.0
