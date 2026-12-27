# Configuration Reference (EN)

This file is auto-generated. Do not edit manually.

## General

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `bot_token` | `BOT_TOKEN` | string 🔒 | Bot Token - Telegram Bot API token obtained from @BotFather |
| `proxy_url` | `PROXY_URL` | string | Proxy URL - HTTP/SOCKS5 proxy URL (optional) |
| `language` | `LANGUAGE` | string | Language - Bot interface language: ru or en |

## Database

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `database.provider` | `DATABASE_PROVIDER` | string | Provider - Database provider: local or remote (default: local). Leave empty to auto-detect (remote if url and auth_token are set, otherwise local) |
| `database.path` | `DATABASE_PATH` | string | Database Path - File path to the local SQLite database |
| `database.url` | `DATABASE_URL` | string | Connection URL - Remote database connection URL (for the remote provider) |
| `database.auth_token` | `DATABASE_AUTH_TOKEN` | string 🔒 | Auth Token - Authentication token for remote database providers |

## Reactions

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `reactions.suspicious_message` | `REACTIONS_SUSPICIOUS_MESSAGE` | string | Suspicious Message - Emoji reaction for suspicious messages (default: 🤔) |
| `reactions.bad_message` | `REACTIONS_BAD_MESSAGE` | string | Bad Message - Emoji reaction for confirmed bad messages (default: 🍌) |
| `reactions.content_filter` | `REACTIONS_CONTENT_FILTER` | string | Content Filter - Emoji reaction when content filter is triggered (default: 🥴) |
| `reactions.creative_reply_limit` | `REACTIONS_CREATIVE_REPLY_LIMIT` | string | Creative Reply Limit - Emoji reaction when creative reply limit is reached (default: 🥱) |
| `reactions.extracting_link` | `REACTIONS_EXTRACTING_LINK` | string | Extracting Link - Emoji reaction while extracting link content (default: ✍) |
| `reactions.extract_link_failed` | `REACTIONS_EXTRACT_LINK_FAILED` | string | Extract Link Failed - Emoji reaction when link extraction fails (default: 🌚) |
| `reactions.user_muted` | `REACTIONS_USER_MUTED` | string | User Muted - Emoji reaction when a user is muted (default: 🤮) |
| `reactions.report_acknowledged` | `REACTIONS_REPORT_ACKNOWLEDGED` | string | Report Acknowledged - Emoji reaction when report is acknowledged (default: 👌) |
| `reactions.creative_reply_error` | `REACTIONS_CREATIVE_REPLY_ERROR` | string | Creative Reply Error - Emoji reaction when creative reply generation fails (default: 😐) |

## Admin

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `admin.chat_id` | `ADMIN_CHAT_ID` | int64 | Admin Chat ID - Telegram chat ID for admin notifications |
| `admin.reply_message_ids` | `ADMIN_REPLY_MESSAGE_IDS` | []int | Reply Message IDs - Message IDs in admin chat to reply to (for topic-based chats) |
| `admin.super_admin_user_id` | `ADMIN_SUPER_ADMIN_USER_ID` | int64 | Super Admin User ID - Primary super admin's Telegram user ID for direct commands |
| `admin.notify_super_admin` | `ADMIN_NOTIFY_SUPER_ADMIN` | bool | Notify Super-Admin - Also send moderation notifications (with action keyboard) to super-admin's DM |
| `admin.notify_startup` | `ADMIN_NOTIFY_STARTUP` | bool | Notify on Startup - DM the super-admin when the bot starts or restarts, and when the remote DB connection drops or recovers |
| `admin.whitelist_user_ids` | `ADMIN_WHITELIST_USER_IDS` | []int64 | Whitelist User IDs - User IDs that bypass content filters and have admin access |

## Moderation

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `moderation.chat_id` | `MODERATION_CHAT_ID` | []int64 | Moderation Chat IDs - Telegram chat IDs to moderate (single or array) |
| `moderation.excluded_topics` | `MODERATION_EXCLUDED_TOPICS` | []chat_topic | Excluded Topics - (chat, topic) pairs excluded from AI content analysis. Use 'Any topic' for the wildcard, 'Main only' for the chat's main area, or a specific forum thread id. |
| `moderation.mute_across_all_chats` | `MODERATION_MUTE_ACROSS_ALL_CHATS` | bool | Mute Across All Chats - When muting a user, also mute in all other moderation chats |

## Message Deletion

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `message_deletion.enabled` | `MESSAGE_DELETION_ENABLED` | bool | Enabled - Enable automatic message deletion |
| `message_deletion.included_topics` | `MESSAGE_DELETION_INCLUDED_TOPICS` | []chat_topic | Included Topics - (chat, topic) pairs where messages are eligible for auto-deletion. Empty = every moderation chat / any topic. Use 'Main only' to limit to the main area. |
| `message_deletion.excluded_topics` | `MESSAGE_DELETION_EXCLUDED_TOPICS` | []chat_topic | Excluded Topics - (chat, topic) pairs that override Included Topics - messages here are never auto-deleted. |
| `message_deletion.excluded_user_ids` | `MESSAGE_DELETION_EXCLUDED_USER_IDS` | []int64 | Excluded User IDs - User IDs whose messages are never deleted |
| `message_deletion.chat_deletion_retention_hours` | `MESSAGE_DELETION_CHAT_DELETION_RETENTION_HOURS` | int | Retention Hours - Delete messages older than this many hours (default: 3). Values over 40 hours log a warning: scheduler delays can push deletion past Telegram's 48-hour deadline. |
| `message_deletion.cleanup_interval_hours` | `MESSAGE_DELETION_CLEANUP_INTERVAL_HOURS` | int | Cleanup Interval Hours - How often to run the deletion cleanup (default: 3) |

## Night Mode

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `night_mode.enabled` | `NIGHT_MODE_ENABLED` | bool | Enabled - Enable scheduled quiet hours: delete non-exempt new messages on arrival (without analyzing or storing them) and reply with a notice that self-deletes. Admins and reputation-qualified users are exempt. |
| `night_mode.start_time` | `NIGHT_MODE_START_TIME` | string | Start Time - Window start in 24-hour HH:MM (e.g. 23:00) |
| `night_mode.end_time` | `NIGHT_MODE_END_TIME` | string | End Time - Window end in 24-hour HH:MM; earlier than start time = overnight window (e.g. 08:00) |
| `night_mode.days` | `NIGHT_MODE_DAYS` | []string | Days - Weekdays the quiet period may start on (monday/mon ...); empty = every day. An overnight window is attributed to the day it starts on. |
| `night_mode.message` | `NIGHT_MODE_MESSAGE` | string | Reply Message - Notice sent in reply to each deleted message; leave empty for a built-in phrase |
| `night_mode.muted_message` | `NIGHT_MODE_MUTED_MESSAGE` | string | Muted Reply Message - Notice sent to a user auto-muted for flooding during night mode; leave empty for a built-in phrase |
| `night_mode.reply_delete_seconds` | `NIGHT_MODE_REPLY_DELETE_SECONDS` | int | Reply Delete Seconds - How long the notice stays before it is removed (default: 5) |
| `night_mode.mute_after_messages` | `NIGHT_MODE_MUTE_AFTER_MESSAGES` | int | Mute After Messages - Mute a user until the window ends once they post more than this many messages during night mode (0 = off) |
| `night_mode.included_topics` | `NIGHT_MODE_INCLUDED_TOPICS` | []chat_topic | Included Topics - (chat, topic) pairs where night mode applies. Empty = every moderation chat / any topic. |
| `night_mode.excluded_topics` | `NIGHT_MODE_EXCLUDED_TOPICS` | []chat_topic | Excluded Topics - (chat, topic) pairs that override Included Topics - never affected by night mode. |

