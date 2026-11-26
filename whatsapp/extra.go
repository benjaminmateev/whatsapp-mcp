package whatsapp

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"

	"whatsapp-mcp/storage"
)

// ---------- helpers ----------

func (c *Client) ownJID() types.JID {
	if c.wa.Store.ID == nil {
		return types.EmptyJID
	}
	return c.wa.Store.ID.ToNonAD()
}

// senderOf returns the original sender of a stored message (own JID for messages Ben sent).
func (c *Client) senderOf(messageID string) (types.JID, *storage.Message, error) {
	msg, err := c.store.GetMessageByID(messageID)
	if err != nil || msg == nil {
		return types.EmptyJID, nil, fmt.Errorf("message %s not found in local store", messageID)
	}
	if msg.IsFromMe {
		return c.ownJID(), msg, nil
	}
	j, err := types.ParseJID(msg.SenderJID)
	return j, msg, err
}

func (c *Client) send(ctx context.Context, chatJID string, m *waE2E.Message, text, msgType string) (string, error) {
	chat, err := types.ParseJID(chatJID)
	if err != nil {
		return "", err
	}
	resp, err := c.wa.SendMessage(ctx, chat, m)
	if err != nil {
		return "", err
	}
	if msgType != "" {
		c.store.SaveMessage(storage.Message{ID: resp.ID, ChatJID: chatJID, SenderJID: resp.Sender.String(),
			Text: text, Timestamp: resp.Timestamp, IsFromMe: true, MessageType: msgType})
	}
	return resp.ID, nil
}

// ---------- messages ----------

func (c *Client) SendReply(ctx context.Context, chatJID, replyToID, text string) (string, error) {
	sender, orig, err := c.senderOf(replyToID)
	if err != nil {
		return "", err
	}
	m := &waE2E.Message{ExtendedTextMessage: &waE2E.ExtendedTextMessage{
		Text: proto.String(text),
		ContextInfo: &waE2E.ContextInfo{
			StanzaID:      proto.String(replyToID),
			Participant:   proto.String(sender.String()),
			QuotedMessage: &waE2E.Message{Conversation: proto.String(orig.Text)},
		},
	}}
	return c.send(ctx, chatJID, m, text, "text")
}

func (c *Client) React(ctx context.Context, chatJID, messageID, emoji string) error {
	chat, err := types.ParseJID(chatJID)
	if err != nil {
		return err
	}
	sender, _, err := c.senderOf(messageID)
	if err != nil {
		return err
	}
	_, err = c.wa.SendMessage(ctx, chat, c.wa.BuildReaction(chat, sender, messageID, emoji))
	return err
}

func (c *Client) EditMessage(ctx context.Context, chatJID, messageID, text string) error {
	chat, err := types.ParseJID(chatJID)
	if err != nil {
		return err
	}
	_, err = c.wa.SendMessage(ctx, chat, c.wa.BuildEdit(chat, messageID, &waE2E.Message{Conversation: proto.String(text)}))
	return err
}

func (c *Client) DeleteForEveryone(ctx context.Context, chatJID, messageID string) error {
	chat, err := types.ParseJID(chatJID)
	if err != nil {
		return err
	}
	sender, _, err := c.senderOf(messageID)
	if err != nil {
		return err
	}
	_, err = c.wa.SendMessage(ctx, chat, c.wa.BuildRevoke(chat, sender, messageID))
	return err
}

func (c *Client) SendPoll(ctx context.Context, chatJID, question string, options []string, multiple bool) (string, error) {
	if len(options) < 2 {
		return "", fmt.Errorf("a poll needs at least 2 options")
	}
	selectable := 1
	if multiple {
		selectable = 0 // 0 = any number
	}
	return c.send(ctx, chatJID, c.wa.BuildPollCreation(question, options, selectable), question, "poll")
}

