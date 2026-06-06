package models

// Task represents the Task model.
type Task struct {
	ID string `json:"id" bson:"_id,omitempty"`
	Title string `json:"title" bson:"title"`
	Description string `json:"description" bson:"description"`
	Completed bool `json:"completed" bson:"completed"`
	Priority string `json:"priority" bson:"priority"`
	CreatedAt string `json:"createdAt" bson:"createdAt"`
}
