
package repository



import (

	"context"

	"database/sql"

)



// User represents the data model.

type User struct {

	ID string

	Email string

	CreatedAt time.Time

}



// UserRepository defines the interface for database operations.

type UserRepository interface {

	Create(ctx context.Context, item *User) error

	GetByID(ctx context.Context, id string) (*User, error)

}

