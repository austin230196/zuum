package types

import (
	"time"

	"github.com/google/uuid"
)


type Guest struct {
	 Id uuid.UUID `json:"id"`;
	 Email string `json:"email"`;
	 CreatedAt time.Time `json:"created_at"`;
	 UpdatedAt time.Time `json:"updated_at"`;
}
func NewGuest() *Guest {
	return &Guest{
		Id: uuid.New(),
		Email: uuid.Future.String(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

type User struct {
	 Id uuid.UUID `json:"id"`;
	 FirstName string `json:"first_name"`;
	 LastName string `json:"last_name"`;
	 OtherNames string `json:"other_names"`;
	 Email string `json:"email"`;
	 CreatedAt time.Time `json:"created_at"`;
	 UpdatedAt time.Time `json:"updated_at"`;
}

func NewUser(firstName, lastName, otherNames, email string) *User {
	now := time.Now()

	return &User{
		Id: uuid.New(),
		Email: email,
		FirstName: firstName,
		LastName: lastName,
		OtherNames: otherNames,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

