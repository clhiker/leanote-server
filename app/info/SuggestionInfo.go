package info

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

// 建议
type Suggestion struct {
	Id         bson.ObjectID `bson:"_id"`
	UserId     bson.ObjectID `UserId`
	Addr       string        `Addr`
	Suggestion string        `Suggestion`
}