## Night Mode - Reputation Exemption

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `night_mode.reputation_exemption.enabled` | `NIGHT_MODE_REPUTATION_EXEMPTION_ENABLED` | bool | Enabled - Allow non-admin users whose selected reputations meet the threshold to post during night mode (default: on) |
| `night_mode.reputation_exemption.source` | `NIGHT_MODE_REPUTATION_EXEMPTION_SOURCE` | string | Source - Reputation to check: score, ai, or both; both requires every globally enabled system to pass (default: both) |
| `night_mode.reputation_exemption.minimum_grade` | `NIGHT_MODE_REPUTATION_EXEMPTION_MINIMUM_GRADE` | string | Minimum Grade - Lowest grade allowed to post: very_bad, bad, neutral, good, or very_good (default: neutral) |

## Database Cleanup

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `database_cleanup.cleanup_interval_hours` | `DATABASE_CLEANUP_CLEANUP_INTERVAL_HOURS` | int | Cleanup Interval Hours - How often to run database cleanup in hours (0 = disabled, default: 24) |
| `database_cleanup.message_retention_hours` | `DATABASE_CLEANUP_MESSAGE_RETENTION_HOURS` | int | Message Retention Hours - Keep message records for this many hours (default: 168 = 7 days) |
| `database_cleanup.warning_retention_hours` | `DATABASE_CLEANUP_WARNING_RETENTION_HOURS` | int | Warning Retention Hours - Keep warning records for this many hours (default: 168) |
| `database_cleanup.action_retention_hours` | `DATABASE_CLEANUP_ACTION_RETENTION_HOURS` | int | Action Retention Hours - Keep action log records for this many hours (default: 168) |
| `database_cleanup.preserve_warned_muted_messages` | `DATABASE_CLEANUP_PRESERVE_WARNED_MUTED_MESSAGES` | bool | Preserve Warned/Muted Messages - Keep messages that triggered a warning or an active mute until it is cleared or expires (default: off) |

## Database Backup

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `backup.enabled` | `BACKUP_ENABLED` | bool | Enabled - Periodically copy the database to a backup destination, replacing the previous copy (default: off) |
| `backup.interval_hours` | `BACKUP_INTERVAL_HOURS` | int | Interval Hours - How often to run the backup, in hours (default: 48) |
| `backup.file_prefix` | `BACKUP_FILE_PREFIX` | string | File Name Prefix - Prepended to the backup file name so several bot instances can share one destination (e.g. 'chat1_' gives chat1_moderation.db). Only A-Z a-z 0-9 . _ - are kept |
| `backup.include_config` | `BACKUP_INCLUDE_CONFIG` | bool | Include Configuration - Include the config_values table (contains secrets when the database is the config source) in the backup |
| `backup.encrypt` | `BACKUP_ENCRYPT` | bool | Encrypt Backup - Compress and encrypt the database as an AES-256 ZIP, readable with 7-Zip, for any destination (default: off) |
| `backup.encryption_password` | `BACKUP_ENCRYPTION_PASSWORD` | string 🔒 | Encryption Password - Required when encryption is enabled. Use a strong, unique passphrase and keep a separate copy for recovery; ZIP file names remain visible |
| `backup.notify_super_admin_on_failure` | `BACKUP_NOTIFY_SUPER_ADMIN_ON_FAILURE` | bool | Notify Super-Admin On Failure - DM the super-admin with the error details when a scheduled backup fails. Requires admin.super_admin_user_id (default: off) |
| `backup.temp_dir` | `BACKUP_TEMP_DIR` | string | Temp Directory - Scratch folder for the intermediate snapshot, which is deleted right after the upload. Defaults to the folder of the local database path, falling back to the system temp dir when that is not writable (common in containers) |
| `backup.target` | `BACKUP_TARGET` | string | Destination - Where to copy the backup: local, webdav or bunny (default: local) |
| `backup.local_path` | `BACKUP_LOCAL_PATH` | string | Local Folder - Destination folder for the 'local' destination (default: ./backups) |

## Database Backup - WebDAV

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `backup.webdav.url` | `BACKUP_WEBDAV_URL` | string | WebDAV URL - Full collection URL, e.g. https://cloud.example.com/remote.php/dav/files/user/backups |
| `backup.webdav.username` | `BACKUP_WEBDAV_USERNAME` | string | WebDAV Username - User name for WebDAV basic authentication |
| `backup.webdav.password` | `BACKUP_WEBDAV_PASSWORD` | string 🔒 | WebDAV Password - Password or app token for WebDAV basic authentication |

## Database Backup - Bunny Storage

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `backup.bunny.endpoint` | `BACKUP_BUNNY_ENDPOINT` | string | Storage Endpoint - Hostname for your storage zone's primary region: storage.bunnycdn.com (Frankfurt, default), uk/ny/la/sg/se/br/jh/syd.storage.bunnycdn.com. Shown on the zone's Access page |
| `backup.bunny.storage_zone` | `BACKUP_BUNNY_STORAGE_ZONE` | string | Storage Zone - Name of the bunny.net storage zone |
| `backup.bunny.access_key` | `BACKUP_BUNNY_ACCESS_KEY` | string 🔒 | Access Key - The storage zone password from the FTP & API Access tab - NOT your account API key |
| `backup.bunny.path` | `BACKUP_BUNNY_PATH` | string | Folder - Optional folder inside the storage zone, e.g. gennady/backups (created automatically) |

## Scheduled Events

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `scheduled_events.missed_event_max_delay_minutes` | `SCHEDULED_EVENTS_MISSED_EVENT_MAX_DELAY_MINUTES` | int | Missed Event Max Delay - Maximum delay in minutes to still fire a missed scheduled event after bot restart (default: 120) |
| `scheduled_events.webhook_mode` | `SCHEDULED_EVENTS_WEBHOOK_MODE` | bool | Webhook Mode - When enabled, scheduled events run only when triggered via webhook (not automatically) |
| `scheduled_events.webhook_path` | `SCHEDULED_EVENTS_WEBHOOK_PATH` | string | Webhook Path - URL path for the scheduled events webhook trigger endpoint (default: /trigger-events) |
| `scheduled_events.lock_timeout_minutes` | `SCHEDULED_EVENTS_LOCK_TIMEOUT_MINUTES` | int | Lock Timeout - Minutes before a stale scheduled event lock is considered expired and can be reclaimed (default: 15) |

## Debug

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `debug.debug_telegram` | `DEBUG_DEBUG_TELEGRAM` | bool | Debug Telegram - Log detailed Telegram communication (updates, commands, callbacks) |
| `debug.debug_external_apis` | `DEBUG_DEBUG_EXTERNAL_APIS` | bool | Debug External APIs - Log all external API requests and responses |
| `debug.debug_api_errors` | `DEBUG_DEBUG_API_ERRORS` | bool | Debug API Errors - Log only failed API requests with error codes and trimmed response body |
| `debug.trace_topics` | `DEBUG_TRACE_TOPICS` | bool | Trace Topics - TRACE-log forum-topic fields (message_thread_id, reply_to) on inbound updates and outbound posts; use after deploy to verify topic handling |
| `debug.dump_moderation_messages` | `DEBUG_DUMP_MODERATION_MESSAGES` | bool | Dump Moderation Messages - Dump all moderation messages to files |
| `debug.dump_admin_messages` | `DEBUG_DUMP_ADMIN_MESSAGES` | bool | Dump Admin Messages - Dump all admin messages to files |
| `debug.message_dump_path` | `DEBUG_MESSAGE_DUMP_PATH` | string | Message Dump Path - Directory path for message dump files (default: ./logs) |
| `debug.send_to_super_admin` | `DEBUG_SEND_TO_SUPER_ADMIN` | bool | Send Debug to Super-Admin - Send enabled debug logs (API errors, chat dumps, etc.) to super-admin Telegram user |

