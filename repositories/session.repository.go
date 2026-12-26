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
	sessionCollection = "sessions"
)

type SessionRepository struct {
	db *typesense.Client
	collection string
}


func GetSessionSchema() * api.CollectionSchema {
	return &api.CollectionSchema{
		Name: sessionCollection,
		Fields: []api.Field{
			{Name: "id", Type: "auto"},
			{Name: "user", Type: "auto"},
			{Name: "user_agent", Type: "auto"},
			{Name: "ip_address", Type: "auto"},
			{Name: "type", Type: "auto"},
			{Name: "expires_at", Type: "auto"},
			{Name: "created_at", Type: "auto"},
		},
	}
}

func convertMapToSession(m map[string]interface{}) (*types.Session, error) {
	t := new(types.Session)
	if b, err := json.Marshal(m); err != nil {
    return nil, err
	}else {
		if err := json.Unmarshal(b, &t); err != nil {
			return nil, err
		}

		return t, nil
	}
}


func NewSessionRepository() *SessionRepository {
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
	if(!slices.Contains(foundCollections, sessionCollection)){
		collectionSchema := GetSessionSchema()
		if collectionSchema == nil {
			log.Fatalln("[*] ❌💥 collection schema not found")
		}
		collectionResponse, err := dbb.Collections().Create(context.Background(), collectionSchema)
		if err != nil {
			log.Fatalln("[*] ❌💥 error creating collection: ", err)
		}

		log.Println("[*] 🗄️✅ Collection", collectionResponse, "created successfully 🎉")
	}

	return &SessionRepository{dbb, sessionCollection}
}


func (s *SessionRepository) Create(ctx context.Context, session *types.Session) (*types.Session, error) {
	ur, err := s.db.Collection(s.collection).Documents().Create(ctx, session, &api.DocumentIndexParameters{})
	if err != nil {
		return nil, err
	}

	newSession, err := convertMapToSession(ur)
	if err != nil {
		log.Println("[*] 🔍❌ Create session convert error:", err.Error())
    return nil, err
	}

	log.Println("[*] 🗄️✅ Session", newSession, "created successfully 🎉")

	return newSession, nil
}

 func (s *SessionRepository) GetAll(ctx context.Context, limit, offset int) ([]*types.Session, error) {
	res, err := s.db.Collection(s.collection).Retrieve(ctx)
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

func (s *SessionRepository) Get(ctx context.Context, id string) (*types.Session, error) {
	res, err := s.db.Collection(s.collection).Document(id).Retrieve(ctx)
	if err != nil {
		return nil, err
	}

	foundSession, err := convertMapToSession(res)
	if err != nil {
		log.Println("[*] 🔍❌ Get session convert error:", err.Error())
    return nil, err
	}

  log.Println("[*] 🗄️✅ Document with id", id, "retrieved successfully 🎉 ", foundSession)

	return foundSession, nil
}

func (s *SessionRepository) Search(ctx context.Context, key string, value interface{}) ([]*types.Session, error){
	searchParams := &api.SearchCollectionParams{
		QueryBy: pointer.String(key),
		Q: pointer.String(value.(string)),
	}
	res, err := s.db.Collection(s.collection).Documents().Search(ctx, searchParams)
	if err != nil {
		return nil, err
	}

	sessions := []*types.Session{}
	for _, hit := range *res.Hits {
		if session, err := convertMapToSession(*hit.Document); err != nil {
			return nil, err
		}else {
			sessions = append(sessions, session)
		}
	}

	return sessions, nil
}

func (s *SessionRepository) Update(ctx context.Context, session *types.Session) (string, error) {
	res, err := s.db.Collection(s.collection).Documents().Update(ctx, session, &api.UpdateDocumentsParams{})
	if err != nil {
    log.Println("[*] 🔍❌ Update error:", err.Error())
    return "", err
	}

  log.Println("[*] 🗄️✅ Document with id", res, "updated successfully 🎉")
  return "", nil
}

func (s *SessionRepository) UpdateFields(ctx context.Context, id string, fields map[string]interface{}) (string, error) {
	res, err := s.db.Collection(s.collection).Documents().Update(ctx, fields, &api.UpdateDocumentsParams{})

	if err != nil {
    log.Println("[*] 🔍❌ Update error:", err.Error())
    return "", err
	}

  log.Println("[*] 🗄️✅ Document with id", res, "updated successfully 🎉")
  return "", nil
}

func (s *SessionRepository) Delete(ctx context.Context, id string) error {
	_, err := s.db.Collection(s.collection).Document(id).Delete(ctx)
	if err != nil {
		return err
	}

	return nil
}

