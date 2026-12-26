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
	roomCollection = "rooms"
)

type RoomRepository struct {
	db *typesense.Client
	collection string
}


func GetRoomSchema() * api.CollectionSchema {
	return &api.CollectionSchema{
		Name: roomCollection,
		Fields: []api.Field{
			{Name: "id", Type: "auto"},
			{Name: "meeting", Type: "auto"},
			{Name: "created_at", Type: "auto"},
			{Name: "closed_at", Type: "auto"},
		},
	}
}

func convertMapToRoom(m map[string]interface{}) (*types.MeetingRoom, error) {
	t := new(types.MeetingRoom)
	if b, err := json.Marshal(m); err != nil {
    return nil, err
	}else {
		if err := json.Unmarshal(b, &t); err != nil {
			return nil, err
		}

		return t, nil
	}
}


func NewRoomRepository() *RoomRepository {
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
	if(!slices.Contains(foundCollections, roomCollection)){
		collectionSchema := GetRoomSchema()
		if collectionSchema == nil {
			log.Fatalln("[*] ❌💥 collection schema not found")
		}
		collectionResponse, err := dbb.Collections().Create(context.Background(), collectionSchema)
		if err != nil {
			log.Fatalln("[*] ❌💥 error creating collection: ", err)
		}

		log.Println("[*] 🗄️✅ Collection", collectionResponse, "created successfully 🎉")
	}

	return &RoomRepository{dbb, roomCollection}
}


func (r *RoomRepository) Create(ctx context.Context, room *types.MeetingRoom) (*types.MeetingRoom, error) {
	ur, err := r.db.Collection(r.collection).Documents().Create(ctx, room, &api.DocumentIndexParameters{})
	if err != nil {
		return nil, err
	}

	newRoom, err := convertMapToRoom(ur)
	if err != nil {
		log.Println("[*] 🔍❌ Create meeting room convert error:", err.Error())
    return nil, err
	}

	log.Println("[*] 🗄️✅ Room", newRoom, "created successfully 🎉")

	return newRoom, nil
}

 func (r *RoomRepository) GetAll(ctx context.Context, limit, offset int) ([]*types.MeetingRoom, error) {
	res, err := r.db.Collection(r.collection).Retrieve(ctx)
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

func (r *RoomRepository) Get(ctx context.Context, id string) (*types.MeetingRoom, error) {
	res, err := r.db.Collection(r.collection).Document(id).Retrieve(ctx)
	if err != nil {
		return nil, err
	}

	foundRoom, err := convertMapToRoom(res)
	if err != nil {
		log.Println("[*] 🔍❌ Get meeting room convert error:", err.Error())
    return nil, err
	}

  log.Println("[*] 🗄️✅ Document with id", id, "retrieved successfully 🎉 ", foundRoom)

	return foundRoom, nil
}

func (r *RoomRepository) Search(ctx context.Context, key string, value interface{}) ([]*types.MeetingRoom, error){
	searchParams := &api.SearchCollectionParams{
		QueryBy: pointer.String(key),
		Q: pointer.String(value.(string)),
	}
	res, err := r.db.Collection(r.collection).Documents().Search(ctx, searchParams)
	if err != nil {
		return nil, err
	}

	rooms := []*types.MeetingRoom{}
	for _, hit := range *res.Hits {
		if room, err := convertMapToRoom(*hit.Document); err != nil {
			return nil, err
		}else {
			rooms = append(rooms, room)
		}
	}

	return rooms, nil
}

func (r *RoomRepository) Update(ctx context.Context, room *types.MeetingRoom) (string, error) {
	res, err := r.db.Collection(r.collection).Documents().Update(ctx, room, &api.UpdateDocumentsParams{})
	if err != nil {
    log.Println("[*] 🔍❌ Update error:", err.Error())
    return "", err
	}

  log.Println("[*] 🗄️✅ Document with id", res, "updated successfully 🎉")
  return "", nil
}

func (r *RoomRepository) UpdateFields(ctx context.Context, id string, fields map[string]interface{}) (string, error) {
	res, err := r.db.Collection(r.collection).Documents().Update(ctx, fields, &api.UpdateDocumentsParams{})

	if err != nil {
    log.Println("[*] 🔍❌ Update error:", err.Error())
    return "", err
	}

  log.Println("[*] 🗄️✅ Document with id", res, "updated successfully 🎉")
  return "", nil
}

func (r *RoomRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Collection(r.collection).Document(id).Delete(ctx)
	if err != nil {
		return err
	}

	return nil
}


