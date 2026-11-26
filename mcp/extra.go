package mcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"whatsapp-mcp/whatsapp"
)

type toolFn func(ctx context.Context, r mcp.CallToolRequest) (string, error)

// wrap turns a (text, error) function into an MCP handler with a connection check.
func (m *MCPServer) wrap(fn toolFn) func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, r mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if !m.wa.IsLoggedIn() {
			return mcp.NewToolResultError("WhatsApp is not connected"), nil
		}
		out, err := fn(ctx, r)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(out), nil
	}
}

func req(r mcp.CallToolRequest, keys ...string) ([]string, error) {
	out := make([]string, len(keys))
	for i, k := range keys {
		v, err := r.RequireString(k)
		if err != nil || strings.TrimSpace(v) == "" {
			return nil, fmt.Errorf("%s is required", k)
		}
		out[i] = v
	}
	return out, nil
}

func optStr(r mcp.CallToolRequest, k string) *string {
	args := r.GetArguments()
	if v, ok := args[k].(string); ok {
		return &v
	}
	return nil
}

func optBool(r mcp.CallToolRequest, k string) *bool {
	args := r.GetArguments()
	if v, ok := args[k].(bool); ok {
		return &v
	}
	return nil
}

func str(name, desc string, required bool) mcp.ToolOption {
	if required {
		return mcp.WithString(name, mcp.Required(), mcp.Description(desc))
	}
	return mcp.WithString(name, mcp.Description(desc))
}

const chatDesc = "chat JID (DM …@s.whatsapp.net or group …@g.us) from find_chat"
const msgDesc = "message ID from get_chat_messages or search_messages"
const peopleDesc = "phone numbers (+49…) or JIDs, separated by commas or newlines"

