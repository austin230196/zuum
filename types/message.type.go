package types

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)


type MessageType uint8
const (
	 MessageTypeVideo MessageType = iota
	 MessageTypeAudio
	 MessageTypeImage
	 MessageTypeText
)

func (m MessageType) String() string {
	switch m {
		case MessageTypeVideo:
			 return "video"
		case MessageTypeAudio:
			 return "audio"
		case MessageTypeImage:
			 return "image"
		case MessageTypeText:
			 return "text"
		default:
			 return "unknown"
	}
}

func (m *MessageType) UnmarshalJSON(d []byte) error {
	var s string;
	if err := json.Unmarshal(d, &s); err != nil {
			 log.Println("json unmarshal error ", err.Error())
			 return err
	}
	switch s {
		case MessageTypeVideo.String():
			 *m = MessageTypeVideo
		case MessageTypeAudio.String():
			 *m = MessageTypeAudio
		case MessageTypeImage.String():
			 *m = MessageTypeImage
		case MessageTypeText.String():
			 *m = MessageTypeText
		default:
			 return fmt.Errorf("invalid message type: (%s) \n", s)
	}

	return nil
}

type Message struct {
	 Id uuid.UUID `json:"id"`;
	 Room uuid.UUID `json:"room"`;
	 Type MessageType `json:"type"`;
	 Message string `json:"message"`;
	 SentAt time.Time `json:"sent_at"`;
	 Sender uuid.UUID `json:"sender"`;
}

func NewMessage(room uuid.UUID, messageType MessageType, sender uuid.UUID, message string) *Message {
	return &Message{
		Id: uuid.New(),
		Room: room,
		Type: messageType,
		Message: message,
		Sender: sender,
		SentAt: time.Now(),
	}
}