## Server

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `server.listen_addr` | `SERVER_LISTEN_ADDR` | string | Listen Address - Address to listen on for HTTP server (default: 0.0.0.0) |
| `server.listen_port` | `SERVER_LISTEN_PORT` | int | Listen Port - Port to listen on for HTTP server (default: 8080) |
| `server.certificate_path` | `SERVER_CERTIFICATE_PATH` | string | Certificate Path - Path to TLS certificate file for self-signed certificates |

## Webhook

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `webhook.enabled` | `WEBHOOK_ENABLED` | bool | Enabled - Use webhook mode instead of long-polling |
| `webhook.debug` | `WEBHOOK_DEBUG` | bool | Debug - Enable webhook debug logging |
| `webhook.secret_token` | `WEBHOOK_SECRET_TOKEN` | string 🔒 | Secret Token - Secret token for webhook validation |
| `webhook.url` | `WEBHOOK_URL` | string | URL - Public HTTPS URL of the webhook |

## Update Processing

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `update_processing.workers` | `UPDATE_PROCESSING_WORKERS` | int | Workers - Number of concurrent update-processing workers (long-polling mode only). Default 1 = in-order processing; raise to run several moderation pipelines at once when updates back up |
| `update_processing.stats_interval_seconds` | `UPDATE_PROCESSING_STATS_INTERVAL_SECONDS` | int | Stats Interval Seconds - How often to log worker-pool utilization so you can decide whether to change Workers (default 600; negative disables) |

