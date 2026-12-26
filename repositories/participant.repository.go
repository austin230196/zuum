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
	participantCollection = "participants"
)

type ParticipantRepository struct {
	db *typesense.Client
	collection string
}

func GetParticipantSchema() * api.CollectionSchema {
	return &api.CollectionSchema{
		Name: participantCollection,
		Fields: []api.Field{
			{Name: "id", Type: "auto"},
			{Name: "room", Type: "auto"},
			{Name: "user", Type: "auto"},
			{Name: "joined_at", Type: "auto"},
			{Name: "left_at", Type: "auto"},
		},
	}
}

func convertMapToParticipant(m map[string]interface{}) (*types.Participant, error) {
	t := new(types.Participant)
	if b, err := json.Marshal(m); err != nil {
    return nil, err
	}else {
		if err := json.Unmarshal(b, &t); err != nil {
			return nil, err
		}

		return t, nil
	}
}


func NewParticipantRepository() *ParticipantRepository {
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
	if(!slices.Contains(foundCollections, participantCollection)){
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

	return &ParticipantRepository{dbb, participantCollection}
}


func (p *ParticipantRepository) Create(ctx context.Context, participant *types.Participant) (*types.Participant, error) {
	ur, err := p.db.Collection(p.collection).Documents().Create(ctx, participant, &api.DocumentIndexParameters{})
	if err != nil {
		return nil, err
	}

	newParticipant, err := convertMapToParticipant(ur)
	if err != nil {
		log.Println("[*] 🔍❌ Create participant convert error:", err.Error())
    return nil, err
	}

	log.Println("[*] 🗄️✅ Participant", newParticipant, "created successfully 🎉")

	return newParticipant, nil
}

 func (p *ParticipantRepository) GetAll(ctx context.Context, limit, offset int) ([]*types.Participant, error) {
	res, err := p.db.Collection(p.collection).Retrieve(ctx)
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

func (p *ParticipantRepository) Get(ctx context.Context, id string) (*types.Participant, error) {
	res, err := p.db.Collection(p.collection).Document(id).Retrieve(ctx)
	if err != nil {
		return nil, err
	}

	foundParticipant, err := convertMapToParticipant(res)
	if err != nil {
		log.Println("[*] 🔍❌ Get participant convert error:", err.Error())
    return nil, err
	}

  log.Println("[*] 🗄️✅ Document with id", id, "retrieved successfully 🎉 ", foundParticipant)

	return foundParticipant, nil
}

func (p *ParticipantRepository) Search(ctx context.Context, key string, value interface{}) ([]*types.Participant, error){
	searchParams := &api.SearchCollectionParams{
		QueryBy: pointer.String(key),
		Q: pointer.String(value.(string)),
	}
	res, err := p.db.Collection(p.collection).Documents().Search(ctx, searchParams)
	if err != nil {
		return nil, err
	}

	participants := []*types.Participant{}
	for _, hit := range *res.Hits {
		if participant, err := convertMapToParticipant(*hit.Document); err != nil {
			return nil, err
		}else {
			participants = append(participants, participant)
		}
	}

	return participants, nil
}

func (p *ParticipantRepository) Update(ctx context.Context, participant *types.Participant) (string, error) {
	res, err := p.db.Collection(p.collection).Documents().Update(ctx, participant, &api.UpdateDocumentsParams{})
	if err != nil {
    log.Println("[*] 🔍❌ Update error:", err.Error())
    return "", err
	}

  log.Println("[*] 🗄️✅ Document with id", res, "updated successfully 🎉")
  return "", nil
}

func (p *ParticipantRepository) UpdateFields(ctx context.Context, id string, fields map[string]interface{}) (string, error) {
	res, err := p.db.Collection(p.collection).Documents().Update(ctx, fields, &api.UpdateDocumentsParams{})

	if err != nil {
    log.Println("[*] 🔍❌ Update error:", err.Error())
    return "", err
	}

  log.Println("[*] 🗄️✅ Document with id", res, "updated successfully 🎉")
  return "", nil
}

func (p *ParticipantRepository) Delete(ctx context.Context, id string) error {
	_, err := p.db.Collection(p.collection).Document(id).Delete(ctx)
	if err != nil {
		return err
	}

	return nil
}

