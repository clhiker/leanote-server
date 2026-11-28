package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	. "github.com/leanote/leanote/app/lea"
	"github.com/revel/revel"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// 数据库连接与公共 DAO
// 使用官方 go.mongodb.org/mongo-driver/v2 驱动, 连接 MongoDB 8.0

// opTimeout 单次数据库操作的超时时间
const opTimeout = 10 * time.Second

// 数据连接
var Client *mongo.Client
var Database *mongo.Database

// 各个表的Collection对象
var Notebooks *mongo.Collection
var Notes *mongo.Collection
var NoteContents *mongo.Collection
var NoteContentHistories *mongo.Collection

var ShareNotes *mongo.Collection
var ShareNotebooks *mongo.Collection
var HasShareNotes *mongo.Collection
var Blogs *mongo.Collection
var Users *mongo.Collection
var Groups *mongo.Collection
var GroupUsers *mongo.Collection

var Tags *mongo.Collection
var NoteTags *mongo.Collection
var TagCounts *mongo.Collection

var UserBlogs *mongo.Collection

var Tokens *mongo.Collection

var Suggestions *mongo.Collection

// Album & file(image)
var Albums *mongo.Collection
var Files *mongo.Collection
var Attachs *mongo.Collection

var NoteImages *mongo.Collection
var Configs *mongo.Collection
var EmailLogs *mongo.Collection

// blog
var BlogLikes *mongo.Collection
var BlogComments *mongo.Collection
var Reports *mongo.Collection
var BlogSingles *mongo.Collection
var Themes *mongo.Collection

// session
var Sessions *mongo.Collection

// ctx 返回一个带超时的 context, 供所有 DAO 操作使用
func ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), opTimeout)
}

// Ctx 导出版本, 供 service 层直接执行原生命令/索引操作
func Ctx() (context.Context, context.CancelFunc) {
	return ctx()
}

// 初始化时连接数据库
func Init(url, dbname string) {
	ok := true
	config := revel.Config
	if url == "" {
		url, ok = config.String("db.url")
		if !ok {
			url, ok = config.String("db.urlEnv")
			if ok {
				Log("get db conf from urlEnv: " + url)
			}
		} else {
			Log("get db conf from db.url: " + url)
		}

		if ok {
			// get dbname from urlEnv
			urls := strings.Split(url, "/")
			dbname = urls[len(urls)-1]

			if strings.Contains(dbname, "?") {
				urls = strings.Split(dbname, "?")
				dbname = urls[0]
			}
		}
	}
	if dbname == "" {
		dbname, _ = config.String("db.dbname")
	}

	// get db config from host, port, username, password
	if !ok {
		host, _ := revel.Config.String("db.host")
		port, _ := revel.Config.String("db.port")
		username, _ := revel.Config.String("db.username")
		password, _ := revel.Config.String("db.password")
		usernameAndPassword := username + ":" + password + "@"
		if username == "" || password == "" {
			usernameAndPassword = ""
		}
		url = "mongodb://" + usernameAndPassword + host + ":" + port + "/" + dbname
	}
	Log(url)

	// [mongodb://][user:pass@]host1[:port1][,host2[:port2],...][/database][?options]
	// mongodb://myuser:mypass@localhost:40001,otherhost:40001/mydb
	var err error
	Client, err = mongo.Connect(options.Client().
		ApplyURI(url).
		// 与 mgo 行为一致: 嵌套文档解码为 bson.M (map[string]interface{}),
		// 默认是 bson.D, 会导致模板取 map 字段失败
		SetBSONOptions(&options.BSONOptions{DefaultDocumentM: true}))
	if err != nil {
		panic(err)
	}

	// 探活, 连接失败立即 panic (与原 mgo.Dial 行为一致, 启动即失败)
	c, cancel := ctx()
	defer cancel()
	if err = Client.Ping(c, nil); err != nil {
		panic(err)
	}

	Database = Client.Database(dbname)

	if err = InitGridFS(); err != nil {
		panic(err)
	}

	// notebook
	Notebooks = Database.Collection("notebooks")

	// notes
	Notes = Database.Collection("notes")

	// noteContents
	NoteContents = Database.Collection("note_contents")
	NoteContentHistories = Database.Collection("note_content_histories")

	// share
	ShareNotes = Database.Collection("share_notes")
	ShareNotebooks = Database.Collection("share_notebooks")
	HasShareNotes = Database.Collection("has_share_notes")

	// user
	Users = Database.Collection("users")
	// group
	Groups = Database.Collection("groups")
	GroupUsers = Database.Collection("group_users")

	// blog
	Blogs = Database.Collection("blogs")

	// tag
	Tags = Database.Collection("tags")
	NoteTags = Database.Collection("note_tags")
	TagCounts = Database.Collection("tag_count")

	// blog
	UserBlogs = Database.Collection("user_blogs")
	BlogSingles = Database.Collection("blog_singles")
	Themes = Database.Collection("themes")

	// find password
	Tokens = Database.Collection("tokens")

	// Suggestion
	Suggestions = Database.Collection("suggestions")

	// Album & file
	Albums = Database.Collection("albums")
	Files = Database.Collection("files")
	Attachs = Database.Collection("attachs")

	NoteImages = Database.Collection("note_images")

	Configs = Database.Collection("configs")
	EmailLogs = Database.Collection("email_logs")

	// 社交
	BlogLikes = Database.Collection("blog_likes")
	BlogComments = Database.Collection("blog_comments")

	// 举报
	Reports = Database.Collection("reports")

	// session
	Sessions = Database.Collection("sessions")
}

