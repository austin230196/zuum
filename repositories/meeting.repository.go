package repository


import (
	"context"
	"encoding/json"
	"log"
	"slices"

	"github.com/typesense/typesense-go/v4/typesense"
	"github.com/typesense/typesense-go/v4/typesense/api"
	"github.com/typesense/typesense-go/v4/typesense/api/pointer"

	"github.com/austin230196/zuum/db"
	"github.com/austin230196/zuum/types"
)

var (
	meetingCollection = "meetings"
)

type MeetingRepository struct {
	db *typesense.Client
	collection string
}


func GetMeetingSchema() * api.CollectionSchema {
	return &api.CollectionSchema{
		Name: meetingCollection,
		Fields: []api.Field{
			{Name: "id", Type: "auto"},
			{Name: "owner", Type: "auto"},
			{Name: "status", Type: "auto"},
			{Name: "invited", Type: "auto"},
			{Name: "title", Type: "auto"},
			{Name: "description", Type: "auto"},
			{Name: "scheduled_at", Type: "auto"},
			{Name: "duration", Type: "auto"},
		},
	}
}

func convertMapToMeeting(m map[string]interface{}) (*types.Meeting, error) {
	t := new(types.Meeting)
	if b, err := json.Marshal(m); err != nil {
    return nil, err
	}else {
		if err := json.Unmarshal(b, &t); err != nil {
			return nil, err
		}

		return t, nil
	}
}


func NewMeetingRepository() *MeetingRepository {
  dbb := db.GetDB()
	foundCollections := []string{}

	//get current collections
	existingCollections, err := dbb.Collections().Retrieve(context.Background(), &api.GetCollectionsParams{})

	if err != nil {
    log.Fatalln("[*] ❌💥 error getting collections: ", err)
	}
	for idx, col := range existingCollections {
		log.Println("[*] 🗄️ Collection", idx, " contains: ", col.Name)
		foundCollections = append(foundCollections, col.Name)
	}

	//create collections
	if(!slices.Contains(foundCollections, meetingCollection)){
		collectionSchema := GetMeetingSchema()
		if collectionSchema == nil {
			log.Fatalln("[*] ❌💥 collection schema not found")
		}
		collectionResponse, err := dbb.Collections().Create(context.Background(), collectionSchema)
		if err != nil {
			log.Fatalln("[*] ❌💥 error creating collection: ", err)
		}

		log.Println("[*] 🗄️✅ Collection", collectionResponse, "created successfully 🎉")
	}

	return &MeetingRepository{dbb, meetingCollection}
}


func (m *MeetingRepository) Create(ctx context.Context, meeting *types.Meeting) (*types.Meeting, error) {
	ur, err := m.db.Collection(m.collection).Documents().Create(ctx, meeting, &api.DocumentIndexParameters{})
	if err != nil {
		return nil, err
	}

	newMeeting, err := convertMapToMeeting(ur)
	if err != nil {
		log.Println("[*] 🔍❌ Create meeting convert error:", err.Error())
    return nil, err
	}

	log.Println("[*] 🗄️✅ Meeting", newMeeting, "created successfully 🎉")

	return newMeeting, nil
}

 func (m *MeetingRepository) GetAll(ctx context.Context, limit, offset int) ([]*types.Meeting, error) {
	res, err := m.db.Collection(m.collection).Retrieve(ctx)
	if err != nil {
    log.Println("[*] 🔍❌ GetAll error:", err.Error())
    return nil, err
	}
	log.Println("[*] 🗄️✅ Collection", res, "retrieved successfully 🎉")

	// users := []*User{}
	// for _, hit := range *res.Hits {
	// 	if user, err := convertMapToUser(*hit.Document); err != nil {
	// 		return nil, err
	// 	}else {
	// 		users = append(users, user)
	// 	}
	// }

  return nil, nil
}

func (m *MeetingRepository) Get(ctx context.Context, id string) (*types.Meeting, error) {
	res, err := m.db.Collection(m.collection).Document(id).Retrieve(ctx)
	if err != nil {
		return nil, err
	}

	foundMeeting, err := convertMapToMeeting(res)
	if err != nil {
		log.Println("[*] 🔍❌ Get meeting convert error:", err.Error())
    return nil, err
	}

  log.Println("[*] 🗄️✅ Document with id", id, "retrieved successfully 🎉 ", foundMeeting)

	return foundMeeting, nil
}

func (m *MeetingRepository) Search(ctx context.Context, key string, value interface{}) ([]*types.Meeting, error){
	searchParams := &api.SearchCollectionParams{
		QueryBy: pointer.String(key),
		Q: pointer.String(value.(string)),
	}
	res, err := m.db.Collection(m.collection).Documents().Search(ctx, searchParams)
	if err != nil {
		return nil, err
	}

	meetings := []*types.Meeting{}
	for _, hit := range *res.Hits {
		if meeting, err := convertMapToMeeting(*hit.Document); err != nil {
			return nil, err
		}else {
			meetings = append(meetings, meeting)
		}
	}

	return meetings, nil
}

func (m *MeetingRepository) Update(ctx context.Context, meeting *types.Meeting) (string, error) {
	res, err := m.db.Collection(m.collection).Documents().Update(ctx, meeting, &api.UpdateDocumentsParams{})
	if err != nil {
    log.Println("[*] 🔍❌ Update error:", err.Error())
    return "", err
	}

  log.Println("[*] 🗄️✅ Document with id", res, "updated successfully 🎉")
  return "", nil
}

func (m *MeetingRepository) UpdateFields(ctx context.Context, id string, fields map[string]interface{}) (string, error) {
	res, err := m.db.Collection(m.collection).Documents().Update(ctx, fields, &api.UpdateDocumentsParams{})

	if err != nil {
    log.Println("[*] 🔍❌ Update error:", err.Error())
    return "", err
	}

  log.Println("[*] 🗄️✅ Document with id", res, "updated successfully 🎉")
  return "", nil
}

func (m *MeetingRepository) Delete(ctx context.Context, id string) error {
	_, err := m.db.Collection(m.collection).Document(id).Delete(ctx)
	if err != nil {
		return err
	}

	return nil
}

