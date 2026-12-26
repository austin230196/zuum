package repository

import (
	"context"
	"encoding/json"
	"log"
	"slices"

	"github.com/typesense/typesense-go/v4/typesense"
	"github.com/typesense/typesense-go/v4/typesense/api"
	"github.com/typesense/typesense-go/v4/typesense/api/pointer"

	"zuum/db"
)



type UserRepository struct {
	db *typesense.Client
	collection string
}


func GetUserSchema() * api.CollectionSchema {
	return &api.CollectionSchema{
		Name: "users",
		Fields: []api.Field{
			{Name: "id", Type: "auto"},
			{Name: "first_name", Type: "auto"},
			{Name: "other_names", Type: "auto"},
			{Name: "email", Type: "auto"},
			{Name: "avatar", Type: "auto"},
			{Name: "updated_at", Type: "auto"},
			{Name: "created_at", Type: "auto"},
			{Name: "status", Type: "auto"},
		},
	}
}

func convertMapToUser(m map[string]interface{}) (*User, error) {
	t := new(User)
	if b, err := json.Marshal(m); err != nil {
    return nil, err
	}else {
		if err := json.Unmarshal(b, &t); err != nil {
			return nil, err
		}

		return t, nil
	}
}


func NewUserRepository() *UserRepository {
  dbb := db.GetDB()
	collection := "users"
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
	if(!slices.Contains(foundCollections, collection)){
		collectionSchema := GetSchema()
		if collectionSchema == nil {
			log.Fatalln("[*] ❌💥 collection schema not found")
		}
		collectionResponse, err := dbb.Collections().Create(context.Background(), collectionSchema)
		if err != nil {
			log.Fatalln("[*] ❌💥 error creating collection: ", err)
		}

		log.Println("[*] 🗄️✅ Collection", collectionResponse, "created successfully 🎉")
	}

	return &UserRepository{dbb, collection}
}


func (u *UserRepository) Create(ctx context.Context, first_name, other_names, email string) (*User, error) {
	user := NewUser(first_name, other_names, email)
	ur, err := u.db.Collection(u.collection).Documents().Create(ctx, user, &api.DocumentIndexParameters{})
	if err != nil {
		return nil, err
	}

	newUser, err := convertMapToUser(ur)
	if err != nil {
		log.Println("[*] 🔍❌ Create user convert error:", err.Error())
    return nil, err
	}

	log.Println("[*] 🗄️✅ User", newUser, "created successfully 🎉")

	return newUser, nil
}

 func (u *UserRepository) GetAll(ctx context.Context, limit, offset int) ([]*User, error) {
	res, err := u.db.Collection(u.collection).Retrieve(ctx)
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

func (u *UserRepository) Get(ctx context.Context, id string) (*User, error) {
	res, err := u.db.Collection(u.collection).Document(id).Retrieve(ctx)
	if err != nil {
		return nil, err
	}

	foundUser, err := convertMapToUser(res)
	if err != nil {
		log.Println("[*] 🔍❌ Get user convert error:", err.Error())
    return nil, err
	}
  log.Println("[*] 🗄️✅ Document with id", id, "retrieved successfully 🎉 ", foundUser)
	return foundUser, nil
}

func (u *UserRepository) Search(ctx context.Context, key string, value interface{}) ([]*User, error){
	searchParams := &api.SearchCollectionParams{
		QueryBy: pointer.String(key),
		Q: pointer.String(value.(string)),
	}
	res, err := u.db.Collection(u.collection).Documents().Search(ctx, searchParams)
	if err != nil {
		return nil, err
	}

	users := []*User{}
	for _, hit := range *res.Hits {
		if user, err := convertMapToUser(*hit.Document); err != nil {
			return nil, err
		}else {
			users = append(users, user)
		}
	}

	return users, nil
}

func (u *UserRepository) Update(ctx context.Context, user *User) (string, error) {
	res, err := u.db.Collection(u.collection).Documents().Update(ctx, user, &api.UpdateDocumentsParams{})
	if err != nil {
    log.Println("[*] 🔍❌ Update error:", err.Error())
    return "", err
	}

  log.Println("[*] 🗄️✅ Document with id", res, "updated successfully 🎉")
  return "", nil
}

func (u *UserRepository) UpdateFields(ctx context.Context, id string, fields map[string]interface{}) (string, error) {
	res, err := u.db.Collection(u.collection).Documents().Update(ctx, fields, &api.UpdateDocumentsParams{})

	if err != nil {
    log.Println("[*] 🔍❌ Update error:", err.Error())
    return "", err
	}

  log.Println("[*] 🗄️✅ Document with id", res, "updated successfully 🎉")
  return "", nil
}

func (u *UserRepository) Delete(ctx context.Context, id string) error {
	_, err := u.db.Collection(u.collection).Document(id).Delete(ctx)
	if err != nil {
		return err
	}

	return nil
}



