<div align="center">

# WhatsApp MCP Server

**Give AI assistants access to your WhatsApp conversations**

A fork of [felipeadeildo/whatsapp-mcp](https://github.com/felipeadeildo/whatsapp-mcp) with replies, reactions, polls, files, groups, contact search and fixes. Unofficial: WhatsApp can block the account that uses it.

[![Go Version](https://img.shields.io/badge/Go-1.25%2B-00ADD8?style=flat&logo=go)](https://go.dev/)
[![MCP Protocol](https://img.shields.io/badge/MCP-Compatible-7C3AED?style=flat)](https://modelcontextprotocol.io)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?style=flat&logo=docker&logoColor=white)](https://www.docker.com/)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg?style=flat)](LICENSE)
[![Ask DeepWiki](https://deepwiki.com/badge.svg)](https://deepwiki.com/felipeadeildo/whatsapp-mcp)

*Built with [whatsmeow](https://github.com/tulir/whatsmeow) and [mcp-go](https://github.com/mark3labs/mcp-go)*

[Features](#-features) • [Quick Start](#-quick-start) • [Architecture](#-architecture) • [MCP Integration](#-mcp-integration)

</div>

## 🎯 What is This?

A **Model Context Protocol (MCP) server** that bridges WhatsApp and AI assistants like Claude. It exposes your WhatsApp messages through standardized MCP tools, prompts, and resources - allowing AI to read, search, and send messages on your behalf.

**The Vision:** Let AI handle your WhatsApp conversations intelligently, with full context and natural language understanding.

```
You: "Summarize what João said about the budget meeting"
AI:  *searches all your chats* → "João mentioned in the Tech Team group..."

You: "Reply to Maria's last message and schedule lunch"
AI:  *reads context, sends reply* → "Sent! I've proposed Thursday at noon"
```

## ✨ Features

### Core Capabilities

- **📱 Full WhatsApp Integration** - Connect to WhatsApp Web using your existing account
- **💾 Local-First Storage** - All messages stored in SQLite, synced in real-time
- **🔍 Powerful Search** - Pattern matching, cross-chat queries, sender filtering
- **⏱️ Timezone Support** - Messages displayed in your local timezone
- **📥 On-Demand Loading** - Fetch older messages from WhatsApp servers as needed
- **🔐 Secure by Design** - API key authentication, local data storage, HTTPS ready

### MCP Features

This server implements the full MCP specification with:

- **7 Tools** for WhatsApp operations
- **4 Prompts** for common workflows
- **4 Resources** for interactive guides
- **Server Instructions** for optimal AI interactions

#### Tools

| Tool | Purpose | Highlights |
|------|---------|-----------|
| `list_chats` | Browse conversations | Ordered by recent activity |
| `get_chat_messages` | Read specific chat | Pagination, sender filtering |
| `search_messages` | Search across all chats | Wildcards; filter by chat, sender, date range; matches file names |
| `find_chat` | Locate chat by name | Fuzzy search support |
| `send_message` | Send WhatsApp messages | To any chat or group |
| `send_image` | Send an image + caption | Local file, uploaded to WhatsApp |
| `send_link` | Send text with a link preview | Fetches og: tags, builds thumbnail |
| `load_more_messages` | Fetch older history | On-demand from servers |
| `get_my_info` | Get your profile info | JID, name, status, picture |
| `list_media` | List media in chats | Filter by chat and type |
| `get_media` | Read a media file | Returns image/blob to the client |
| `send_reply` | Reply to a specific message | Shows as a quote |
| `react` | React with an emoji | Empty emoji removes |
| `edit_message` / `delete_message` | Edit or delete for everyone | Own messages; others' as group admin |
| `send_poll` | Send a poll | Single or multiple answers |
| `send_file` | Send video, audio, voice note or document | File on the server's disk |
| `send_location` / `send_contact` | Share a pin or a contact card | |
| `mark_read` | Send read receipts | Latest messages in a chat |
| `set_disappearing_messages` | Disappearing messages | off, 24h, 7d, 90d |
| `create_group` | Create a group | Optional admins-only; returns invite link for anyone who could not be added |
| `add_group_participants` | Add members | Per-person result + invite link |
| `update_group_participants` | Remove / promote / demote | |
| `update_group_settings` | Name, description, photo, admins-only, locked | Only given fields change |
| `get_group_info` / `list_groups` | Members of a group / all your groups | |
| `get_invite_link` / `join_group` / `leave_group` | Invite links, join (with preview), leave | |
| `search_contacts` | Search your WhatsApp contacts | Finds people without a chat; accent-insensitive |
| `check_on_whatsapp` | Which numbers have WhatsApp | Before adding to a group |
| `get_contact_info` | Name, About, profile picture | |
| `get_presence` | Online now / last seen | Only if the contact shares it; you appear online while it runs |
| `set_chat_state` | Show typing / recording | |
| `block_contact` / `set_about` | Block list, your About text | |

#### Prompts

Pre-built workflows that guide AI assistants:

- **`search_person_messages`** - Find ALL messages from someone across all chats
- **`get_context_about_person`** - Comprehensive analysis of someone's messages
- **`analyze_conversation`** - Summarize recent chat activity
- **`search_keyword`** - Find specific topics across conversations

#### Resources

Interactive documentation embedded in the MCP server:

- **Cross-Chat Search Guide** - Master advanced search workflows
- **Workflow Guide** - Common operations and best practices
- **JID Format Guide** - Understanding WhatsApp identifiers
- **Search Patterns Guide** - Wildcards and pattern matching

## 🏗️ Architecture

```mermaid
graph TB
    subgraph "AI Client"
        A[AI Assistant <br/> e.g., Claude Web]
    end

    subgraph "WhatsApp MCP Server"
        B[MCP HTTP Server :8080]
        C[MCP Layer]
        D[WhatsApp Client]
        E[(SQLite Database)]

        B -->|/mcp endpoint| C
        B -->|/health| B

        C -->|Tools| C1[list_chats<br/>get_chat_messages<br/>search_messages<br/>find_chat<br/>send_message<br/>send_image<br/>send_link<br/>load_more_messages<br/>get_my_info<br/>list_media<br/>get_media]
        C -->|Prompts| C2[search_person_messages<br/>get_context_about_person<br/>analyze_conversation<br/>search_keyword]
        C -->|Resources| C3[Workflow Guides<br/>Search Patterns<br/>JID Format]

        C1 -.->|read/write| E
        C1 -.->|send| D

        D -->|sync messages| E
        D <-->|WhatsApp Protocol| F
    end

    subgraph "WhatsApp"
        F[WhatsApp Servers]
    end

    A <-->|Streamable HTTP<br/>API Key Auth| B

    style A fill:#4A90E2,stroke:#2E5C8A,stroke-width:2px,color:#000
    style B fill:#F5A623,stroke:#C67E1B,stroke-width:2px,color:#000
    style C fill:#9013FE,stroke:#6B0FC7,stroke-width:2px,color:#fff
    style C1 fill:#50E3C2,stroke:#3AAA94,stroke-width:2px,color:#000
    style C2 fill:#BD10E0,stroke:#9012FE,stroke-width:2px,color:#fff
    style C3 fill:#F5A623,stroke:#C67E1B,stroke-width:2px,color:#000
    style D fill:#50E3C2,stroke:#3AAA94,stroke-width:2px,color:#000
    style E fill:#E85D75,stroke:#B5475C,stroke-width:2px,color:#fff
    style F fill:#25D366,stroke:#1DA851,stroke-width:2px,color:#000
```

### How It Works

1. **Initial Sync** - WhatsApp sends message history on first connection
2. **Real-Time Updates** - All new messages automatically stored in SQLite
3. **MCP Exposure** - Tools, prompts, and resources expose functionality to AI
4. **On-Demand Loading** - Fetch older messages from WhatsApp when needed
5. **AI Integration** - Claude (or any MCP client) accesses WhatsApp through standardized protocol

## 🚀 Quick Start

### Prerequisites

- **Go 1.26.0+** (for local setup) or **Docker** (recommended)
- **WhatsApp account** (will be linked via QR code)
- **MCP-compatible AI client** (Claude, Cursor, etc.)

### Option 1: Docker Setup (Recommended)

1. **Clone and configure**
   ```bash
   git clone https://github.com/benjaminmateev/whatsapp-mcp
   cd whatsapp-mcp
   cp .env.example .env
   # Edit .env with your settings (API key, timezone, etc.)
   ```

2. **Start the server**
   ```bash
   docker compose up -d
   ```

3. **Link WhatsApp**
   ```bash
   # View logs to see QR code
   docker compose logs -f whatsapp-mcp

   # Scan QR code with WhatsApp mobile app:
   # Settings → Linked Devices → Link a Device
   ```

4. **Verify it's running**
   ```bash
   curl http://localhost:8080/health
   # Expected: "OK"
   ```

### Option 2: Local Setup

1. **Install dependencies**
   ```bash
   git clone https://github.com/benjaminmateev/whatsapp-mcp
   cd whatsapp-mcp
   go mod download    # pulls whatsmeow, mcp-go, golang.org/x/image
   go build .         # optional: verify it compiles before first run
   ```

2. **Configure environment**
   ```bash
   cp .env.example .env
   # Edit .env with your settings
   ```

3. **Run the server**
   ```bash
   go run main.go
   ```

4. **Link WhatsApp** (scan the QR code shown in the terminal)

   Each installation links **its own** WhatsApp account. The session lives in
   `data/` and `.env`, both gitignored, so nothing about an existing install
   travels with the repository. Pulling this code never gives you access to
   anyone else's messages, and running it means scanning the QR with your own
   phone: WhatsApp → Settings → Linked Devices → Link a Device.

   The linked session persists across restarts. Delete `data/` to unlink and
   start over.

## 🔌 MCP Integration

### Connect to Claude Desktop

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "whatsapp": {
      "type": "http",
      "url": "http://localhost:8080/mcp",
      "headers": {
        "Authorization": "Bearer your-secret-api-key"
      }
    }
  }
}
```

### Connect to Other MCP Clients

The server exposes a Streamable HTTP endpoint compatible with any MCP client:

- **URL:** `http://localhost:8080/mcp`
- **Transport:** Streamable HTTP
- **Authentication:** Two methods supported (Bearer header preferred)

**Option A — Authorization header (recommended):**

Keeps the key out of URLs, proxy logs, and shell history.

```json
{
  "mcpServers": {
    "whatsapp": {
      "type": "http",
      "url": "http://localhost:8080/mcp",
      "headers": {
        "Authorization": "Bearer your-secret-api-key"
      }
    }
  }
}
```

**Option B — Key in URL path (backward compatible):**

Existing clients using `/mcp/{key}` continue to work unchanged.

```json
{
  "mcpServers": {
    "whatsapp": {
      "url": "http://localhost:8080/mcp/your-secret-api-key",
      "type": "http"
    }
  }
}
```

## 🎨 Usage Examples

Once connected, your AI assistant can:

### Search for People
```
You: "Find all messages from Arthur across all my chats"
AI: [Uses search_person_messages prompt]
    → Finds messages in DMs, groups, everywhere
    → Analyzes communication patterns
    → Provides context about Arthur
```

### Analyze Conversations
```
You: "What did we discuss in the Tech Team group this week?"
AI: [Uses analyze_conversation prompt]
    → Reads recent messages
    → Summarizes key topics
    → Lists action items and deadlines
```

### Smart Messaging
```
You: "Tell Maria I'll be 10 minutes late"
AI: [Uses find_chat + send_message]
    → Finds Maria's chat
    → Sends contextual message
    → Confirms delivery
```

### Deep Search
```
You: "Find all mentions of 'budget meeting' in any chat"
AI: [Uses search_keyword prompt]
    → Searches across all conversations
    → Shows context around each mention
    → Orders by relevance/date
```

## 🤖 Sending Messages (for AI agents)

Everything an agent needs to send text, images and link previews. Read this before
calling any `send_*` tool.

### Before anything: the server must be linked

Every `send_*` call acts as the WhatsApp account this server instance is linked to.
A fresh clone is linked to nothing — run it once and scan the QR code (see Quick
Start). `get_my_info` confirms which account is active; if it errors with "WhatsApp
is not connected", the server is running but not linked, and no send will work.

Sessions are per-install and stored in gitignored `data/`. Cloning this repo never
inherits someone else's account.

### The three send tools

| Tool | Arguments | Use when |
|------|-----------|----------|
| `send_message` | `chat_jid`, `text` | Plain text. A URL in it arrives **without** a preview card. |
| `send_image` | `chat_jid`, `image_path`, `caption?` | Sending a picture. Caption rides along in the same message. |
| `send_link` | `chat_jid`, `text` | The text contains a URL you want rendered as a preview card. |

Always resolve `chat_jid` with `find_chat` or `list_chats` first — never construct one
by hand. A JID looks like `4915112345678@s.whatsapp.net` (DM) or `...@g.us` (group).

### `image_path` is a path on the SERVER

`send_image` reads the file from the filesystem of the machine running this server, not
from the machine the MCP client runs on. If they are different hosts, copy the file over
first:

```bash
scp poster.png user@server:/path/to/outbox/
```

Then pass the absolute server-side path: `/path/to/outbox/poster.png`.

The file must be a real image — the server sniffs the MIME type from the bytes and
rejects anything that is not `image/*`.

### Why `send_link` exists

WhatsApp link previews are built by the **sending** client, not the receiving one. The
official app fetches the page, renders a thumbnail, and ships that as message metadata.
A library that sends raw text therefore produces a bare blue URL on the recipient's
screen, no matter how long they wait.

`send_link` does what the app does:

1. Finds the first URL in `text`
2. Fetches the page (512 KB cap, 20 s timeout, browser-ish User-Agent)
3. Parses `og:title`, `og:description`, `og:image`
4. Downloads and scales that image to a ≤320 px JPEG (~20 KB)
5. Attaches all of it to an `ExtendedTextMessage`

**Only the first URL gets a card.** Order the text deliberately: whichever link you put
first owns the preview. If the page cannot be fetched, the message still sends — just
without a card, never an error.

Some sites (Instagram among them) serve og: tags to scrapers but block hotlinking of the
image itself. The fetch happens server-side at send time, so this works, but it also
means every `send_link` call makes two outbound HTTP requests.

### Bulk sending

If an agent is sending to many recipients, WhatsApp's spam heuristics matter more than
the API:

- **Vary the text.** Identical messages to dozens of numbers is the strongest signal
  there is. Rotate wording and personalise with the recipient's name.
- **Space the sends.** Randomised gaps of 45–90 s read as a human working through a
  list; a tight loop does not.
- **Log as you go.** Append each `chat_jid` to a file immediately after it succeeds, so
  a crash or re-run never double-sends.
- **Avoid identical URLs at scale.** The same link in 100 identical messages is a
  classic bulk-spam pattern.

None of this is enforced by the server. It is the caller's job.

## 📊 Data & Privacy

### Local Storage

All data is stored in `./data/`:
- **`db/`** - Database files
  - `messages.db` - SQLite database with messages and chats
  - `whatsapp_auth.db` - WhatsApp session credentials
- **`media/`** - Downloaded media files
- **`whatsapp.log`** - WhatsApp client logs

**⚠️ Important:** Database files contain sensitive data. Keep them secure (file permissions `600`) and backed up.

## 🛣️ Roadmap

### ✅ Implemented

- [x] WhatsApp Web integration via whatsmeow
- [x] Real-time message sync to SQLite
- [x] MCP server with Streamable HTTP transport
- [x] Pattern matching and wildcards
- [x] Sender filtering and cross-chat search
- [x] Timestamp-based pagination
- [x] Timezone support
- [x] On-demand message loading from servers
- [x] Docker deployment (with healthcheck!)
- [x] Media read: list and fetch images, video, audio, documents
- [x] Outbound media: `send_image` with caption
- [x] Server-side link previews: `send_link` (title, description, thumbnail)

### 🚧 Planned

- [ ] **Media Support**
  - Voice message transcription
  - Image OCR and analysis
  - Video metadata extraction
  - Document parsing
  - Contact card handling

- [ ] **GraphRAG Integration**
  - Entity extraction from conversations
  - Relationship mapping between contacts
  - Semantic search capabilities
  - Context-aware recommendations

- [ ] **Enhanced Tools**
  - Mark messages as read
  - React to messages (emoji reactions)
  - Send media files
  - Group management (create, members)
  - Status updates
  - Account management (profile picture, name)

- [ ] **Analytics** (maybe)
  - Message statistics
  - Conversation insights
  - Response time tracking

## 📚 Documentation

### MCP Resources (Built-In)

The server includes interactive guides accessible through MCP:
- **Workflow Guide** - Common operations and patterns
- **Cross-Chat Search** - Master advanced search techniques
- **JID Format Guide** - Understanding WhatsApp identifiers
- **Search Patterns** - Wildcards and pattern matching

AI assistants can access these guides through the MCP Resources API.

### Environment Variables

See `.env.example` and be happy!

## 🔔 Webhook Events

When `WEBHOOK_URL` is set, the server POSTs a JSON payload to that URL for every incoming and outgoing message.

### Payload Structure

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "event_type": "message.received",
  "timestamp": "2026-06-14T10:00:00Z",
  "data": {
    "message_id": "3EB0...",
    "chat_jid": "6281234567890@s.whatsapp.net",
    "sender_jid": "6281234567890@s.whatsapp.net",
    "text": "Hello!",
    "timestamp": "2026-06-14T10:00:00Z",
    "is_from_me": false,
    "message_type": "text",
    "chat_name": "John Doe",
    "sender_push_name": "John",
    "sender_contact_name": "John Doe",
    "is_group": false,
    "media_metadata": null,
    "referral": null
  }
}
```

### Fields

| Field | Type | Description |
|---|---|---|
| `id` | string (UUID) | Unique event identifier |
| `event_type` | string | `message.received` or `message.sent` |
| `timestamp` | string (RFC3339) | When the event was generated |
| `data.message_id` | string | WhatsApp message ID |
| `data.chat_jid` | string | JID of the chat (DM or group) |
| `data.sender_jid` | string | JID of the sender |
| `data.text` | string | Message text content |
| `data.timestamp` | string (RFC3339) | When the message was sent |
| `data.is_from_me` | bool | `true` if sent from your account |
| `data.message_type` | string | `text`, `image`, `video`, `audio`, `document`, `sticker`, `ptt`, `gif` |
| `data.chat_name` | string | Display name of the chat (omitted if empty) |
| `data.sender_push_name` | string | WhatsApp display name of the sender (omitted if empty) |
| `data.sender_contact_name` | string | Local contact name for the sender (omitted if empty) |
| `data.is_group` | bool | `true` if the message is in a group chat |
| `data.media_metadata` | object \| null | Present when message has a media attachment (see below) |
| `data.referral` | object \| null | Present when message originated from a Meta Click-to-WhatsApp ad (see below) |

### Media Metadata

Present when `message_type` is `image`, `video`, `audio`, `document`, `sticker`, `ptt`, or `gif`.

```json
"media_metadata": {
  "message_id": "3EB0...",
  "file_name": "photo.jpg",
  "file_size": 204800,
  "mime_type": "image/jpeg",
  "has_media": true
}
```

### Referral (Click-to-WhatsApp Ads)

When a user taps a Meta ad with a "Message on WhatsApp" button, their first message carries ad attribution metadata (`ExternalAdReply` in the WhatsApp protocol). The server extracts this and populates `referral`:

```json
"referral": {
  "ctwa_clid": "ARAkLkA8...",
  "source_id": "120208468219880053",
  "source_type": "AD",
  "source_url": "https://fb.com/ads/...",
  "headline": "Order Now"
}
```

| Field | Description |
|---|---|
| `ctwa_clid` | Meta's click ID — use this for offline conversion attribution via Meta Conversions API |
| `source_id` | The ad ID that originated the conversation |
| `source_type` | Ad placement type (e.g. `AD`) |
| `source_url` | Destination URL of the ad |
| `headline` | Ad creative headline text |

`referral` is `null` for all non-ad messages. It is supported on text, image, and video messages (the message types where WhatsApp carries `ExternalAdReply`).

### Delivery & Retries

Failed deliveries are retried up to `WEBHOOK_MAX_RETRIES` times with exponential backoff. Delivery attempts are logged in the database and visible via the webhook management API (`GET /webhooks/deliveries`).

## 🤝 Contributing

This is a personal project I maintain for daily use. Contributions are welcome!

See [CONTRIBUTING.md](CONTRIBUTING.md) for:
- Development setup and workflow
- Project structure (main server vs migration CLI)
- Database migration system
- Code style guidelines

Quick start:
1. Fork the repository
2. Create your feature branch
3. Follow the guidelines in CONTRIBUTING.md
4. Submit a pull request

## ⚠️ Disclaimer

This project is **not affiliated with WhatsApp or Meta**. It uses the unofficial WhatsApp Web API through the whatsmeow library. Use at your own risk.

**Important Notes:**
- WhatsApp may change their API at any time
- Using unofficial APIs may violate WhatsApp's Terms of Service
- This is provided as-is with no warranties
- Keep your session data secure

---

<div align="center">

**Built with ❤️ for the MCP community**

[Report Bug](https://github.com/benjaminmateev/whatsapp-mcp/issues) • [Request Feature](https://github.com/benjaminmateev/whatsapp-mcp/issues)

</div>
