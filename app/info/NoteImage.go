package info

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

// 笔记内部图片
type NoteImage struct {
	NoteImageId bson.ObjectID `bson:"_id,omitempty"` // 必须要设置bson:"_id" 不然mgo不会认为是主键
	NoteId      bson.ObjectID `bson:"NoteId"`        // 笔记
	ImageId     bson.ObjectID `bson:"ImageId"`       // 图片fileId
}
