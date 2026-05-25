package models

import "encoding/json"

type MessageType string

const (
	TypeNotification  MessageType = "notification"
	TypeDismiss       MessageType = "dismiss"
	TypeReply         MessageType = "reply"
	TypeClipboard     MessageType = "clipboard"
	TypeClipboardPush MessageType = "clipboard_push"
	TypeBattery       MessageType = "battery"
	TypeDNDStatus     MessageType = "dnd_status"
	TypeFileOffer     MessageType = "file_offer"
	TypeFileAccept    MessageType = "file_accept"
	TypeFileChunk     MessageType = "file_chunk"
	TypeFileComplete  MessageType = "file_complete"
	TypeMediaInfo     MessageType = "media_info"
	TypeRingPhone     MessageType = "ring_phone"
	TypePing          MessageType = "ping"
	TypePong          MessageType = "pong"
	TypePairAck       MessageType = "pair_ack"
)

type Message struct {
	Type      MessageType     `json:"type"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	Timestamp int64           `json:"timestamp"`
}

type NotificationPayload struct {
	AppName string `json:"app_name"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	ID      string `json:"id"`
}

type ClipboardPayload struct {
	Content string `json:"content"`
}

type BatteryPayload struct {
	Level    int  `json:"level"`
	Charging bool `json:"charging"`
}

type DNDPayload struct {
	Enabled bool `json:"enabled"`
}

type ReplyPayload struct {
	NotificationID string `json:"notification_id"`
	Text           string `json:"text"`
}

type DismissPayload struct {
	NotificationID string `json:"notification_id"`
}

type FileOfferPayload struct {
	TransferID string `json:"transfer_id"`
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	MimeType   string `json:"mime_type"`
}

type FileAcceptPayload struct {
	TransferID string `json:"transfer_id"`
}

type FileChunkPayload struct {
	TransferID string `json:"transfer_id"`
	Index      int    `json:"index"`
	Data       []byte `json:"data"`
	Final      bool   `json:"final"`
}

type FileCompletePayload struct {
	TransferID string `json:"transfer_id"`
}

type MediaInfoPayload struct {
	Title   string `json:"title"`
	Artist  string `json:"artist"`
	Album   string `json:"album"`
	Playing bool   `json:"playing"`
}

type PairAckPayload struct {
	DeviceName string `json:"device_name"`
}
