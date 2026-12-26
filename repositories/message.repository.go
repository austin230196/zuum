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
	messageCollection = "messages"
)

type MessageRepository struct {
	db *typesense.Client
	collection string
}


func GetMessageSchema() * api.CollectionSchema {
	return &api.CollectionSchema{
		Name: messageCollection,
		Fields: []api.Field{
			{Name: "id", Type: "auto"},
			{Name: "room", Type: "auto"},
			{Name: "type", Type: "auto"},
			{Name: "message", Type: "auto"},
			{Name: "sender", Type: "auto"},
			{Name: "sent_at", Type: "auto"},
		},
	}
}

func convertMapToMessage(m map[string]interface{}) (*types.Message, error) {
	t := new(types.Message)
	if b, err := json.Marshal(m); err != nil {
    return nil, err
	}else {
		if err := json.Unmarshal(b, &t); err != nil {
			return nil, err
		}

		return t, nil
	}
}


func NewMessageRepository() *MessageRepository {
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
	if(!slices.Contains(foundCollections, messageCollection)){
		collectionSchema := GetMessageSchema()
		if collectionSchema == nil {
			log.Fatalln("[*] ❌💥 collection schema not found")
		}
		collectionResponse, err := dbb.Collections().Create(context.Background(), collectionSchema)
		if err != nil {
			log.Fatalln("[*] ❌💥 error creating collection: ", err)
		}

		log.Println("[*] 🗄️✅ Collection", collectionResponse, "created successfully 🎉")
	}

	return &MessageRepository{dbb, messageCollection}
}


func (m *MessageRepository) Create(ctx context.Context, message *types.Message) (*types.Message, error) {
	ur, err := m.db.Collection(m.collection).Documents().Create(ctx, message, &api.DocumentIndexParameters{})
	if err != nil {
		return nil, err
	}

	newMessage, err := convertMapToMessage(ur)
	if err != nil {
		log.Println("[*] 🔍❌ Create message convert error:", err.Error())
    return nil, err
	}

	log.Println("[*] 🗄️✅ Message", newMessage, "created successfully 🎉")

	return newMessage, nil
}

 func (m *MessageRepository) GetAll(ctx context.Context, limit, offset int) ([]*types.Message, error) {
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

func (m *MessageRepository) Get(ctx context.Context, id string) (*types.Message, error) {
	res, err := m.db.Collection(m.collection).Document(id).Retrieve(ctx)
	if err != nil {
		return nil, err
	}

	foundMessage, err := convertMapToMessage(res)
	if err != nil {
		log.Println("[*] 🔍❌ Get message convert error:", err.Error())
    return nil, err
	}

  log.Println("[*] 🗄️✅ Document with id", id, "retrieved successfully 🎉 ", foundMessage)

	return foundMessage, nil
}

func (m *MessageRepository) Search(ctx context.Context, key string, value interface{}) ([]*types.Message, error){
	searchParams := &api.SearchCollectionParams{
		QueryBy: pointer.String(key),
		Q: pointer.String(value.(string)),
	}
	res, err := m.db.Collection(m.collection).Documents().Search(ctx, searchParams)
	if err != nil {
		return nil, err
	}

	messages := []*types.Message{}
	for _, hit := range *res.Hits {
		if message, err := convertMapToMessage(*hit.Document); err != nil {
			return nil, err
		}else {
			messages = append(messages, message)
		}
	}

	return messages, nil
}

func (m *MessageRepository) Update(ctx context.Context, message *types.Message) (string, error) {
	res, err := m.db.Collection(m.collection).Documents().Update(ctx, message, &api.UpdateDocumentsParams{})
	if err != nil {
    log.Println("[*] 🔍❌ Update error:", err.Error())
    return "", err
	}

  log.Println("[*] 🗄️✅ Document with id", res, "updated successfully 🎉")
  return "", nil
}

func (m *MessageRepository) UpdateFields(ctx context.Context, id string, fields map[string]interface{}) (string, error) {
	res, err := m.db.Collection(m.collection).Documents().Update(ctx, fields, &api.UpdateDocumentsParams{})

	if err != nil {
    log.Println("[*] 🔍❌ Update error:", err.Error())
    return "", err
	}

  log.Println("[*] 🗄️✅ Document with id", res, "updated successfully 🎉")
  return "", nil
}

func (m *MessageRepository) Delete(ctx context.Context, id string) error {
	_, err := m.db.Collection(m.collection).Document(id).Delete(ctx)
	if err != nil {
		return err
	}

	return nil
}