func Close() {
	if Client != nil {
		c, cancel := ctx()
		defer cancel()
		Client.Disconnect(c)
	}
}

//----------------------
// ID / 排序 辅助

// MustObjectID 把 24 位 hex 字符串转成 ObjectID, 非法或空返回 NilObjectID
// (复刻 mgo bson.ObjectIdHex 的静默行为, 大量调用方依赖此语义)
func MustObjectID(id string) bson.ObjectID {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return bson.NilObjectID
	}
	return oid
}

// IsValidID 判断字符串是否是合法的 ObjectID hex
func IsValidID(id string) bool {
	_, err := bson.ObjectIDFromHex(id)
	return err == nil
}

// BuildSort 把 mgo 风格的排序字符串 (如 "-UpdatedTime" / "Usn") 转成 bson.D
// "-X" 表示降序, "X" 表示升序
func BuildSort(sortFieldR string) bson.D {
	if sortFieldR == "" {
		return nil
	}
	if strings.HasPrefix(sortFieldR, "-") {
		return bson.D{{Key: sortFieldR[1:], Value: -1}}
	}
	return bson.D{{Key: sortFieldR, Value: 1}}
}

//----------------------
// 公共 DAO

func Insert(collection *mongo.Collection, i interface{}) bool {
	c, cancel := ctx()
	defer cancel()
	_, err := collection.InsertOne(c, i)
	return Err(err)
}

// 适合一条记录全部更新
func Update(collection *mongo.Collection, query interface{}, i interface{}) bool {
	c, cancel := ctx()
	defer cancel()
	// mgo 的 Update 既支持操作符文档 ($set/$inc...), 也支持整文档替换。
	// 官方驱动的 UpdateOne 只接受操作符; 若是整文档则用 ReplaceOne。
	if isUpdateDoc(i) {
		_, err := collection.UpdateOne(c, query, i)
		return Err(err)
	}
	_, err := collection.ReplaceOne(c, query, i)
	return Err(err)
}

// isUpdateDoc 判断参数是否是更新操作符文档 (顶层 key 以 $ 开头)
func isUpdateDoc(i interface{}) bool {
	var d bson.M
	switch v := i.(type) {
	case bson.M:
		d = v
	case map[string]interface{}:
		d = bson.M(v)
	default:
		return false
	}
	for k := range d {
		if strings.HasPrefix(k, "$") {
			return true
		}
		return false
	}
	return false
}