// SendFile sends a file from the server's disk as video, audio/voice note, image or document, by MIME type.
func (c *Client) SendFile(ctx context.Context, chatJID, path, caption string, voiceNote bool) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}
	mime := http.DetectContentType(data)
	ext := strings.ToLower(filepath.Ext(path))
	switch ext { // DetectContentType misses these
	case ".ogg", ".opus":
		mime = "audio/ogg; codecs=opus"
	case ".mp3":
		mime = "audio/mpeg"
	case ".m4a":
		mime = "audio/mp4"
	case ".mp4":
		mime = "video/mp4"
	case ".mov":
		mime = "video/quicktime"
	case ".pdf":
		mime = "application/pdf"
	}
	if strings.HasPrefix(mime, "image/") {
		return "", c.SendImageMessage(ctx, chatJID, path, caption)
	}
	kind := whatsmeow.MediaDocument
	if strings.HasPrefix(mime, "video/") {
		kind = whatsmeow.MediaVideo
	} else if strings.HasPrefix(mime, "audio/") {
		kind = whatsmeow.MediaAudio
	}
	up, err := c.wa.Upload(ctx, data, kind)
	if err != nil {
		return "", fmt.Errorf("upload failed: %w", err)
	}
	m := &waE2E.Message{}
	switch kind {
	case whatsmeow.MediaVideo:
		m.VideoMessage = &waE2E.VideoMessage{Mimetype: proto.String(mime), Caption: proto.String(caption),
			URL: proto.String(up.URL), DirectPath: proto.String(up.DirectPath), MediaKey: up.MediaKey,
			FileEncSHA256: up.FileEncSHA256, FileSHA256: up.FileSHA256, FileLength: proto.Uint64(up.FileLength)}
	case whatsmeow.MediaAudio:
		m.AudioMessage = &waE2E.AudioMessage{Mimetype: proto.String(mime), PTT: proto.Bool(voiceNote),
			URL: proto.String(up.URL), DirectPath: proto.String(up.DirectPath), MediaKey: up.MediaKey,
			FileEncSHA256: up.FileEncSHA256, FileSHA256: up.FileSHA256, FileLength: proto.Uint64(up.FileLength)}
	default:
		name := filepath.Base(path)
		m.DocumentMessage = &waE2E.DocumentMessage{Mimetype: proto.String(mime), FileName: proto.String(name),
			Title: proto.String(name), Caption: proto.String(caption),
			URL: proto.String(up.URL), DirectPath: proto.String(up.DirectPath), MediaKey: up.MediaKey,
			FileEncSHA256: up.FileEncSHA256, FileSHA256: up.FileSHA256, FileLength: proto.Uint64(up.FileLength)}
	}
	return c.send(ctx, chatJID, m, caption, string(kind))
}

func (c *Client) SendLocation(ctx context.Context, chatJID string, lat, lng float64, name, address string) (string, error) {
	m := &waE2E.Message{LocationMessage: &waE2E.LocationMessage{DegreesLatitude: proto.Float64(lat),
		DegreesLongitude: proto.Float64(lng), Name: proto.String(name), Address: proto.String(address)}}
	return c.send(ctx, chatJID, m, name, "location")
}

// VCard builds a minimal vCard for a contact card message.
func VCard(name, phone string) string {
	digits := strings.TrimPrefix(phone, "+")
	return fmt.Sprintf("BEGIN:VCARD\nVERSION:3.0\nFN:%s\nTEL;type=CELL;waid=%s:+%s\nEND:VCARD", name, digits, digits)
}

func (c *Client) SendContact(ctx context.Context, chatJID, name, phone string) (string, error) {
	j, err := ParsePhoneOrJID(phone)
	if err != nil {
		return "", err
	}
	m := &waE2E.Message{ContactMessage: &waE2E.ContactMessage{DisplayName: proto.String(name), Vcard: proto.String(VCard(name, j.User))}}
	return c.send(ctx, chatJID, m, name, "contact")
}

// MarkChatRead marks the latest received messages in a chat as read (blue ticks).
func (c *Client) MarkChatRead(ctx context.Context, chatJID string) (int, error) {
	chat, err := types.ParseJID(chatJID)
	if err != nil {
		return 0, err
	}
	msgs, err := c.store.GetChatMessages(chatJID, 30, 0)
	if err != nil {
		return 0, err
	}
	bySender := map[string][]types.MessageID{}
	for _, m := range msgs {
		if !m.IsFromMe {
			bySender[m.SenderJID] = append(bySender[m.SenderJID], m.ID)
		}
	}
	n := 0
	for s, ids := range bySender {
		sj, _ := types.ParseJID(s)
		if err := c.wa.MarkRead(ctx, ids, time.Now(), chat, sj); err != nil {
			return n, err
		}
		n += len(ids)
	}
	return n, nil
}

// ParseDisappearing maps off/24h/7d/90d to a duration.
func ParseDisappearing(s string) (time.Duration, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "off", "0", "":
		return 0, nil
	case "24h", "1d":
		return whatsmeow.DisappearingTimer24Hours, nil
	case "7d":
		return whatsmeow.DisappearingTimer7Days, nil
	case "90d":
		return whatsmeow.DisappearingTimer90Days, nil
	}
	return 0, fmt.Errorf("use off, 24h, 7d or 90d")
}

