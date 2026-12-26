### ZUUM

## Description
   It is a meeting app, solely focused and centered around meetings exclusively

## Technologies
- Frontend: Svelte.
- Backend: Golang.
- Database: Typesense.
- Websockets.
- WebRTC.
- Redis: Cache.
- Email provider. Private email.
- 


## Schemas
 ```go

 //for unauthenticated users
 type Guest struct {
     Id uuid.UUID `json:"id"`;
     Email string `json:"email"`;
     CreatedAt time.Time `json:"created_at"`;
     UpdatedAt time.Time `json:"updated_at"`;
 }

 type User struct {
     Id uuid.UUID `json:"id"`;
     FirstName string `json:"first_name"`;
     LastName string `json:"last_name"`;
     OtherNames string `json:"other_names"`;
     Email string `json:"email"`;
     CreatedAt time.Time `json:"created_at"`;
 }
 func NewUser(firstName, lastName, otherNames, email string) *User;

 type Session struct {
     Id uuid.UUID `json:"id"`;
     User uuid.UUID `json:"user"`;
     UserAgent string `json:"user_agent"`;
     IpAddress string `json:"ip_address"`;
     Type SessionType `json:"type"`;
     CreatedAt time.Time `json:"created_at"`;
     ExpiresAt time.Time `json:"expires_at"`;
 }
 func NewSession(userId uuid.UUID, sessionType SessionType, userAgent, ipAddress string) *Session;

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
     if err := json.Unmarshal(d, &s); err != nil {
         log.Println("json unmarshal error ", err.Error())
         return err
     }
     switch s {
         case MeetingStatusPending.String():
         *m = MeetingStatusPending
         break
         case MeetingStatusActive.String():
         *m = MeetingStatusActive
         break
         case MeetingStatusFinished.String():
         *m = MeetingStatusFinished
         break
         case MeetingStatusEnded.String():
         *m = MeetingStatusEnded
         break
         default:
         return fmt.Errorf("invalid meeting status: (%s) \n", s)
     }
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
 func NewMeeting(owner uuid.UUID, scheduledAt time.Time, duration time.Duration, invited []string, title, description string) *Meeting;
 func (m *Meeting) GetMeetingLink() string;
 func (m *Meeting) GetMeetingRoom() string;
 func (m *Meeting) RemainingMinutes() time.Duration;
 
 type Participant struct {
     User uuid.UUID `json:"user"`;
     JoinedAt time.Time `json:"joined_at"`;
     LeftAt *time.Time `json:"left_at"`;
 }
 func NewParticipant(user uuid.UUID) *Participant;

 type MeetingRoom struct {
     Id uuid.UUID `json:"id"`;
     Meeting uuid.UUID `json:"meeting"`
     Participants map[Connection]*Participant `json:"participant"`;
     CreatedAt time.Time `json:"created_at"`;
     ClosedAt *time.Time `json:"closed_at"`;
 }
 func NewMeetingRoom(meetingId uuid.UUID) *MeetingRoom;
 func (m *MeetingRoom) GetMessages() []Message;
 func (m *MeetingRoom) AddParticipant(p Connection) error;
 func (m *MeetingRoom) RemoveParticipant(p Connection) error;
 func (m *MeetingRoom) Close() error;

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
         break
         case MessageTypeAudio.String():
         *m = MessageTypeAudio
         break
         case MessageTypeImage.String():
         *m = MessageTypeImage
         break
         case MessageTypeText.String():
         *m = MessageTypeText
         break
         default:
         return fmt.Errorf("invalid message type: (%s) \n", s)
     }
 }

 type Message struct {
     Id int32 `json:"id"`;
     Room uuid.UUID `json:"room"`;
     Type MessageType `json:"type"`;
     Message string `json:"message"`;
     SentAt time.Time `json:"sent_at"`;
     Sender uuid.UUID `json:"sender"`;
 }
 func NewMessage(room uuid.UUID, messageType MessageType, sender uuid.UUID, message string) *Message;

 ```


## Cache
This is where the codes we generate for the user to login will leave.
```go 
  key := "code:access:"+userId
  type AccessCode struct {
      Id uuid.UUID `json:"id"`;
      User uuid.UUID `json:"user"`;
      Code string `json:"code"`;
      CreatedAt time.Time `json:"created_at"`;
      Duration time.Duration `json:"duration"`;
  }
```


## Worker
This is going to be a module whose sole purpose is to go through all the meetings and start the ones that are scheduled to start today (which is create a meeting room)


## Routes
- /meetings [GET] -> Get all meetings.
- /meetings/{meetingId} [GET] -> Get a meeting.
- /meetings [POST] -> Create a new meeting.
- /meetings/quick [POST] -> Create a new quick meeting.
- /meetings/{meetingId} [PUT] -> Update a meeting.
- /meetings/{meetingId}/room [GET] -> Get meeting room.
- /meetings/{meetingId}/room/join [PUT] -> Join a room.
- /meetings/{meetingId}/room/leave [PUT] -> Leave a room.

- /rooms/{roomId}/messages [GET] -> Get room messages.
- /rooms/{roomId}/messages [POST] -> Send message to room.
- /rooms/{roomId}/remove [PUT] -> Remove from room.
- /ws/rooms/{roomId} [GET] -> Connect to the room using websockets.

- /access/grant [POST] -> Grant access to account.
- /access/social [POST] -> Grant access using a social media account. **V2**
- /access/verify [POST] -> Verify code belongs to account.
- /access [GET] -> Get a user's access details.
- /access/refresh [POST] -> Refresh an access token (don't forget to also rotate the refresh token).


## External Services
- Private Mail.
- WebRTC. 
- Cloudflare R2 for Object Storage.

### WebRTC Part