func Upsert(collection *mongo.Collection, query interface{}, i interface{}) bool {
	c, cancel := ctx()
	defer cancel()
	if isUpdateDoc(i) {
		_, err := collection.UpdateOne(c, query, i, options.UpdateOne().SetUpsert(true))
		return Err(err)
	}
	// 整文档 upsert: 用 $set 包装, 保证与 mgo Upsert 行为一致
	_, err := collection.UpdateOne(c, query, bson.M{"$set": i}, options.UpdateOne().SetUpsert(true))
	return Err(err)
}
func UpdateAll(collection *mongo.Collection, query interface{}, i interface{}) bool {
	c, cancel := ctx()
	defer cancel()
	var err error
	if isUpdateDoc(i) {
		_, err = collection.UpdateMany(c, query, i)
	} else {
		_, err = collection.UpdateMany(c, query, bson.M{"$set": i})
	}
	return Err(err)
}
func UpdateByIdAndUserId(collection *mongo.Collection, id, userId string, i interface{}) bool {
	return Update(collection, GetIdAndUserIdQ(id, userId), i)
}

func UpdateByIdAndUserId2(collection *mongo.Collection, id, userId bson.ObjectID, i interface{}) bool {
	return Update(collection, GetIdAndUserIdBsonQ(id, userId), i)
}
func UpdateByIdAndUserIdField(collection *mongo.Collection, id, userId, field string, value interface{}) bool {
	return UpdateByIdAndUserId(collection, id, userId, bson.M{"$set": bson.M{field: value}})
}
func UpdateByIdAndUserIdMap(collection *mongo.Collection, id, userId string, v bson.M) bool {
	return UpdateByIdAndUserId(collection, id, userId, bson.M{"$set": v})
}

func UpdateByIdAndUserIdField2(collection *mongo.Collection, id, userId bson.ObjectID, field string, value interface{}) bool {
	return UpdateByIdAndUserId2(collection, id, userId, bson.M{"$set": bson.M{field: value}})
}
func UpdateByIdAndUserIdMap2(collection *mongo.Collection, id, userId bson.ObjectID, v bson.M) bool {
	return UpdateByIdAndUserId2(collection, id, userId, bson.M{"$set": v})
}

//
func UpdateByQField(collection *mongo.Collection, q interface{}, field string, value interface{}) bool {
	return UpdateAll(collection, q, bson.M{"$set": bson.M{field: value}})
}
func UpdateByQI(collection *mongo.Collection, q interface{}, v interface{}) bool {
	return UpdateAll(collection, q, bson.M{"$set": v})
}

// 查询条件和值
func UpdateByQMap(collection *mongo.Collection, q interface{}, v interface{}) bool {
	return UpdateAll(collection, q, bson.M{"$set": v})
}

//------------------------

// 删除一条
func Delete(collection *mongo.Collection, q interface{}) bool {
	c, cancel := ctx()
	defer cancel()
	_, err := collection.DeleteOne(c, q)
	return Err(err)
}
func DeleteByIdAndUserId(collection *mongo.Collection, id, userId string) bool {
	return Delete(collection, GetIdAndUserIdQ(id, userId))
}
func DeleteByIdAndUserId2(collection *mongo.Collection, id, userId bson.ObjectID) bool {
	return Delete(collection, GetIdAndUserIdBsonQ(id, userId))
}

// 删除所有
func DeleteAllByIdAndUserId(collection *mongo.Collection, id, userId string) bool {
	return DeleteAll(collection, GetIdAndUserIdQ(id, userId))
}
func DeleteAllByIdAndUserId2(collection *mongo.Collection, id, userId bson.ObjectID) bool {
	return DeleteAll(collection, GetIdAndUserIdBsonQ(id, userId))
}

func DeleteAll(collection *mongo.Collection, q interface{}) bool {
	c, cancel := ctx()
	defer cancel()
	_, err := collection.DeleteMany(c, q)
	return Err(err)
}

//-------------------------

func Get(collection *mongo.Collection, id string, i interface{}) {
	Get2(collection, MustObjectID(id), i)
}
func Get2(collection *mongo.Collection, id bson.ObjectID, i interface{}) {
	c, cancel := ctx()
	defer cancel()
	err := collection.FindOne(c, bson.M{"_id": id}).Decode(i)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		fmt.Println(err)
	}
}

