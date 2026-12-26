package types

import (
	"time"

	"github.com/google/uuid"
)

type Participant struct {
	Id       uuid.UUID  `json:"id"`
	Room     uuid.UUID  `json:"room"`
	User     uuid.UUID  `json:"user"`
	JoinedAt time .Time  `json:"joined_at"`
	LeftAt   *time.Time `json:"left_at"`
}

func NewParticipant(user uuid.UUID, room uuid.UUID) *Participant {
	return &Participant{
		Id: uuid.New(),
		Room: room,
		User: user,
		JoinedAt: time.Now(),
		LeftAt: nil,
	}
}

