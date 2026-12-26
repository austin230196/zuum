package types

import (
	"fmt"
	"maps"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)


type MeetingRoom struct {
	 Id uuid.UUID `json:"id"`;
	 Meeting uuid.UUID `json:"meeting"`
	 // Participants map[*Conn]*Participant `json:"participant"`;
	 CreatedAt time.Time `json:"created_at"`;
	 ClosedAt *time.Time `json:"closed_at"`;
}

// func (m *MeetingRoom) ParticipantExists(p *Conn) bool {
// 	for k := range maps.Keys(m.Participants) {
// 		if k == p {
// 			return true
// 		}
// 	}
//
// 	return false
// }
//
// func (m *MeetingRoom) AddParticipant(userId uuid.UUID, p *Conn) error {
// 	if(m.ParticipantExists(p)) {
// 		return fmt.Errorf("add participant error: %+v already in room\n", userId)
// 	}
// 	m.Participants[p] = NewParticipant(userId)
//
// 	return nil
// }
//
// func (m *MeetingRoom) RemoveParticipant(userId uuid.UUID, p *Conn) error {
// 	if(!m.ParticipantExists(p)){
// 		return fmt.Errorf("remove participant error: %+v not in room\n", userId)
// 	}
//
// 	delete(m.Participants, p)
//
// 	return nil
// }

func (m *MeetingRoom) Close() error {
	now := time.Now()
	m.ClosedAt = &now

	return nil
}

