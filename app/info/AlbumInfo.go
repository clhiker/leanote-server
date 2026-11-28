package info

import (
	"go.mongodb.org/mongo-driver/v2/bson"
	"time"
)

type Album struct {
	AlbumId     bson.ObjectID `bson:"_id,omitempty"` //
	UserId      bson.ObjectID `bson:"UserId"`
	Name        string        `Name` // album name
	Type        int           `Type` // type, the default is image: 0
	Seq         int           `Seq`
	CreatedTime time.Time     `CreatedTime`
}
