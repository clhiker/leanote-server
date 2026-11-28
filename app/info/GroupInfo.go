package info

import (
	"go.mongodb.org/mongo-driver/v2/bson"
	"time"
)

// 分组
type Group struct {
	GroupId     bson.ObjectID `bson:"_id"` // 谁的
	UserId      bson.ObjectID `UserId`     // 所有者Id
	Title       string        `Title`      // 标题
	UserCount   int           `UserCount`  // 用户数
	CreatedTime time.Time     `CreatedTime`

	Users []User `Users,omitempty` // 分组下的用户, 不保存, 仅查看
}

// 分组好友
type GroupUser struct {
	GroupUserId bson.ObjectID `bson:"_id"` // 谁的
	GroupId     bson.ObjectID `GroupId`    // 分组
	UserId      bson.ObjectID `UserId`     //  用户
	CreatedTime time.Time     `CreatedTime`
}