func (c *Client) SetDisappearing(ctx context.Context, chatJID, setting string) error {
	chat, err := types.ParseJID(chatJID)
	if err != nil {
		return err
	}
	d, err := ParseDisappearing(setting)
	if err != nil {
		return err
	}
	return c.wa.SetDisappearingTimer(ctx, chat, d, time.Now())
}

// ---------- groups ----------

func (c *Client) UpdateGroupMembers(ctx context.Context, groupJID string, participants []string, action string) ([]GroupMemberResult, error) {
	g, err := types.ParseJID(groupJID)
	if err != nil {
		return nil, err
	}
	acts := map[string]whatsmeow.ParticipantChange{"remove": whatsmeow.ParticipantChangeRemove,
		"promote": whatsmeow.ParticipantChangePromote, "demote": whatsmeow.ParticipantChangeDemote}
	a, ok := acts[action]
	if !ok {
		return nil, fmt.Errorf("action must be remove, promote or demote")
	}
	jids, kept, err := parseAll(participants)
	if err != nil {
		return nil, err
	}
	parts, err := c.wa.UpdateGroupParticipants(ctx, g, jids, a)
	if err != nil {
		return nil, err
	}
	return mapResults(kept, jids, parts), nil
}

type GroupSettings struct {
	Name, Description, PhotoPath *string
	AdminsOnly, Locked           *bool
}

func (c *Client) UpdateGroupSettings(ctx context.Context, groupJID string, s GroupSettings) ([]string, error) {
	g, err := types.ParseJID(groupJID)
	if err != nil {
		return nil, err
	}
	var done []string
	if s.Name != nil {
		if err := c.wa.SetGroupName(ctx, g, *s.Name); err != nil {
			return done, fmt.Errorf("name: %w", err)
		}
		done = append(done, "name")
	}
	if s.Description != nil {
		if err := c.wa.SetGroupTopic(ctx, g, "", "", *s.Description); err != nil {
			return done, fmt.Errorf("description: %w", err)
		}
		done = append(done, "description")
	}
	if s.AdminsOnly != nil {
		if err := c.wa.SetGroupAnnounce(ctx, g, *s.AdminsOnly); err != nil {
			return done, fmt.Errorf("admins_only: %w", err)
		}
		done = append(done, "admins_only")
	}
	if s.Locked != nil {
		if err := c.wa.SetGroupLocked(ctx, g, *s.Locked); err != nil {
			return done, fmt.Errorf("locked: %w", err)
		}
		done = append(done, "locked")
	}
	if s.PhotoPath != nil {
		img, err := os.ReadFile(*s.PhotoPath)
		if err != nil {
			return done, fmt.Errorf("photo: %w", err)
		}
		if _, err := c.wa.SetGroupPhoto(ctx, g, img); err != nil {
			return done, fmt.Errorf("photo (must be a JPEG, ideally 640x640): %w", err)
		}
		done = append(done, "photo")
	}
	return done, nil
}

func (c *Client) LeaveGroup(ctx context.Context, groupJID string) error {
	g, err := types.ParseJID(groupJID)
	if err != nil {
		return err
	}
	return c.wa.LeaveGroup(ctx, g)
}

func inviteCode(link string) string {
	link = strings.TrimSpace(link)
	if i := strings.LastIndex(link, "/"); i >= 0 {
		link = link[i+1:]
	}
	return link
}

// PreviewOrJoinGroup shows what group a link points to, and joins it when join is true.
func (c *Client) PreviewOrJoinGroup(ctx context.Context, link string, join bool) (string, error) {
	code := inviteCode(link)
	info, err := c.wa.GetGroupInfoFromLink(ctx, code)
	if err != nil {
		return "", err
	}
	out := fmt.Sprintf("%s (%d members)", info.Name, len(info.Participants))
	if !join {
		return out, nil
	}
	jid, err := c.wa.JoinGroupWithLink(ctx, code)
	if err != nil {
		return out, err
	}
	return out + "\nJoined: " + jid.String(), nil
}

type GroupSummary struct {
	JID, Name    string
	Members      int
	AdminsOnly   bool
	IAmAdmin     bool
}