func GetByQ(collection *mongo.Collection, q interface{}, i interface{}) {
	c, cancel := ctx()
	defer cancel()
	err := collection.FindOne(c, q).Decode(i)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		fmt.Println(err)
	}
}

// GetByQOneSorted 带排序取一条 (mgo: Find(q).Sort(s).Limit(1).One(&i)), 查不到静默返回零值
func GetByQOneSorted(collection *mongo.Collection, q interface{}, sortFieldR string, i interface{}) {
	c, cancel := ctx()
	defer cancel()
	opts := options.FindOne()
	if sortFieldR != "" {
		opts = opts.SetSort(BuildSort(sortFieldR))
	}
	err := collection.FindOne(c, q, opts).Decode(i)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		fmt.Println(err)
	}
}
func ListByQ(collection *mongo.Collection, q interface{}, i interface{}) {
	All(collection, q, nil, i)
}

func ListByQLimit(collection *mongo.Collection, q interface{}, i interface{}, limit int) {
	All(collection, q, options.Find().SetLimit(int64(limit)), i)
}

// All 通用查询: q 查询条件, opts 可选 FindOptions, i 结果指针
func All(collection *mongo.Collection, q interface{}, opts *options.FindOptionsBuilder, i interface{}) {
	c, cancel := ctx()
	defer cancel()
	var o []options.Lister[options.FindOptions]
	if opts != nil {
		o = append(o, opts)
	}
	cur, err := collection.Find(c, q, o...)
	if err != nil {
		fmt.Println(err)
		return
	}
	if err := cur.All(c, i); err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		fmt.Println(err)
	}
}

// 查询某些字段, q是查询条件, fields是字段名列表
func GetByQWithFields(collection *mongo.Collection, q bson.M, fields []string, i interface{}) {
	selector := make(bson.M, len(fields))
	for _, field := range fields {
		selector[field] = true
	}
	c, cancel := ctx()
	defer cancel()
	err := collection.FindOne(c, q, options.FindOne().SetProjection(selector)).Decode(i)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		fmt.Println(err)
	}
}

// 查询某些字段, q是查询条件, fields是字段名列表
func ListByQWithFields(collection *mongo.Collection, q bson.M, fields []string, i interface{}) {
	selector := make(bson.M, len(fields))
	for _, field := range fields {
		selector[field] = true
	}
	All(collection, q, options.Find().SetProjection(selector), i)
}
func GetByIdAndUserId(collection *mongo.Collection, id, userId string, i interface{}) {
	GetByQ(collection, GetIdAndUserIdQ(id, userId), i)
}
func GetByIdAndUserId2(collection *mongo.Collection, id, userId bson.ObjectID, i interface{}) {
	GetByQ(collection, GetIdAndUserIdBsonQ(id, userId), i)
}

// 按field去重
func Distinct(collection *mongo.Collection, q bson.M, field string, i interface{}) {
	c, cancel := ctx()
	defer cancel()
	err := collection.Distinct(c, field, q).Decode(i)
	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		fmt.Println(err)
	}
}

//----------------------

func Count(collection *mongo.Collection, q interface{}) int {
	c, cancel := ctx()
	defer cancel()
	cnt, err := collection.CountDocuments(c, q)
	if err != nil {
		Err(err)
	}
	return int(cnt)
}

func Has(collection *mongo.Collection, q interface{}) bool {
	if Count(collection, q) > 0 {
		return true
	}
	return false
}

//-----------------

// 得到主键和userId的复合查询条件
func GetIdAndUserIdQ(id, userId string) bson.M {
	return bson.M{"_id": MustObjectID(id), "UserId": MustObjectID(userId)}
}
func GetIdAndUserIdBsonQ(id, userId bson.ObjectID) bson.M {
	return bson.M{"_id": id, "UserId": userId}
}

// DB处理错误
func Err(err error) bool {
	if err != nil {
		fmt.Println(err)
		// 查不到 / 无匹配文档 视为成功
		if errors.Is(err, mongo.ErrNoDocuments) || err.Error() == "not found" {
			return true
		}
		return false
	}
	return true
}
