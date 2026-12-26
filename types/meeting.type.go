package types

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)



type MeetingStatus uint8
const (
	 MeetingStatusPending MeetingStatus = iota
	 MeetingStatusActive
	 MeetingStatusEnded
	 MeetingStatusFinished
)

func (m MeetingStatus) String() string {
	switch m {
		case MeetingStatusPending:
			 return "pending"
		case MeetingStatusActive:
			 return "active"
		case MeetingStatusEnded:
			 return "ended"
		case MeetingStatusFinished:
			 return "finished"
		default:
			 return "unknown"
	}
}

func (m *MeetingStatus) UnmarshalJSON(d []byte) error {
	var s string;
	if err := json .Unmarshal(d, &s); err != nil {
		log.Println("json unmarshal error ", err.Error())
		return err
	}
	switch s {
		case MeetingStatusPending.String():
			 *m = MeetingStatusPending
		case MeetingStatusActive.String():
			 *m = MeetingStatusActive
		case MeetingStatusFinished.String():
			 *m = MeetingStatusFinished
		case MeetingStatusEnded.String():
			 *m = MeetingStatusEnded
		default:
			 return fmt.Errorf("invalid meeting status: (%s) \n", s)
	}

	return nil
}

type Meeting struct {
	 Id uuid.UUID `json:"id"`;
	 Owner uuid.UUID `json:"owner"`;
	 Status MeetingStatus `json:"status"`;
	 Invited []string `json:"invited"`;
	 ScheduledAt time.Time `json:"scheduled_at"`;
	 Duration time.Duration `json:"duration"`;
	 Title string `json:"title"`;
	 Description string `json:"description"`;
}

func NewMeeting(owner uuid.UUID, scheduledAt time.Time, duration time.Duration, invited []string, title, description string) *Meeting{
	return &Meeting{
		Id: uuid.New(),
		Owner: owner,
		Status: MeetingStatusPending,
		Invited: invited,
		ScheduledAt: scheduledAt,
		Duration: duration,
		Title: title,
		Description: description,
	}
}

func (m *Meeting) RemainingMinutes() *time.Duration {
	c := m.ScheduledAt.Add(m.Duration).Compare(time.Now())

	if c == 1 {
		diff := time.Until(m.ScheduledAt.Add(m.Duration))
		return &diff
	}else {
		return nil
	}
}

