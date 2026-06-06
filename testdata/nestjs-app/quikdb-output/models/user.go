package models

// User represents the User model.
type User struct {
	ID string `json:"id" bson:"_id,omitempty"`
	Email string `json:"email" bson:"email"`
	Name string `json:"name" bson:"name"`
	Age int64 `json:"age" bson:"age"`
	Active bool `json:"active" bson:"active"`
	CreatedAt string `json:"createdAt" bson:"createdAt"`
}
