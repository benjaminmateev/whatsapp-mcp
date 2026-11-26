package mcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"whatsapp-mcp/whatsapp"
)

func (m *MCPServer) registerGroupTools() {
	m.server.AddTool(
		mcp.NewTool("create_group",
			mcp.WithDescription("Create a WhatsApp group with Ben as admin. Participants are phone numbers in international format (+49…) or JIDs, comma or newline separated. Returns the group JID, an invite link, and who could not be added (e.g. privacy settings) so they can be sent the link."),
			mcp.WithString("name", mcp.Required(), mcp.Description("group name, max 25 characters")),
			mcp.WithString("participants", mcp.Required(), mcp.Description("phone numbers or JIDs, separated by commas or newlines")),
			mcp.WithBoolean("admins_only", mcp.Description("only admins can send messages (default false)")),
		),
		m.handleCreateGroup,
	)
	m.server.AddTool(
		mcp.NewTool("add_group_participants",
			mcp.WithDescription("Add people to an existing WhatsApp group Ben administers. Participants as phone numbers (+49…) or JIDs, comma or newline separated. Returns per-person results and the invite link for anyone who could not be added."),
			mcp.WithString("group_jid", mcp.Required(), mcp.Description("group JID (…@g.us) from create_group or find_chat")),
			mcp.WithString("participants", mcp.Required(), mcp.Description("phone numbers or JIDs, separated by commas or newlines")),
		),
		m.handleAddGroupParticipants,
	)
}

func splitList(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == '\n' || r == ';' })
}

func formatMembers(rs []whatsapp.GroupMemberResult, link string) string {
	var ok, failed []string
	for _, r := range rs {
		switch r.Error {
		case 0:
			ok = append(ok, r.Input)
		case 403:
			failed = append(failed, r.Input+" (privacy settings: send them the invite link)")
		case 408:
			failed = append(failed, r.Input+" (not on WhatsApp or left recently)")
		case 409:
			ok = append(ok, r.Input+" (already in group)")
		default:
			failed = append(failed, fmt.Sprintf("%s (error %d)", r.Input, r.Error))
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Added: %d\n", len(ok))
	if len(failed) > 0 {
		fmt.Fprintf(&b, "Not added: %d\n- %s\n", len(failed), strings.Join(failed, "\n- "))
	}
	if link != "" {
		fmt.Fprintf(&b, "Invite link: %s\n", link)
	}
	return b.String()
}

func (m *MCPServer) handleCreateGroup(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	name, err := request.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError("name parameter is required"), nil
	}
	list, err := request.RequireString("participants")
	if err != nil {
		return mcp.NewToolResultError("participants parameter is required"), nil
	}
	adminsOnly := request.GetBool("admins_only", false)
	if !m.wa.IsLoggedIn() {
		return mcp.NewToolResultError("WhatsApp is not connected"), nil
	}
	jid, link, rs, err := m.wa.CreateGroup(ctx, name, splitList(list), adminsOnly)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to create group: %v", err)), nil
	}
	return mcp.NewToolResultText(fmt.Sprintf("Group %q created\nJID: %s\nAdmins only: %v\n%s", name, jid, adminsOnly, formatMembers(rs, link))), nil
}

func (m *MCPServer) handleAddGroupParticipants(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	g, err := request.RequireString("group_jid")
	if err != nil {
		return mcp.NewToolResultError("group_jid parameter is required"), nil
	}
	list, err := request.RequireString("participants")
	if err != nil {
		return mcp.NewToolResultError("participants parameter is required"), nil
	}
	if !m.wa.IsLoggedIn() {
		return mcp.NewToolResultError("WhatsApp is not connected"), nil
	}
	link, rs, err := m.wa.AddGroupParticipants(ctx, g, splitList(list))
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to add participants: %v", err)), nil
	}
	return mcp.NewToolResultText(formatMembers(rs, link)), nil
}

func (m *MCPServer) registerGroupInfoTool() {
	m.server.AddTool(
		mcp.NewTool("get_group_info",
			mcp.WithDescription("List the current members of a WhatsApp group (phone numbers, admin flag) with their saved names when known."),
			mcp.WithString("group_jid", mcp.Required(), mcp.Description("group JID (…@g.us)")),
		),
		m.handleGetGroupInfo,
	)
}

func (m *MCPServer) handleGetGroupInfo(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	g, err := request.RequireString("group_jid")
	if err != nil {
		return mcp.NewToolResultError("group_jid parameter is required"), nil
	}
	if !m.wa.IsLoggedIn() {
		return mcp.NewToolResultError("WhatsApp is not connected"), nil
	}
	name, members, err := m.wa.GetGroupInfo(ctx, g)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to get group info: %v", err)), nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %d members\n", name, len(members))
	for _, mb := range members {
		admin := ""
		if mb.IsAdmin {
			admin = " (admin)"
		}
		fmt.Fprintf(&b, "+%s%s\n", strings.TrimPrefix(mb.Phone, "+"), admin)
	}
	return mcp.NewToolResultText(b.String()), nil
}
