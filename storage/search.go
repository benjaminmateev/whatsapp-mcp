package storage

import "time"

// SearchFilter narrows a message search. Zero values mean "no filter".
type SearchFilter struct {
	Query     string
	UseGlob   bool
	SenderJID string
	ChatJID   string
	After     time.Time
	Before    time.Time
	Limit     int
}

// SearchMessagesAdvanced searches message text and media file names, with optional chat, sender and date filters.
func (s *MessageStore) SearchMessagesAdvanced(f SearchFilter) ([]MessageWithNames, error) {
	q := `
		SELECT id, chat_jid, sender_jid, sender_push_name, sender_contact_name, chat_name,
		       text, timestamp, is_from_me, message_type,
		       media_file_path, media_file_name, media_file_size, media_mime_type,
		       media_width, media_height, media_duration, media_download_status,
		       media_download_timestamp, media_download_error
		FROM messages_with_names WHERE 1=1`
	var args []any
	if f.Query != "" {
		if f.UseGlob {
			q += " AND (text GLOB ? OR media_file_name GLOB ?)"
			args = append(args, f.Query, f.Query)
		} else {
			q += " AND (text LIKE ? OR media_file_name LIKE ?)"
			args = append(args, "%"+f.Query+"%", "%"+f.Query+"%")
		}
	}
	if f.SenderJID != "" {
		q += " AND sender_jid = ?"
		args = append(args, f.SenderJID)
	}
	if f.ChatJID != "" {
		q += " AND chat_jid = ?"
		args = append(args, f.ChatJID)
	}
	if !f.After.IsZero() {
		q += " AND timestamp >= ?"
		args = append(args, f.After.Unix())
	}
	if !f.Before.IsZero() {
		q += " AND timestamp < ?"
		args = append(args, f.Before.Unix())
	}
	q += " ORDER BY timestamp DESC LIMIT ?"
	args = append(args, f.Limit)
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return s.scanMessagesWithNames(rows)
}