func (c *Client) ListGroups(ctx context.Context) ([]GroupSummary, error) {
	groups, err := c.wa.GetJoinedGroups(ctx)
	if err != nil {
		return nil, err
	}
	me := c.ownJID().User
	var lid string
	if !c.wa.Store.LID.IsEmpty() {
		lid = c.wa.Store.LID.User
	}
	out := make([]GroupSummary, 0, len(groups))
	for _, g := range groups {
		s := GroupSummary{JID: g.JID.String(), Name: g.Name, Members: len(g.Participants), AdminsOnly: g.IsAnnounce}
		for _, p := range g.Participants {
			if (p.JID.User == me || p.JID.User == lid || p.PhoneNumber.User == me) && (p.IsAdmin || p.IsSuperAdmin) {
				s.IAmAdmin = true
			}
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out, nil
}

func (c *Client) InviteLink(ctx context.Context, groupJID string, reset bool) (string, error) {
	g, err := types.ParseJID(groupJID)
	if err != nil {
		return "", err
	}
	return c.wa.GetGroupInviteLink(ctx, g, reset)
}

// ---------- contacts & users ----------

type OnWhatsApp struct {
	Input, JID   string
	IsIn         bool
	BusinessName string
}

func (c *Client) CheckOnWhatsApp(ctx context.Context, phones []string) ([]OnWhatsApp, error) {
	var q []string
	for _, p := range phones {
		j, err := ParsePhoneOrJID(p)
		if err != nil {
			return nil, err
		}
		q = append(q, "+"+j.User)
	}
	res, err := c.wa.IsOnWhatsApp(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]OnWhatsApp, 0, len(res))
	for _, r := range res {
		o := OnWhatsApp{Input: r.Query, JID: r.JID.String(), IsIn: r.IsIn}
		if r.VerifiedName != nil && r.VerifiedName.Details != nil {
			o.BusinessName = r.VerifiedName.Details.GetVerifiedName()
		}
		out = append(out, o)
	}
	return out, nil
}

type ContactProfile struct {
	JID, Name, About, PictureURL string
	Devices                      int
}

func (c *Client) GetContactProfile(ctx context.Context, who string) (*ContactProfile, error) {
	j, err := ParsePhoneOrJID(who)
	if err != nil {
		return nil, err
	}
	p := &ContactProfile{JID: j.String()}
	if ci, err := c.wa.Store.Contacts.GetContact(ctx, j); err == nil && ci.Found {
		p.Name = firstNonEmpty(ci.FullName, ci.FirstName, ci.PushName, ci.BusinessName)
	}
	if info, err := c.wa.GetUserInfo(ctx, []types.JID{j}); err == nil {
		for _, u := range info {
			p.About = u.Status
			p.Devices = len(u.Devices)
		}
	}
	if pic, err := c.wa.GetProfilePictureInfo(ctx, j, &whatsmeow.GetProfilePictureParams{}); err == nil && pic != nil {
		p.PictureURL = pic.URL
	}
	return p, nil
}

func firstNonEmpty(s ...string) string {
	for _, x := range s {
		if strings.TrimSpace(x) != "" {
			return x
		}
	}
	return ""
}

type ContactHit struct{ Name, Phone, PushName string }

// SearchContacts searches WhatsApp's synced contact list (names from Ben's phone address book and push names),
// including people Ben has never chatted with.
func (c *Client) SearchContacts(ctx context.Context, query string, limit int) ([]ContactHit, error) {
	all, err := c.wa.Store.Contacts.GetAllContacts(ctx)
	if err != nil {
		return nil, err
	}
	q := Fold(query)
	var out []ContactHit
	for j, ci := range all {
		hay := Fold(strings.Join([]string{ci.FullName, ci.FirstName, ci.PushName, ci.BusinessName, j.User}, " "))
		if !strings.Contains(hay, q) {
			continue
		}
		phone := j.User
		if j.Server == types.HiddenUserServer {
			if pn, err := c.wa.Store.LIDs.GetPNForLID(ctx, j); err == nil && !pn.IsEmpty() {
				phone = pn.User
			} else {
				phone = j.String()
			}
		}
		out = append(out, ContactHit{Name: firstNonEmpty(ci.FullName, ci.FirstName, ci.BusinessName), Phone: phone, PushName: ci.PushName})
	}
	sort.Slice(out, func(i, k int) bool { return out[i].Name < out[k].Name })
	// dedupe same phone (PN + LID entries)
	seen := map[string]bool{}
	dedup := out[:0]
	for _, h := range out {
		if !seen[h.Phone] {
			seen[h.Phone] = true
			dedup = append(dedup, h)
		}
	}
	if limit > 0 && len(dedup) > limit {
		dedup = dedup[:limit]
	}
	return dedup, nil
}

// Fold lowercases and strips common accents so "nilgun" finds "Nilgün".
func Fold(s string) string {
	r := strings.NewReplacer("ä", "a", "ö", "o", "ü", "u", "ß", "ss", "é", "e", "è", "e", "á", "a", "à", "a", "ç", "c", "ñ", "n", "ø", "o", "å", "a")
	return r.Replace(strings.ToLower(s))
}

func (c *Client) SetBlocked(ctx context.Context, who string, block bool) error {
	j, err := ParsePhoneOrJID(who)
	if err != nil {
		return err
	}
	a := events.BlocklistChangeActionUnblock
	if block {
		a = events.BlocklistChangeActionBlock
	}
	_, err = c.wa.UpdateBlocklist(ctx, j, a)
	return err
}

func (c *Client) Blocklist(ctx context.Context) ([]string, error) {
	b, err := c.wa.GetBlocklist(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(b.JIDs))
	for _, j := range b.JIDs {
		out = append(out, j.String())
	}
	return out, nil
}

func (c *Client) SetAbout(ctx context.Context, text string) error {
	return c.wa.SetStatusMessage(ctx, types.SetStatusInput{Text: &text})
}

// ---------- presence ----------

type PresenceInfo struct {
	Online   bool
	LastSeen time.Time
	Updated  time.Time
}

type TypingInfo struct {
	Chat, Sender, State string
	At                  time.Time
}

var (
	presMu   sync.Mutex
	presence = map[string]PresenceInfo{} // key: user part of JID
	typing   = map[string]TypingInfo{}   // key: chat JID
)

func recordPresence(v *events.Presence) {
	presMu.Lock()
	defer presMu.Unlock()
	presence[v.From.User] = PresenceInfo{Online: !v.Unavailable, LastSeen: v.LastSeen, Updated: time.Now()}
}

func recordChatPresence(v *events.ChatPresence) {
	presMu.Lock()
	defer presMu.Unlock()
	state := string(v.State)
	if v.State == types.ChatPresenceComposing && v.Media == types.ChatPresenceMediaAudio {
		state = "recording"
	}
	typing[v.Chat.String()] = TypingInfo{Chat: v.Chat.String(), Sender: v.Sender.String(), State: state, At: time.Now()}
}

// GetPresence briefly goes online, subscribes to each contact's presence, waits, then goes offline again.
// ponytail: online/last seen only arrive if the contact's privacy settings allow it; Ben shows as online for `wait`.
func (c *Client) GetPresence(ctx context.Context, who []string, wait time.Duration) (map[string]PresenceInfo, error) {
	jids, kept, err := parseAll(who)
	if err != nil {
		return nil, err
	}
	if err := c.wa.SendPresence(ctx, types.PresenceAvailable); err != nil {
		return nil, err
	}
	defer c.wa.SendPresence(context.Background(), types.PresenceUnavailable)
	keys := make([]string, len(jids))
	for i, j := range jids {
		keys[i] = j.User
		if j.Server == types.DefaultUserServer {
			if lid, err := c.wa.Store.LIDs.GetLIDForPN(ctx, j); err == nil && !lid.IsEmpty() {
				_ = c.wa.SubscribePresence(ctx, lid)
				keys[i] = keys[i] + "|" + lid.User
			}
		}
		if err := c.wa.SubscribePresence(ctx, j); err != nil {
			return nil, fmt.Errorf("%s: %w", kept[i], err)
		}
	}
	select {
	case <-time.After(wait):
	case <-ctx.Done():
	}
	presMu.Lock()
	defer presMu.Unlock()
	out := map[string]PresenceInfo{}
	for i, k := range keys {
		for _, u := range strings.Split(k, "|") {
			if p, ok := presence[u]; ok {
				out[kept[i]] = p
			}
		}
	}
	return out, nil
}

// RecentTyping lists chats where someone was typing or recording in the last `within`.
func RecentTyping(within time.Duration) []TypingInfo {
	presMu.Lock()
	defer presMu.Unlock()
	var out []TypingInfo
	for _, t := range typing {
		if time.Since(t.At) <= within && t.State != "paused" {
			out = append(out, t)
		}
	}
	return out
}

// SetChatState shows "typing…", "recording…" or clears it in a chat.
func (c *Client) SetChatState(ctx context.Context, chatJID, state string) error {
	chat, err := types.ParseJID(chatJID)
	if err != nil {
		return err
	}
	switch state {
	case "typing":
		return c.wa.SendChatPresence(ctx, chat, types.ChatPresenceComposing, types.ChatPresenceMediaText)
	case "recording":
		return c.wa.SendChatPresence(ctx, chat, types.ChatPresenceComposing, types.ChatPresenceMediaAudio)
	case "paused":
		return c.wa.SendChatPresence(ctx, chat, types.ChatPresencePaused, types.ChatPresenceMediaText)
	}
	return fmt.Errorf("state must be typing, recording or paused")
}
