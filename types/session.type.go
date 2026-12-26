package types

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)



type Session struct {
	 Id uuid.UUID `json:"id"`;
	 User uuid.UUID `json:"user"`;
	 UserAgent string `json:"user_agent"`;
	 IpAddress string `json:"ip_address"`;
	 Type SessionType `json:"type"`;
	 CreatedAt time.Time `json:"created_at"`;
	 ExpiresAt time.Time `json:"expires_at"`;
}

func NewSession(userId uuid.UUID, sessionType SessionType, userAgent, ipAddress string) *Session {
	now := time.Now()
	return &Session{
		Id: uuid.New(),
		User: userId,
		UserAgent: userAgent,
		IpAddress: ipAddress,
		Type: sessionType,
		CreatedAt: now,
		ExpiresAt: now.Add(sessionType.Duration()),
	}
}



type SessionType uint8
const (
	 SessionTypeAccess SessionType = iota
	 SessionTypeRefresh
)

func (s SessionType) String() string {
	switch s {
		case SessionTypeAccess:
			 return "access"
		case SessionTypeRefresh:
			 return "refresh"
		default:
			 return "unknown"
	}
}

func (s *SessionType) UnmarshalJSON(d []byte) error {
	var ss string;
	if err := json.Unmarshal(d, &ss); err != nil {
		log.Println("json unmarshal error ", err.Error())
		return err
	}
	switch ss {
		case SessionTypeAccess.String():
			 *s = SessionTypeAccess
		case SessionTypeRefresh.String():
			 *s = SessionTypeRefresh
		default:
			 return fmt.Errorf("invalid meeting status: (%s) \n", s)
	}

	return nil
}

func (s SessionType) Duration() time.Duration {
	switch s {
	case SessionTypeAccess:
		return time.Hour * 1
	case SessionTypeRefresh:
		return time.Hour * (24 * 30)
	default:
		return time.Millisecond * 10
	}
}

