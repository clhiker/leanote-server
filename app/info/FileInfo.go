package info

import (
	"go.mongodb.org/mongo-driver/v2/bson"
	"time"
)

type File struct {
	FileId         bson.ObjectID `bson:"_id,omitempty"` //
	UserId         bson.ObjectID `bson:"UserId"`
	AlbumId        bson.ObjectID `bson:"AlbumId"`
	Name           string        `Name`  // file name
	Title          string        `Title` // file name or user defined for search
	Size           int64         `Size`  // file size (byte)
	Type           string        `Type`  // file type, "" = image, "doc" = word
	Path           string        `Path`  // the file path
	IsDefaultAlbum bool          `IsDefaultAlbum`
	CreatedTime    time.Time     `CreatedTime`

	FromFileId bson.ObjectID `bson:"FromFileId,omitempty"` // copy from fileId, for collaboration
}
