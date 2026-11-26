package whatsapp

import (
	"context"
	"fmt"
	"strings"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

// GroupMemberResult is the outcome for one requested participant.
type GroupMemberResult struct {
	Input string
	JID   string
	Error int // 0 = added; 403 = privacy settings, needs invite; 408 = not on WhatsApp / left recently; 409 = already in group
}

// ParsePhoneOrJID turns "+49 151 123", "0049151123" or a full JID into a JID.
// ponytail: numbers must be international; a leading single 0 is rejected, not guessed.
func ParsePhoneOrJID(s string) (types.JID, error) {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "@") {
		return types.ParseJID(s)
	}
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
	digits = strings.TrimPrefix(digits, "00")
	if strings.HasPrefix(strings.TrimSpace(s), "0") && !strings.HasPrefix(strings.TrimSpace(s), "00") {
		return types.JID{}, fmt.Errorf("%q: use international format (+49…)", s)
	}
	if len(digits) < 8 {
		return types.JID{}, fmt.Errorf("%q: not a phone number", s)
	}
	return types.NewJID(digits, types.DefaultUserServer), nil
}

func parseAll(inputs []string) ([]types.JID, []string, error) {
	var jids []types.JID
	var kept []string
	for _, in := range inputs {
		if strings.TrimSpace(in) == "" {
			continue
		}
		j, err := ParsePhoneOrJID(in)
		if err != nil {
			return nil, nil, err
		}
		jids = append(jids, j)
		kept = append(kept, in)
	}
	return jids, kept, nil
}

func mapResults(kept []string, jids []types.JID, parts []types.GroupParticipant) []GroupMemberResult {
	byUser := map[string]types.GroupParticipant{}
	for _, p := range parts {
		byUser[p.JID.User] = p
		if !p.PhoneNumber.IsEmpty() {
			byUser[p.PhoneNumber.User] = p
		}
	}
	out := make([]GroupMemberResult, len(jids))
	for i, j := range jids {
		r := GroupMemberResult{Input: kept[i], JID: j.String()}
		if p, ok := byUser[j.User]; ok {
			r.Error = p.Error
		}
		out[i] = r
	}
	return out
}

// CreateGroup creates a group, optionally admin-only, and returns its JID, invite link and per-member results.
func (c *Client) CreateGroup(ctx context.Context, name string, participants []string, adminsOnly bool) (string, string, []GroupMemberResult, error) {
	if len([]rune(name)) > 25 {
		return "", "", nil, fmt.Errorf("group name is %d characters; WhatsApp allows 25", len([]rune(name)))
	}
	jids, kept, err := parseAll(participants)
	if err != nil {
		return "", "", nil, err
	}
	if len(jids) == 0 {
		return "", "", nil, fmt.Errorf("no participants given")
	}
	req := whatsmeow.ReqCreateGroup{Name: name, Participants: jids}
	req.GroupAnnounce.IsAnnounce = adminsOnly
	info, err := c.wa.CreateGroup(ctx, req)
	if err != nil {
		return "", "", nil, err
	}
	link, _ := c.wa.GetGroupInviteLink(ctx, info.JID, false)
	return info.JID.String(), link, mapResults(kept, jids, info.Participants), nil
}

// AddGroupParticipants adds members to an existing group and returns the invite link for anyone who could not be added.
func (c *Client) AddGroupParticipants(ctx context.Context, groupJID string, participants []string) (string, []GroupMemberResult, error) {
	g, err := types.ParseJID(groupJID)
	if err != nil {
		return "", nil, err
	}
	jids, kept, err := parseAll(participants)
	if err != nil {
		return "", nil, err
	}
	parts, err := c.wa.UpdateGroupParticipants(ctx, g, jids, whatsmeow.ParticipantChangeAdd)
	if err != nil {
		return "", nil, err
	}
	link, _ := c.wa.GetGroupInviteLink(ctx, g, false)
	return link, mapResults(kept, jids, parts), nil
}

// GroupMember is one current member of a group.
type GroupMember struct {
	Phone   string // phone number digits when known, else the LID user
	IsAdmin bool
}

// GetGroupInfo returns the group's name and current members.
func (c *Client) GetGroupInfo(ctx context.Context, groupJID string) (string, []GroupMember, error) {
	g, err := types.ParseJID(groupJID)
	if err != nil {
		return "", nil, err
	}
	info, err := c.wa.GetGroupInfo(ctx, g)
	if err != nil {
		return "", nil, err
	}
	out := make([]GroupMember, 0, len(info.Participants))
	for _, p := range info.Participants {
		ph := p.PhoneNumber.User
		if ph == "" {
			if pn, err := c.wa.Store.LIDs.GetPNForLID(ctx, p.JID); err == nil && !pn.IsEmpty() {
				ph = pn.User
			} else {
				ph = p.JID.String()
			}
		}
		out = append(out, GroupMember{Phone: ph, IsAdmin: p.IsAdmin || p.IsSuperAdmin})
	}
	return info.Name, out, nil
}