func (m *MCPServer) registerExtraTools() {
	add := func(t mcp.Tool, fn toolFn) { m.server.AddTool(t, m.wrap(fn)) }

	// ----- messages -----
	add(mcp.NewTool("send_reply", mcp.WithDescription("Reply to a specific message (shows as a quote). Confirm text with Ben before sending."),
		str("chat_jid", chatDesc, true), str("message_id", msgDesc, true), str("text", "reply text", true)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "chat_jid", "message_id", "text")
			if err != nil {
				return "", err
			}
			id, err := m.wa.SendReply(ctx, a[0], a[1], a[2])
			return "Reply sent (" + id + ")", err
		})
	add(mcp.NewTool("react", mcp.WithDescription("React to a message with an emoji. Empty emoji removes Ben's reaction."),
		str("chat_jid", chatDesc, true), str("message_id", msgDesc, true), str("emoji", "emoji, e.g. ❤️ (empty string removes)", false)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "chat_jid", "message_id")
			if err != nil {
				return "", err
			}
			return "Reaction set", m.wa.React(ctx, a[0], a[1], r.GetString("emoji", ""))
		})
	add(mcp.NewTool("edit_message", mcp.WithDescription("Edit a text message Ben sent (WhatsApp allows this for about 15 minutes)."),
		str("chat_jid", chatDesc, true), str("message_id", msgDesc, true), str("text", "new text", true)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "chat_jid", "message_id", "text")
			if err != nil {
				return "", err
			}
			return "Message edited", m.wa.EditMessage(ctx, a[0], a[1], a[2])
		})
	add(mcp.NewTool("delete_message", mcp.WithDescription("Delete a message for everyone. Works on Ben's own messages, and on others' messages in groups where Ben is admin. Irreversible: confirm with Ben first."),
		str("chat_jid", chatDesc, true), str("message_id", msgDesc, true)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "chat_jid", "message_id")
			if err != nil {
				return "", err
			}
			return "Message deleted for everyone", m.wa.DeleteForEveryone(ctx, a[0], a[1])
		})
	add(mcp.NewTool("send_poll", mcp.WithDescription("Send a poll to a chat or group."),
		str("chat_jid", chatDesc, true), str("question", "poll question", true),
		str("options", "answer options separated by newlines or semicolons (2–12)", true),
		mcp.WithBoolean("multiple_answers", mcp.Description("allow choosing several options (default false)"))),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "chat_jid", "question", "options")
			if err != nil {
				return "", err
			}
			var opts []string
			for _, o := range strings.FieldsFunc(a[2], func(c rune) bool { return c == '\n' || c == ';' }) {
				if o = strings.TrimSpace(o); o != "" {
					opts = append(opts, o)
				}
			}
			id, err := m.wa.SendPoll(ctx, a[0], a[1], opts, r.GetBool("multiple_answers", false))
			return "Poll sent (" + id + ")", err
		})
	add(mcp.NewTool("send_file", mcp.WithDescription("Send a file from the server's disk: video, audio (optionally as voice note), image or any document (PDF etc.)."),
		str("chat_jid", chatDesc, true), str("file_path", "absolute path on the server", true), str("caption", "optional caption", false),
		mcp.WithBoolean("voice_note", mcp.Description("send audio as a voice note (best with .ogg/opus)"))),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "chat_jid", "file_path")
			if err != nil {
				return "", err
			}
			id, err := m.wa.SendFile(ctx, a[0], a[1], r.GetString("caption", ""), r.GetBool("voice_note", false))
			return "File sent " + id, err
		})
	add(mcp.NewTool("send_location", mcp.WithDescription("Send a location pin."),
		str("chat_jid", chatDesc, true), mcp.WithNumber("latitude", mcp.Required()), mcp.WithNumber("longitude", mcp.Required()),
		str("name", "place name", false), str("address", "address line", false)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "chat_jid")
			if err != nil {
				return "", err
			}
			id, err := m.wa.SendLocation(ctx, a[0], r.GetFloat("latitude", 0), r.GetFloat("longitude", 0), r.GetString("name", ""), r.GetString("address", ""))
			return "Location sent (" + id + ")", err
		})
	add(mcp.NewTool("send_contact", mcp.WithDescription("Share a contact card."),
		str("chat_jid", chatDesc, true), str("name", "contact name", true), str("phone", "phone number (+49…)", true)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "chat_jid", "name", "phone")
			if err != nil {
				return "", err
			}
			id, err := m.wa.SendContact(ctx, a[0], a[1], a[2])
			return "Contact sent (" + id + ")", err
		})
	add(mcp.NewTool("mark_read", mcp.WithDescription("Mark the latest received messages in a chat as read (sends blue ticks)."),
		str("chat_jid", chatDesc, true)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "chat_jid")
			if err != nil {
				return "", err
			}
			n, err := m.wa.MarkChatRead(ctx, a[0])
			return fmt.Sprintf("Marked %d messages read", n), err
		})
	add(mcp.NewTool("set_disappearing_messages", mcp.WithDescription("Turn disappearing messages on or off for a chat."),
		str("chat_jid", chatDesc, true), str("setting", "off, 24h, 7d or 90d", true)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "chat_jid", "setting")
			if err != nil {
				return "", err
			}
			return "Disappearing messages: " + a[1], m.wa.SetDisappearing(ctx, a[0], a[1])
		})

	// ----- groups -----
	add(mcp.NewTool("update_group_participants", mcp.WithDescription("Remove members, or make them admin / remove admin, in a group Ben administers."),
		str("group_jid", "group JID (…@g.us)", true), str("participants", peopleDesc, true), str("action", "remove, promote or demote", true)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "group_jid", "participants", "action")
			if err != nil {
				return "", err
			}
			rs, err := m.wa.UpdateGroupMembers(ctx, a[0], splitList(a[1]), a[2])
			if err != nil {
				return "", err
			}
			return formatMembers(rs, ""), nil
		})
	add(mcp.NewTool("update_group_settings", mcp.WithDescription("Change a group's name, description, photo, who can send messages, or who can edit group info. Only the fields given are changed."),
		str("group_jid", "group JID (…@g.us)", true), str("name", "new name (max 25 characters)", false),
		str("description", "new description", false), str("photo_path", "JPEG on the server for the group photo", false),
		mcp.WithBoolean("admins_only", mcp.Description("only admins can send messages")),
		mcp.WithBoolean("locked", mcp.Description("only admins can edit group info"))),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "group_jid")
			if err != nil {
				return "", err
			}
			done, err := m.wa.UpdateGroupSettings(ctx, a[0], whatsapp.GroupSettings{Name: optStr(r, "name"),
				Description: optStr(r, "description"), PhotoPath: optStr(r, "photo_path"),
				AdminsOnly: optBool(r, "admins_only"), Locked: optBool(r, "locked")})
			return "Updated: " + strings.Join(done, ", "), err
		})
	add(mcp.NewTool("leave_group", mcp.WithDescription("Leave a group. Confirm with Ben first."), str("group_jid", "group JID (…@g.us)", true)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "group_jid")
			if err != nil {
				return "", err
			}
			return "Left group", m.wa.LeaveGroup(ctx, a[0])
		})
	add(mcp.NewTool("join_group", mcp.WithDescription("Preview a group invite link (name, member count) and join it when join=true."),
		str("invite_link", "https://chat.whatsapp.com/… link or code", true), mcp.WithBoolean("join", mcp.Description("actually join (default false = preview only)"))),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "invite_link")
			if err != nil {
				return "", err
			}
			return m.wa.PreviewOrJoinGroup(ctx, a[0], r.GetBool("join", false))
		})
	add(mcp.NewTool("list_groups", mcp.WithDescription("List all groups Ben is in, with member count and whether Ben is admin.")),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			gs, err := m.wa.ListGroups(ctx)
			if err != nil {
				return "", err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "%d groups\n", len(gs))
			for _, g := range gs {
				flags := ""
				if g.IAmAdmin {
					flags += " [admin]"
				}
				if g.AdminsOnly {
					flags += " [admins only]"
				}
				fmt.Fprintf(&b, "%s · %d members%s · %s\n", g.Name, g.Members, flags, g.JID)
			}
			return b.String(), nil
		})
	add(mcp.NewTool("get_invite_link", mcp.WithDescription("Get a group's invite link; reset=true revokes the old one."),
		str("group_jid", "group JID (…@g.us)", true), mcp.WithBoolean("reset", mcp.Description("revoke and create a new link"))),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "group_jid")
			if err != nil {
				return "", err
			}
			return m.wa.InviteLink(ctx, a[0], r.GetBool("reset", false))
		})

	// ----- contacts -----
	add(mcp.NewTool("search_contacts", mcp.WithDescription("Search WhatsApp's synced contact list by name or number, including people Ben has never chatted with (find_chat only finds existing chats). Accent-insensitive."),
		str("query", "name or part of a number", true), mcp.WithNumber("limit", mcp.Description("max results (default 30)"))),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "query")
			if err != nil {
				return "", err
			}
			hits, err := m.wa.SearchContacts(ctx, a[0], int(r.GetFloat("limit", 30)))
			if err != nil {
				return "", err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "%d contacts\n", len(hits))
			for _, h := range hits {
				push := ""
				if h.PushName != "" && h.PushName != h.Name {
					push = " (WhatsApp name: " + h.PushName + ")"
				}
				fmt.Fprintf(&b, "%s · +%s%s\n", h.Name, strings.TrimPrefix(h.Phone, "+"), push)
			}
			return b.String(), nil
		})
	add(mcp.NewTool("check_on_whatsapp", mcp.WithDescription("Check which phone numbers have WhatsApp (before adding them to a group)."),
		str("phones", peopleDesc, true)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "phones")
			if err != nil {
				return "", err
			}
			res, err := m.wa.CheckOnWhatsApp(ctx, splitList(a[0]))
			if err != nil {
				return "", err
			}
			var b strings.Builder
			for _, o := range res {
				s := "no WhatsApp"
				if o.IsIn {
					s = "on WhatsApp"
				}
				if o.BusinessName != "" {
					s += " (business: " + o.BusinessName + ")"
				}
				fmt.Fprintf(&b, "%s: %s\n", o.Input, s)
			}
			return b.String(), nil
		})
	add(mcp.NewTool("get_contact_info", mcp.WithDescription("Get a contact's saved name, About text, profile picture URL and number of linked devices."),
		str("contact", "phone number (+49…) or JID", true)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "contact")
			if err != nil {
				return "", err
			}
			p, err := m.wa.GetContactProfile(ctx, a[0])
			if err != nil {
				return "", err
			}
			return fmt.Sprintf("JID: %s\nName: %s\nAbout: %s\nProfile picture: %s\nDevices: %d", p.JID, p.Name, p.About, p.PictureURL, p.Devices), nil
		})
	add(mcp.NewTool("block_contact", mcp.WithDescription("Block or unblock a contact, or list blocked contacts. Confirm with Ben before blocking."),
		str("action", "block, unblock or list", true), str("contact", "phone number or JID (not needed for list)", false)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "action")
			if err != nil {
				return "", err
			}
			if a[0] == "list" {
				l, err := m.wa.Blocklist(ctx)
				return fmt.Sprintf("%d blocked\n%s", len(l), strings.Join(l, "\n")), err
			}
			who := r.GetString("contact", "")
			if who == "" {
				return "", fmt.Errorf("contact is required")
			}
			return a[0] + "ed " + who, m.wa.SetBlocked(ctx, who, a[0] == "block")
		})
	add(mcp.NewTool("set_about", mcp.WithDescription("Change Ben's WhatsApp About text. Confirm with Ben first."), str("text", "new About text", true)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "text")
			if err != nil {
				return "", err
			}
			return "About updated", m.wa.SetAbout(ctx, a[0])
		})

	// ----- presence -----
	add(mcp.NewTool("get_presence", mcp.WithDescription("Check whether contacts are online right now or when they were last seen. Ben shows as online on WhatsApp while this runs (a few seconds). Contacts who hide last seen/online show nothing. Also lists who was typing or recording recently."),
		str("contacts", peopleDesc, true), mcp.WithNumber("wait_seconds", mcp.Description("how long to listen for updates (default 5, max 20)"))),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "contacts")
			if err != nil {
				return "", err
			}
			wait := r.GetFloat("wait_seconds", 5)
			if wait > 20 {
				wait = 20
			}
			people := splitList(a[0])
			res, err := m.wa.GetPresence(ctx, people, time.Duration(wait*float64(time.Second)))
			if err != nil {
				return "", err
			}
			var b strings.Builder
			for _, p := range people {
				p = strings.TrimSpace(p)
				info, ok := res[p]
				switch {
				case !ok:
					fmt.Fprintf(&b, "%s: no presence shared (hidden or no update)\n", p)
				case info.Online:
					fmt.Fprintf(&b, "%s: online now\n", p)
				case !info.LastSeen.IsZero():
					fmt.Fprintf(&b, "%s: offline, last seen %s\n", p, m.formatDateTime(info.LastSeen))
				default:
					fmt.Fprintf(&b, "%s: offline (last seen hidden)\n", p)
				}
			}
			if t := whatsapp.RecentTyping(2 * time.Minute); len(t) > 0 {
				b.WriteString("\nTyping/recording in the last 2 min:\n")
				for _, x := range t {
					fmt.Fprintf(&b, "%s in %s: %s\n", x.Sender, x.Chat, x.State)
				}
			}
			return b.String(), nil
		})
	add(mcp.NewTool("set_chat_state", mcp.WithDescription("Show 'typing…' or 'recording…' to a chat, or clear it (paused)."),
		str("chat_jid", chatDesc, true), str("state", "typing, recording or paused", true)),
		func(ctx context.Context, r mcp.CallToolRequest) (string, error) {
			a, err := req(r, "chat_jid", "state")
			if err != nil {
				return "", err
			}
			return "Chat state: " + a[1], m.wa.SetChatState(ctx, a[0], a[1])
		})
}
