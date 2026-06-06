package models

// Post represents the Post model.
type Post struct {
	ID string `json:"id" bson:"_id,omitempty"`
	Title string `json:"title" bson:"title"`
	Content string `json:"content" bson:"content"`
	Published bool `json:"published" bson:"published"`
	AuthorId string `json:"authorId" bson:"authorId"`
}