## Web UI

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `web_ui.enabled` | `WEB_UI_ENABLED` | bool | Enabled - Enable the web administration panel |
| `web_ui.path_prefix` | `WEB_UI_PATH_PREFIX` | string | Path Prefix - URL path prefix for the web UI (default: /admin) |
| `web_ui.password` | `WEB_UI_PASSWORD` | string 🔒 | Password - Password for web UI authentication. Plaintext is accepted in YAML; DB-backed config stores it as hashed:pbkdf2-sha256:... |
| `web_ui.otp_enabled` | `WEB_UI_OTP_ENABLED` | bool | OTP Enabled - Enable one-time password (TOTP) for web UI login (default: true) |
| `web_ui.moderator_path_prefix` | `WEB_UI_MODERATOR_PATH_PREFIX` | string | Moderator Path Prefix - URL path prefix for the isolated, limited moderator web UI (default: /mod; must differ from path_prefix; full path, may be nested, e.g. /admin/mod) |
| `web_ui.public_url` | `WEB_UI_PUBLIC_URL` | string | Public URL - Scheme + host only, without a path (e.g. https://bot.example.com); used for moderator login links. Empty = webhook scheme+host. UI paths come from the path prefixes. Restart after changes. |

## AI General

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `ai.enabled` | `AI_ENABLED` | bool | AI Enabled - Enable AI-powered features (content moderation, summaries, etc.) |
| `ai.chat_rules` | `AI_CHAT_RULES` | string | Chat Rules - Chat rules text used in AI prompts for content moderation |
| `ai.warning_mute` | `AI_WARNING_MUTE` | string | Warning Mute Text - Mute info text added to the warning prompt via {{mute_info}} placeholder if user is muted |
| `ai.track_reactions` | `AI_TRACK_REACTIONS` | bool | Track Reactions - Store per-message emoji reactions and feed them into AI context for summaries, creative replies and user profiles. Aggregate counts work in any chat; per-user events also need the bot to be a chat admin |
| `ai.translation_prompt.system` | `AI_TRANSLATION_PROMPT_SYSTEM` | string | Translation (System) - System prompt for general translation (links, Wikipedia events) (placeholders: `{{text}}`) |
| `ai.translation_prompt.user` | `AI_TRANSLATION_PROMPT_USER` | string | Translation (User) - User prompt for general translation (links, Wikipedia events) (placeholders: `{{text}}`) |

## AI Content Moderation

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `ai.content_moderation.enabled` | `AI_CONTENT_MODERATION_ENABLED` | bool | Enabled - Enable AI content moderation |
| `ai.content_moderation.skip_admin_users` | `AI_CONTENT_MODERATION_SKIP_ADMIN_USERS` | bool | Skip Admin Users - Skip content moderation for admin users |
| `ai.content_moderation.complaint_manual_moderation` | `AI_CONTENT_MODERATION_COMPLAINT_MANUAL_MODERATION` | bool | Manual Moderation On Complaint - When a user reports a message (reply + @bot mention) the bot first re-runs AI moderation across every configured model and acts automatically if any flags it. If every model clears it: ON (default) posts the admin decision card for manual review; OFF ends the complaint silently. |
| `ai.content_moderation.default_mute_minutes` | `AI_CONTENT_MODERATION_DEFAULT_MUTE_MINUTES` | int | Auto-Mute Duration (min) - Duration applied by the 'mute' auto-moderation action (default: 60, 0 = forever) |
| `ai.content_moderation.admin_notification_delay_seconds` | `AI_CONTENT_MODERATION_ADMIN_NOTIFICATION_DELAY_SECONDS` | int | Admin Notification Delay (sec) - Wait before verifying that the moderated message still exists and notifying the admin chat (default: 3) |
| `ai.content_moderation.vision_enabled` | `AI_CONTENT_MODERATION_VISION_ENABLED` | bool | Vision Enabled - Enable Azure Vision API for image analysis |
| `ai.content_moderation.vision_endpoint` | `AI_CONTENT_MODERATION_VISION_ENDPOINT` | string | Vision Endpoint - Azure Vision API endpoint URL |
| `ai.content_moderation.vision_api_key` | `AI_CONTENT_MODERATION_VISION_API_KEY` | string 🔒 | Vision API Key - API key for Azure Vision |
| `ai.content_moderation.content_safety_enabled` | `AI_CONTENT_MODERATION_CONTENT_SAFETY_ENABLED` | bool | Content Safety Enabled - Enable Azure Content Safety API |
| `ai.content_moderation.content_safety_endpoint` | `AI_CONTENT_MODERATION_CONTENT_SAFETY_ENDPOINT` | string | Content Safety Endpoint - Azure Content Safety API endpoint URL |
| `ai.content_moderation.content_safety_api_key` | `AI_CONTENT_MODERATION_CONTENT_SAFETY_API_KEY` | string 🔒 | Content Safety API Key - API key for Azure Content Safety |
| `ai.content_moderation.ffmpeg_enabled` | `AI_CONTENT_MODERATION_FFMPEG_ENABLED` | bool | Animation and Sticker Analysis - Enable FFmpeg-based image checks for animations and stickers, including TGS thumbnails and cached verdicts. Disabled skips these checks before downloading media; photo analysis and text/caption moderation are unchanged. Requires an enabled image-analysis provider. Default: off. |
| `ai.content_moderation.ffmpeg_path` | `AI_CONTENT_MODERATION_FFMPEG_PATH` | string | FFmpeg Path - FFmpeg executable path or command name. Default (also when empty): /usr/bin/ffmpeg, matching Docker. FFmpeg extracts frames/converts images; ffprobe is a separate executable that reads metadata/counts frames, usually bundled with FFmpeg. ffprobe is found automatically beside FFmpeg; missing ffprobe causes a logged conversion error. Use ffmpeg_enabled to opt in or out. |
| `ai.content_moderation.ai_image_analysis_enabled` | `AI_CONTENT_MODERATION_AI_IMAGE_ANALYSIS_ENABLED` | bool | AI Image Analysis - Analyze images with multimodal AI models before falling back to Azure Vision or OCR.space. Each eligible model must also have 'Use for Image Analysis' enabled. Default: off. |
| `ai.content_moderation.ai_image_analysis_prompt.system` | `AI_CONTENT_MODERATION_AI_IMAGE_ANALYSIS_PROMPT_SYSTEM` | string | AI Image Analysis (System) - System prompt for describing images, extracting visible text and identifying potentially harmful content |
| `ai.content_moderation.ai_image_analysis_prompt.user` | `AI_CONTENT_MODERATION_AI_IMAGE_ANALYSIS_PROMPT_USER` | string | AI Image Analysis (User) - User instruction sent alongside the image |
| `ai.content_moderation.vision_outside_moderation` | `AI_CONTENT_MODERATION_VISION_OUTSIDE_MODERATION` | bool | Analyze Images Outside Moderation - Also run AI / Vision / OCR.space on photos, animations and stickers in chats and topics excluded from AI moderation, so their recorded history keeps the OCR text and description. Those messages are still never moderated. Cache hits avoid image-analysis API calls. Default: off. |
| `ai.content_moderation.new_user_profile_check_enabled` | `AI_CONTENT_MODERATION_NEW_USER_PROFILE_CHECK_ENABLED` | bool | New Member Profile Check - On a new user's first message, screen their whole public profile (name, bio, profile photo, and linked personal channel name/description/photo) with AI and image analysis (Content Safety → multimodal AI → Vision → OCR.space), adding a notice to their profile if flagged. Works without Content Safety. |
| `ai.content_moderation.new_user_profile_use_full_model` | `AI_CONTENT_MODERATION_NEW_USER_PROFILE_USE_FULL_MODEL` | bool | Profile Check: Use Full Model - Judge the gathered profile text with the full model instead of the light model. Better at spotting subtle spam/scam/promo cues, at a higher per-call cost. Only affects the AI text verdict; photo screening is unchanged. Default: off (light model). |
| `ai.content_moderation.new_user_profile_prompt.system` | `AI_CONTENT_MODERATION_NEW_USER_PROFILE_PROMPT_SYSTEM` | string | New Member Profile Check (System) - System prompt for screening a new member's name, bio, photo and personal channel |
| `ai.content_moderation.new_user_profile_prompt.user` | `AI_CONTENT_MODERATION_NEW_USER_PROFILE_PROMPT_USER` | string | New Member Profile Check (User) - User prompt for screening a new member's profile (placeholders: `{{profile_text}}`) |
| `ai.content_moderation.new_user_window_hours` | `AI_CONTENT_MODERATION_NEW_USER_WINDOW_HOURS` | int | New-User Window (hours) - How long after a user's first observed message they count as 'new'. New users get a marker in the moderation context and trigger the {{new_user_rules}} placeholder (default: 24). |
| `ai.content_moderation.new_user_rules` | `AI_CONTENT_MODERATION_NEW_USER_RULES` | string | New-User Rules - Extra rules text injected into the {{new_user_rules}} moderation-prompt placeholder, only for messages from new users (see New-User Window). Empty = the placeholder expands to nothing. |
| `ai.content_moderation.full_model_first_messages` | `AI_CONTENT_MODERATION_FULL_MODEL_FIRST_MESSAGES` | int | Full-Model First Messages - Double-check a user's first N messages with the full model even when the light model found nothing, to catch subtle spam from new members. Counted per user per chat. 0 = disabled. |
| `ai.content_moderation.reply_context_max_chars` | `AI_CONTENT_MODERATION_REPLY_CONTEXT_MAX_CHARS` | int | Reply Context Max Chars - Max length (in characters) of the quoted 'in reply to' text injected into the moderation {{reply_to}} placeholder. Longer quotes are truncated with an ellipsis (never splits a character). 0 = no limit (default: 500). |
| `ai.content_moderation.ocrspace_enabled` | `AI_CONTENT_MODERATION_OCRSPACE_ENABLED` | bool | OCR.space Enabled - Enable the OCR.space cloud API (https://ocr.space/ocrapi) for text extraction from images |
| `ai.content_moderation.ocrspace_api_key` | `AI_CONTENT_MODERATION_OCRSPACE_API_KEY` | string 🔒 | OCR.space API Key - API key for OCR.space (free tier available; test key: helloworld) |
| `ai.content_moderation.ocrspace_url` | `AI_CONTENT_MODERATION_OCRSPACE_URL` | string | OCR.space URL - OCR.space endpoint, default https://api.ocr.space/parse/image |
| `ai.content_moderation.ocrspace_language` | `AI_CONTENT_MODERATION_OCRSPACE_LANGUAGE` | string | OCR.space Language - 3-letter language code (e.g. eng, rus, cze); engines 2/3 also accept 'auto' |
| `ai.content_moderation.ocrspace_engine` | `AI_CONTENT_MODERATION_OCRSPACE_ENGINE` | int | OCR.space Engine - OCR engine: 1 (default), 2 (best all-round, memes/noisy backgrounds), 3 (highest accuracy, handwriting, 200+ languages) |
| `ai.content_moderation.prompt.system` | `AI_CONTENT_MODERATION_PROMPT_SYSTEM` | string | Content Moderation (System) - System prompt for content moderation (placeholders: `{{message}}`, `{{chat_rules}}`, `{{user_profile}}`, `{{user_reputation}}`, `{{reply_to}}`, `{{new_user_rules}}`) |
| `ai.content_moderation.prompt.user` | `AI_CONTENT_MODERATION_PROMPT_USER` | string | Content Moderation (User) - User prompt for content moderation (placeholders: `{{message}}`, `{{chat_rules}}`, `{{user_profile}}`, `{{user_reputation}}`, `{{reply_to}}`, `{{new_user_rules}}`) |
| `ai.content_moderation.warning_prompt.system` | `AI_CONTENT_MODERATION_WARNING_PROMPT_SYSTEM` | string | Warning (System) - System prompt for warning message generation; blocked text is replaced with safety flags (placeholders: `{{username}}`, `{{message}}`, `{{user_message}}`, `{{moderation_verdict}}`, `{{light_verdict}}`, `{{full_verdict}}`, `{{chat_rules}}`, `{{mute_info}}`, `{{user_profile}}`, `{{user_reputation}}`, `{{reputation}}`, `{{reputation_score}}`, `{{reputation_grade}}`) |
| `ai.content_moderation.warning_prompt.user` | `AI_CONTENT_MODERATION_WARNING_PROMPT_USER` | string | Warning (User) - User prompt for warning message generation; blocked text is replaced with safety flags (placeholders: `{{username}}`, `{{message}}`, `{{user_message}}`, `{{moderation_verdict}}`, `{{light_verdict}}`, `{{full_verdict}}`, `{{chat_rules}}`, `{{mute_info}}`, `{{user_profile}}`, `{{user_reputation}}`, `{{reputation}}`, `{{reputation_score}}`, `{{reputation_grade}}`) |
| `ai.content_moderation.warning_use_full_model` | `AI_CONTENT_MODERATION_WARNING_USE_FULL_MODEL` | bool | Warnings: Use Full Model - Generate automatic and manual warning text with the full model (default: on). Turn off to use the light model and reduce token costs. Does not change moderation-verdict double-checks. |

## AI Creative Replies

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `ai.creative_replies.enabled` | `AI_CREATIVE_REPLIES_ENABLED` | bool | Enabled - Enable AI creative replies to user messages |
| `ai.creative_replies.use_full_model` | `AI_CREATIVE_REPLIES_USE_FULL_MODEL` | bool | Use Full Model - Use full model instead of light for creative replies |
| `ai.creative_replies.web_search_enabled` | `AI_CREATIVE_REPLIES_WEB_SEARCH_ENABLED` | bool | Web Search - Allow creative-reply models marked 'Use for Web Search' to search when needed through the Responses API. Search adds latency and provider tool charges; failures fall back to ordinary replies. Azure uses Grounding with Bing under separate terms, and data can leave your compliance/geography boundary. Default: off. |
| `ai.creative_replies.message_tools_enabled` | `AI_CREATIVE_REPLIES_MESSAGE_TOOLS_ENABLED` | bool | Message History Tools - Let creative-reply models query stored messages by user, current topic, literal text, or inclusive time range. Tools are read-only and locked to the current chat, use Responses API function calling, and fall back to ordinary replies if unsupported. Default: off. |
| `ai.creative_replies.message_tools_max_limit` | `AI_CREATIVE_REPLIES_MESSAGE_TOOLS_MAX_LIMIT` | int | Message Tool Max Results - Maximum messages returned by one history-tool call. Model requests are clamped to this value and an absolute ceiling of 50. Default: 20. |
| `ai.creative_replies.reputation_tool_enabled` | `AI_CREATIVE_REPLIES_REPUTATION_TOOL_ENABLED` | bool | Reputation Lookup Tool - Let creative-reply models look up a user's general reputation score breakdown and AI reputation with behavior profile, reported separately, by user ID, username, or known display name in the current chat. Independent of message history tools. Uses Responses API function calling with ordinary-reply fallback. Default: off. |
| `ai.creative_replies.context_only_current_topic` | `AI_CREATIVE_REPLIES_CONTEXT_ONLY_CURRENT_TOPIC` | bool | Current Topic Context Only - Restrict all creative-reply message context to the triggering message's topic/thread, including reply chains, recent and per-user history, adjacent messages, and message-history tools. Default: on. |
| `ai.creative_replies.max_messages` | `AI_CREATIVE_REPLIES_MAX_MESSAGES` | int | Max Messages - Max creative replies per time window (default: 3) |
| `ai.creative_replies.time_window` | `AI_CREATIVE_REPLIES_TIME_WINDOW` | int | Time Window (hours) - Time window in hours for rate limiting (default: 3) |
| `ai.creative_replies.skip_rate_limit_for_admins` | `AI_CREATIVE_REPLIES_SKIP_RATE_LIMIT_FOR_ADMINS` | bool | Skip Rate Limit for Admins - Let the super-admin and admins in any configured moderation or admin chat bypass the creative-reply rate limit. Their replies are not counted toward the shared chat limit. Other restrictions still apply. Default: off. |
| `ai.creative_replies.included_topics` | `AI_CREATIVE_REPLIES_INCLUDED_TOPICS` | []chat_topic | Included Topics - (chat, topic) pairs where creative replies are allowed. Empty = every moderation chat / any topic. Use 'Any topic' to enable a whole chat, or 'Main only' for the main area. |
| `ai.creative_replies.excluded_topics` | `AI_CREATIVE_REPLIES_EXCLUDED_TOPICS` | []chat_topic | Excluded Topics - (chat, topic) pairs where creative replies are suppressed even when otherwise included. |
| `ai.creative_replies.follow_up_only_same_user` | `AI_CREATIVE_REPLIES_FOLLOW_UP_ONLY_SAME_USER` | bool | Follow-up Only Same User - Only reply creatively to the same user in a follow-up |
| `ai.creative_replies.reply_chain_depth` | `AI_CREATIVE_REPLIES_REPLY_CHAIN_DEPTH` | int | Reply Chain Depth - Max messages to follow up the reply chain for dialog history context (default: 5) |
| `ai.creative_replies.reply_chain_max_age_hours` | `AI_CREATIVE_REPLIES_REPLY_CHAIN_MAX_AGE_HOURS` | int | Reply Chain Max Age (hours) - Stop walking the reply chain once a message is older than this many hours (default: 6) |
| `ai.creative_replies.reply_chain_adjacent_window` | `AI_CREATIVE_REPLIES_REPLY_CHAIN_ADJACENT_WINDOW` | int | Reply Chain Adjacent Window - Pick up other messages from chain participants whose message ID lies within this many slots around chain messages (0 = disabled). Age is bounded by reply_chain_max_age_hours. |
| `ai.creative_replies.prompt.system` | `AI_CREATIVE_REPLIES_PROMPT_SYSTEM` | string | Creative Reply (System) - System prompt for creative reply generation; message includes available image analysis (placeholders: `{{message}}`, `{{context}}`, `{{quote}}`, `{{user_profile}}`, `{{user_reputation}}`) |
| `ai.creative_replies.prompt.user` | `AI_CREATIVE_REPLIES_PROMPT_USER` | string | Creative Reply (User) - User prompt for creative reply generation; message includes available image analysis (placeholders: `{{message}}`, `{{context}}`, `{{quote}}`, `{{user_profile}}`, `{{user_reputation}}`) |

## AI Morning Greeting

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `ai.morning_greeting.enabled` | `AI_MORNING_GREETING_ENABLED` | bool | Enabled - Enable daily morning greeting |
| `ai.morning_greeting.use_ai` | `AI_MORNING_GREETING_USE_AI` | bool | Use AI - Use AI to generate greeting (if disabled, shows holidays, events and weather only) |
| `ai.morning_greeting.use_full_model` | `AI_MORNING_GREETING_USE_FULL_MODEL` | bool | Use Full Model - Use full model instead of light for morning greeting |
| `ai.morning_greeting.time` | `AI_MORNING_GREETING_TIME` | string | Time - Time for morning greeting (HH:MM format, default: 08:00) |
| `ai.morning_greeting.post_to` | `AI_MORNING_GREETING_POST_TO` | []chat_topic | Post To - (chat, topic) destinations for the greeting. Leave empty to post to every moderation chat in its main area. |
| `ai.morning_greeting.prompt.system` | `AI_MORNING_GREETING_PROMPT_SYSTEM` | string | Morning Greeting (System) - System prompt for morning greeting generation (placeholders: `{{weekday}}`, `{{date}}`, `{{weather}}`, `{{holidays}}`, `{{events}}`) |
| `ai.morning_greeting.prompt.user` | `AI_MORNING_GREETING_PROMPT_USER` | string | Morning Greeting (User) - User prompt for morning greeting generation (placeholders: `{{weekday}}`, `{{date}}`, `{{weather}}`, `{{holidays}}`, `{{events}}`) |

## AI Daily Summary

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `ai.daily_summary.enabled` | `AI_DAILY_SUMMARY_ENABLED` | bool | Enabled - Enable daily chat summary |
| `ai.daily_summary.time` | `AI_DAILY_SUMMARY_TIME` | string | Time - Time for daily summary (HH:MM format, default: 02:00) |
| `ai.daily_summary.use_full_model` | `AI_DAILY_SUMMARY_USE_FULL_MODEL` | bool | Use Full Model - Use full model instead of light for daily summary |
| `ai.daily_summary.post_to` | `AI_DAILY_SUMMARY_POST_TO` | []chat_topic | Post To - (chat, topic) destinations for the summary. Empty = post to every moderation chat in its main area. Listing the same chat with several topics re-posts the same text in each topic. |
| `ai.daily_summary.prompt.system` | `AI_DAILY_SUMMARY_PROMPT_SYSTEM` | string | Daily Summary (System) - System prompt for daily summary generation (placeholders: `{{messages}}`) |
| `ai.daily_summary.prompt.user` | `AI_DAILY_SUMMARY_PROMPT_USER` | string | Daily Summary (User) - User prompt for daily summary generation (placeholders: `{{messages}}`) |

## AI Message Summaries

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `ai.message_summaries.enabled` | `AI_MESSAGE_SUMMARIES_ENABLED` | bool | Enabled - Enable AI summaries for long messages |
| `ai.message_summaries.use_full_model` | `AI_MESSAGE_SUMMARIES_USE_FULL_MODEL` | bool | Use Full Model - Use full model instead of light for message summaries |
| `ai.message_summaries.light_model_threshold` | `AI_MESSAGE_SUMMARIES_LIGHT_MODEL_THRESHOLD` | int | Light Model Threshold - Force light model when text exceeds this character count (0 = disabled) |
| `ai.message_summaries.min_length` | `AI_MESSAGE_SUMMARIES_MIN_LENGTH` | int | Min Length - Minimum message length for summary (default: 1000) |
| `ai.message_summaries.included_topics` | `AI_MESSAGE_SUMMARIES_INCLUDED_TOPICS` | []chat_topic | Included Topics - (chat, topic) pairs where long-message summarization runs. Empty = every moderation chat / any topic. |
| `ai.message_summaries.excluded_topics` | `AI_MESSAGE_SUMMARIES_EXCLUDED_TOPICS` | []chat_topic | Excluded Topics - (chat, topic) pairs excluded from message summarization. |
| `ai.message_summaries.excluded_user_ids` | `AI_MESSAGE_SUMMARIES_EXCLUDED_USER_IDS` | []int64 | Excluded User IDs - User IDs excluded from message summaries |
| `ai.message_summaries.prompt.system` | `AI_MESSAGE_SUMMARIES_PROMPT_SYSTEM` | string | Message Summary (System) - System prompt for message summarization (placeholders: `{{message}}`) |
| `ai.message_summaries.prompt.user` | `AI_MESSAGE_SUMMARIES_PROMPT_USER` | string | Message Summary (User) - User prompt for message summarization (placeholders: `{{message}}`) |

## AI Link Summaries

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `ai.link_summaries.enabled` | `AI_LINK_SUMMARIES_ENABLED` | bool | Enabled - Enable AI summaries for shared links |
| `ai.link_summaries.use_full_model` | `AI_LINK_SUMMARIES_USE_FULL_MODEL` | bool | Use Full Model - Use full model instead of light for link summaries and translation |
| `ai.link_summaries.light_model_threshold` | `AI_LINK_SUMMARIES_LIGHT_MODEL_THRESHOLD` | int | Light Model Threshold - Force light model when text exceeds this character count (0 = disabled) |
| `ai.link_summaries.excluded_domains` | `AI_LINK_SUMMARIES_EXCLUDED_DOMAINS` | []string | Excluded Domains - Domains excluded from link summarization |
| `ai.link_summaries.excluded_extensions` | `AI_LINK_SUMMARIES_EXCLUDED_EXTENSIONS` | []string | Excluded Extensions - File extensions to skip (e.g. .pdf, .doc*), supports wildcards |
| `ai.link_summaries.url_rewrite_rules` | `AI_LINK_SUMMARIES_URL_REWRITE_RULES` | []string | URL Rewrite Rules - Enter one regex => replacement rule per line. The first enabled match wins; if the rewritten URL fails, the original link is used. Use ${1} for capture groups. Lines starting with # are disabled. |
| `ai.link_summaries.private_rewrite_origins` | `AI_LINK_SUMMARIES_PRIVATE_REWRITE_ORIGINS` | []string | Private Rewrite Origins - Allow only trusted HTTP(S) origins for rewritten links, e.g. http://extractor:8080. No trailing slash. Empty keeps private and loopback targets blocked. |
| `ai.link_summaries.excluded_user_ids` | `AI_LINK_SUMMARIES_EXCLUDED_USER_IDS` | []int64 | Excluded User IDs - User IDs excluded from link summarization |
| `ai.link_summaries.included_topics` | `AI_LINK_SUMMARIES_INCLUDED_TOPICS` | []chat_topic | Included Topics - (chat, topic) pairs where link summaries are generated. Empty = every moderation chat / any topic. |
| `ai.link_summaries.excluded_topics` | `AI_LINK_SUMMARIES_EXCLUDED_TOPICS` | []chat_topic | Excluded Topics - (chat, topic) pairs excluded from link summarization. |
| `ai.link_summaries.extractor_api_key` | `AI_LINK_SUMMARIES_EXTRACTOR_API_KEY` | string 🔒 | Extractor API Key - API key for ExtractorAPI service |
| `ai.link_summaries.diffbot_api_key` | `AI_LINK_SUMMARIES_DIFFBOT_API_KEY` | string 🔒 | Diffbot API Key - API key for Diffbot service |
| `ai.link_summaries.cloudflare_account_id` | `AI_LINK_SUMMARIES_CLOUDFLARE_ACCOUNT_ID` | string | Cloudflare Account ID - Cloudflare account ID for Browser Rendering API |
| `ai.link_summaries.cloudflare_api_token` | `AI_LINK_SUMMARIES_CLOUDFLARE_API_TOKEN` | string 🔒 | Cloudflare API Token - API token with Browser Rendering - Edit permission |
| `ai.link_summaries.cookies` | `AI_LINK_SUMMARIES_COOKIES` | string 🔒 | Cookies - Cookies to pass when fetching link content (e.g. name1=value1; name2=value2) |
| `ai.link_summaries.user_agent` | `AI_LINK_SUMMARIES_USER_AGENT` | string | User Agent - Custom User-Agent header for Cloudflare Browser Rendering and manual extraction |
| `ai.link_summaries.content_language` | `AI_LINK_SUMMARIES_CONTENT_LANGUAGE` | string | Content Language - Expected language of link content |
| `ai.link_summaries.max_extracted_content_length` | `AI_LINK_SUMMARIES_MAX_EXTRACTED_CONTENT_LENGTH` | int | Max Extracted Content Length - Maximum characters to extract from links (default: 4096) |
| `ai.link_summaries.max_download_size_bytes` | `AI_LINK_SUMMARIES_MAX_DOWNLOAD_SIZE_BYTES` | int | Max Download Size (bytes) - Maximum page download size in bytes (default: 1048576 = 1 MB) |
| `ai.link_summaries.min_summary_length` | `AI_LINK_SUMMARIES_MIN_SUMMARY_LENGTH` | int | Min Summary Length - Reject AI summaries shorter than this many characters and try the next model. If no model succeeds after a short summary, use web-search recovery if enabled (0 = disabled) |
| `ai.link_summaries.web_search_fallback_enabled` | `AI_LINK_SUMMARIES_WEB_SEARCH_FALLBACK_ENABLED` | bool | Web Search Fallback - After extraction fails, send the URL to a model marked 'Use for Web Search' to find the original or a repost. No verified result means no summary. URLs are shared with the provider. Default: off. |
| `ai.link_summaries.prompt.system` | `AI_LINK_SUMMARIES_PROMPT_SYSTEM` | string | Link Summary (System) - System prompt for link content summarization (placeholders: `{{title}}`, `{{url}}`, `{{content}}`, `{{truncated_suffix}}`) |
| `ai.link_summaries.prompt.user` | `AI_LINK_SUMMARIES_PROMPT_USER` | string | Link Summary (User) - User prompt for link content summarization (placeholders: `{{title}}`, `{{url}}`, `{{content}}`, `{{truncated_suffix}}`) |

## AI External Data

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `ai.external_data.weather_latitude` | `AI_EXTERNAL_DATA_WEATHER_LATITUDE` | float64 | Weather Latitude - Latitude for weather data (default: 50.088 - Prague) |
| `ai.external_data.weather_longitude` | `AI_EXTERNAL_DATA_WEATHER_LONGITUDE` | float64 | Weather Longitude - Longitude for weather data (default: 14.4208 - Prague) |
| `ai.external_data.holidays_country` | `AI_EXTERNAL_DATA_HOLIDAYS_COUNTRY` | string | Holidays Country - ISO country code for holidays (default: CZ) |
| `ai.external_data.wikipedia_language` | `AI_EXTERNAL_DATA_WIKIPEDIA_LANGUAGE` | string | Wikipedia Language - Language for Wikipedia on-this-day events (default: cs) |
| `ai.external_data.translate_wikipedia` | `AI_EXTERNAL_DATA_TRANSLATE_WIKIPEDIA` | bool | Translate Wikipedia - Translate Wikipedia events via AI (default: true) |

## RSS Feeds

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `ai.rss.use_full_model` | `AI_RSS_USE_FULL_MODEL` | bool | Use Full Model - Use full model instead of light for RSS translation and summarization |
| `ai.rss.light_model_threshold` | `AI_RSS_LIGHT_MODEL_THRESHOLD` | int | Light Model Threshold - Force light model when RSS text exceeds this character count (0 = disabled) |
| `ai.rss.translation_prompt.system` | `AI_RSS_TRANSLATION_PROMPT_SYSTEM` | string | RSS Translation (System) - System prompt for RSS feed translation (falls back to ai.translation_prompt) (placeholders: `{{text}}`) |
| `ai.rss.translation_prompt.user` | `AI_RSS_TRANSLATION_PROMPT_USER` | string | RSS Translation (User) - User prompt for RSS feed translation (falls back to ai.translation_prompt) (placeholders: `{{text}}`) |
| `ai.rss.summary_prompt.system` | `AI_RSS_SUMMARY_PROMPT_SYSTEM` | string | RSS Summary (System) - System prompt for RSS feed summarization (placeholders: `{{text}}`) |
| `ai.rss.summary_prompt.user` | `AI_RSS_SUMMARY_PROMPT_USER` | string | RSS Summary (User) - User prompt for RSS feed summarization (placeholders: `{{text}}`) |

## Website Watch

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `ai.website_watch.use_full_model` | `AI_WEBSITE_WATCH_USE_FULL_MODEL` | bool | Use Full Model - Use the full model instead of the light one to analyze page changes |
| `ai.website_watch.light_model_threshold` | `AI_WEBSITE_WATCH_LIGHT_MODEL_THRESHOLD` | int | Light Model Threshold - Force the light model when the diff exceeds this character count (0 = disabled) |
| `ai.website_watch.max_content_length` | `AI_WEBSITE_WATCH_MAX_CONTENT_LENGTH` | int | Max Content Length - How much extracted page text is stored and compared, in characters (default 8192) |
| `ai.website_watch.max_diff_length` | `AI_WEBSITE_WATCH_MAX_DIFF_LENGTH` | int | Max Diff Length - How much of the diff is sent to the AI, in characters (default 4096) |
| `ai.website_watch.no_changes_marker` | `AI_WEBSITE_WATCH_NO_CHANGES_MARKER` | string | No-Changes Marker - The exact answer the AI must return when a change is not worth reporting; nothing is posted then (default NO_CHANGES) |
| `ai.website_watch.prompt.system` | `AI_WEBSITE_WATCH_PROMPT_SYSTEM` | string | Website Change (System) - System prompt for describing what changed on a watched page (placeholders: `{{name}}`, `{{url}}`, `{{diff}}`, `{{previous}}`, `{{current}}`, `{{marker}}`) |
| `ai.website_watch.prompt.user` | `AI_WEBSITE_WATCH_PROMPT_USER` | string | Website Change (User) - User prompt for describing what changed on a watched page (placeholders: `{{name}}`, `{{url}}`, `{{diff}}`, `{{previous}}`, `{{current}}`, `{{marker}}`) |

## AI User Profiles

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `ai.user_profiles.enabled` | `AI_USER_PROFILES_ENABLED` | bool | Enabled - Enable daily AI-generated user behavior profiles |
| `ai.user_profiles.time` | `AI_USER_PROFILES_TIME` | string | Time - Time of day to run the AI user-profile update task (HH:MM) |
| `ai.user_profiles.prompt.system` | `AI_USER_PROFILES_PROMPT_SYSTEM` | string | New Profile (System) - System prompt for generating new user profiles (placeholders: `{{username}}`, `{{messages}}`, `{{previous_days_messages}}`) |
| `ai.user_profiles.prompt.user` | `AI_USER_PROFILES_PROMPT_USER` | string | New Profile (User) - User prompt for generating new user profiles (placeholders: `{{username}}`, `{{messages}}`, `{{previous_days_messages}}`) |
| `ai.user_profiles.update_prompt.system` | `AI_USER_PROFILES_UPDATE_PROMPT_SYSTEM` | string | Update Profile (System) - System prompt for updating existing user profiles (placeholders: `{{username}}`, `{{messages}}`, `{{existing_profile}}`, `{{previous_days_messages}}`) |
| `ai.user_profiles.update_prompt.user` | `AI_USER_PROFILES_UPDATE_PROMPT_USER` | string | Update Profile (User) - User prompt for updating existing user profiles (placeholders: `{{username}}`, `{{messages}}`, `{{existing_profile}}`, `{{previous_days_messages}}`) |
| `ai.user_profiles.skip_forever_muted_users` | `AI_USER_PROFILES_SKIP_FOREVER_MUTED_USERS` | bool | Skip Forever-Muted Users - Don't build or update AI profiles for permanently muted users |
| `ai.user_profiles.previous_days_messages_count` | `AI_USER_PROFILES_PREVIOUS_DAYS_MESSAGES_COUNT` | int | Previous-Days Messages - How many older messages (from before the current analysis window) to include via the {{previous_days_messages}} placeholder; 0 = default 10 |

## User Profiles (Tracking)

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `user_profiles.enabled` | `USER_PROFILES_ENABLED` | bool | Enabled - Track username/display-name history, first-seen-per-chat timestamps, and per-day message counts (independent from AI profiles) |
| `user_profiles.disable_username_reuse_alerts` | `USER_PROFILES_DISABLE_USERNAME_REUSE_ALERTS` | bool | Disable Username-Reuse Alerts - Suppress the admin-chat notification fired when a new user_id appears with a @username previously held by a different user_id (tracking still runs) |

## Reputation

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `reputation.enabled` | `REPUTATION_ENABLED` | bool | Enabled - Enable event-based, chat-local reputation scoring (default: on) |
| `reputation.ai_profile_affects_score` | `REPUTATION_AI_PROFILE_AFFECTS_SCORE` | bool | AI Profile Affects Score - Include the stored AI behavior-profile verdict in event-based reputation scores (default: on) |
| `reputation.positive_reaction_emojis` | `REPUTATION_POSITIVE_REACTION_EMOJIS` | []string | Positive Reaction Emojis - Reactions that add community reputation |
| `reputation.negative_reaction_emojis` | `REPUTATION_NEGATIVE_REACTION_EMOJIS` | []string | Negative Reaction Emojis - Reactions that deduct community reputation |
| `reputation.clean_messages_per_point` | `REPUTATION_CLEAN_MESSAGES_PER_POINT` | int | Clean Messages Per Point - Trigger-free messages required for one recovery event |
| `reputation.clean_messages_daily_max` | `REPUTATION_CLEAN_MESSAGES_DAILY_MAX` | int | Daily Clean-Message Cap - Maximum messages per day that can advance recovery |

## Reputation - Weights

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `reputation.weights.positive_reaction` | `REPUTATION_WEIGHTS_POSITIVE_REACTION` | float64 | Positive Reaction Weight - Points per positive reaction before the per-message cap |
| `reputation.weights.negative_reaction` | `REPUTATION_WEIGHTS_NEGATIVE_REACTION` | float64 | Negative Reaction Weight - Points per negative reaction before the per-message cap |
| `reputation.weights.delete` | `REPUTATION_WEIGHTS_DELETE` | float64 | Delete Weight - Penalty for a confirmed message deletion |
| `reputation.weights.warning` | `REPUTATION_WEIGHTS_WARNING` | float64 | Warning Weight - Penalty for a confirmed warning |
| `reputation.weights.short_mute` | `REPUTATION_WEIGHTS_SHORT_MUTE` | float64 | Short Mute Weight - Penalty for a mute shorter than 24 hours |
| `reputation.weights.long_mute` | `REPUTATION_WEIGHTS_LONG_MUTE` | float64 | Long Mute Weight - Penalty for a mute of at least 24 hours |
| `reputation.weights.permanent_mute` | `REPUTATION_WEIGHTS_PERMANENT_MUTE` | float64 | Permanent Mute Weight - Penalty for a permanent mute |
| `reputation.weights.clean_recovery` | `REPUTATION_WEIGHTS_CLEAN_RECOVERY` | float64 | Clean Recovery Weight - Recovery earned per clean-message interval; never raises score above neutral |
| `reputation.weights.profile_screening_text` | `REPUTATION_WEIGHTS_PROFILE_SCREENING_TEXT` | float64 | Profile Screening Text Weight - Persistent global adjustment per suspicious Telegram profile text finding |
| `reputation.weights.profile_screening_photo` | `REPUTATION_WEIGHTS_PROFILE_SCREENING_PHOTO` | float64 | Profile Screening Photo Weight - Persistent global adjustment per Content Safety profile/channel photo finding |
| `reputation.weights.ai_very_bad` | `REPUTATION_WEIGHTS_AI_VERY_BAD` | float64 | AI Very Bad Weight - Weak adjustment when the AI behavior profile says very_bad |
| `reputation.weights.ai_bad` | `REPUTATION_WEIGHTS_AI_BAD` | float64 | AI Bad Weight - Weak adjustment when the AI behavior profile says bad |
| `reputation.weights.ai_neutral` | `REPUTATION_WEIGHTS_AI_NEUTRAL` | float64 | AI Neutral Weight - Adjustment when the AI behavior profile says neutral |
| `reputation.weights.ai_good` | `REPUTATION_WEIGHTS_AI_GOOD` | float64 | AI Good Weight - Weak adjustment when the AI behavior profile says good |
| `reputation.weights.ai_very_good` | `REPUTATION_WEIGHTS_AI_VERY_GOOD` | float64 | AI Very Good Weight - Weak adjustment when the AI behavior profile says very_good |

## Reputation - Half-Lives

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `reputation.half_life_days.reaction` | `REPUTATION_HALF_LIFE_DAYS_REACTION` | float64 | Reaction Half-Life - Days until reaction evidence loses half its effect; 0 disables decay |
| `reputation.half_life_days.delete` | `REPUTATION_HALF_LIFE_DAYS_DELETE` | float64 | Delete Half-Life - Days until delete evidence loses half its effect; 0 disables decay |
| `reputation.half_life_days.warning` | `REPUTATION_HALF_LIFE_DAYS_WARNING` | float64 | Warning Half-Life - Days until warning evidence loses half its effect; 0 disables decay |
| `reputation.half_life_days.mute` | `REPUTATION_HALF_LIFE_DAYS_MUTE` | float64 | Mute Half-Life - Days until mute evidence loses half its effect; 0 disables decay |
| `reputation.half_life_days.ai` | `REPUTATION_HALF_LIFE_DAYS_AI` | float64 | AI Half-Life - Days until the current AI assessment loses half its effect; 0 disables decay |

## Reputation - Limits

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `reputation.limits.min_score` | `REPUTATION_LIMITS_MIN_SCORE` | float64 | Minimum Score - Lower bound for the final score |
| `reputation.limits.max_score` | `REPUTATION_LIMITS_MAX_SCORE` | float64 | Maximum Score - Upper bound for the final score |
| `reputation.limits.community_min` | `REPUTATION_LIMITS_COMMUNITY_MIN` | float64 | Community Minimum - Lower bound for all reaction evidence combined |
| `reputation.limits.community_max` | `REPUTATION_LIMITS_COMMUNITY_MAX` | float64 | Community Maximum - Upper bound for all reaction evidence combined |
| `reputation.limits.ai_min` | `REPUTATION_LIMITS_AI_MIN` | float64 | AI Minimum - Lower bound for AI profile evidence |
| `reputation.limits.ai_max` | `REPUTATION_LIMITS_AI_MAX` | float64 | AI Maximum - Upper bound for AI profile evidence |
| `reputation.limits.profile_screening_min` | `REPUTATION_LIMITS_PROFILE_SCREENING_MIN` | float64 | Profile Screening Minimum - Lower bound for persistent Telegram profile-screening evidence |
| `reputation.limits.recovery_max` | `REPUTATION_LIMITS_RECOVERY_MAX` | float64 | Recovery Maximum - Maximum clean-behavior recovery points |
| `reputation.limits.reaction_per_message` | `REPUTATION_LIMITS_REACTION_PER_MESSAGE` | float64 | Reaction Per-Message Cap - Maximum absolute points one message can receive from each reaction polarity |

## Reputation - Thresholds

| YAML Key | ENV | Type | Description |
|---|---|---|---|
| `reputation.thresholds.very_bad` | `REPUTATION_THRESHOLDS_VERY_BAD` | float64 | Very Bad Threshold - Scores at or below this value are very_bad |
| `reputation.thresholds.bad` | `REPUTATION_THRESHOLDS_BAD` | float64 | Bad Threshold - Scores below this value are bad |
| `reputation.thresholds.good` | `REPUTATION_THRESHOLDS_GOOD` | float64 | Good Threshold - Scores above this value are good |
| `reputation.thresholds.very_good` | `REPUTATION_THRESHOLDS_VERY_GOOD` | float64 | Very Good Threshold - Scores at or above this value are very_good |
