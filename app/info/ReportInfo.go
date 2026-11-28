package info

import (
	"go.mongodb.org/mongo-driver/v2/bson"
	"time"
)

// 举报
type Report struct {
	ReportId bson.ObjectID `bson:"_id"`
	NoteId   bson.ObjectID `NoteId`

	UserId bson.ObjectID `UserId` // UserId回复ToUserId
	Reason string        `Reason` // 评论内容

	CommentId bson.ObjectID `CommendId,omitempty` // 对某条评论进行回复

	CreatedTime time.Time `CreatedTime`
}
