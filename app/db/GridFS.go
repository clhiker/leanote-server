package db

import (
	"bytes"
	"context"
	"io"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// GridFS 文件存储: 把原本落磁盘的文件(笔记图片/附件/头像/主题)存进 MongoDB,
// 做到"只需数据库 + 源码即可迁移"。filename 直接使用数据库里的原 Path 值,
// 因此前端 URL、DB 字段、模板全部零改动。

// GridFSBucket GridFS 桶(懒初始化)
var GridFSBucket *mongo.GridFSBucket

// gridfsOpTimeout 文件读写可能较大, 单独给较长超时
const gridfsOpTimeout = 60 * time.Second

// InitGridFS 初始化 GridFS 桶(在 Init 之后调用)
func InitGridFS() error {
	if Database == nil {
		return errNoDatabase
	}
	GridFSBucket = Database.GridFSBucket()
	return nil
}

type gridfsErr string

func (e gridfsErr) Error() string { return string(e) }

const errNoDatabase gridfsErr = "db: Database not initialized"

func gridfsCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), gridfsOpTimeout)
}

// GridFSPut 把数据写入 GridFS, filename 用原 Path 值(相同 filename 覆盖旧版本)
func GridFSPut(filename string, data []byte) error {
	c, cancel := gridfsCtx()
	defer cancel()
	// 先删同名旧文件, 保证"覆盖"语义(主题文件可能被修改)
	_ = gridfsDeleteAllByName(c, filename)
	_, err := GridFSBucket.UploadFromStream(c, filename, bytes.NewReader(data), nil)
	return err
}

// GridFSPutStream 从 reader 写入 GridFS
func GridFSPutStream(filename string, r io.Reader) error {
	c, cancel := gridfsCtx()
	defer cancel()
	_ = gridfsDeleteAllByName(c, filename)
	_, err := GridFSBucket.UploadFromStream(c, filename, r, nil)
	return err
}

// GridFSGet 读取 GridFS 文件全部内容
func GridFSGet(filename string) ([]byte, error) {
	c, cancel := gridfsCtx()
	defer cancel()
	ds, err := GridFSBucket.OpenDownloadStreamByName(c, filename)
	if err != nil {
		return nil, err
	}
	defer ds.Close()
	return io.ReadAll(ds)
}

// GridFSOpen 打开 GridFS 文件返回可流式读取的 reader (调用方负责 Close)。
// 用于直接把文件内容流式写回 HTTP 响应, 避免大文件全量读入内存。
func GridFSOpen(filename string) (io.ReadCloser, error) {
	c, cancel := gridfsCtx()
	defer cancel()
	ds, err := GridFSBucket.OpenDownloadStreamByName(c, filename)
	if err != nil {
		return nil, err
	}
	return ds, nil
}

// GridFSExists 判断 GridFS 中是否存在该 filename
func GridFSExists(filename string) bool {
	c, cancel := gridfsCtx()
	defer cancel()
	ds, err := GridFSBucket.OpenDownloadStreamByName(c, filename)
	if err != nil {
		return false
	}
	ds.Close()
	return true
}

// GridFSDelete 删除 GridFS 中该 filename 的所有版本
func GridFSDelete(filename string) {
	c, cancel := gridfsCtx()
	defer cancel()
	_ = gridfsDeleteAllByName(c, filename)
}

// GridFSListByPrefix 按 filename 前缀列出文件(用于列主题目录)
func GridFSListByPrefix(prefix string) ([]string, error) {
	c, cancel := gridfsCtx()
	defer cancel()
	filter := bson.M{"filename": bson.M{"$regex": "^" + regexp.QuoteMeta(prefix)}}
	cur, err := GridFSBucket.Find(c, filter, options.GridFSFind().SetSort(bson.D{{Key: "filename", Value: 1}}))
	if err != nil {
		return nil, err
	}
	var files []struct {
		Filename string `bson:"filename"`
	}
	if err := cur.All(c, &files); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(files))
	for _, f := range files {
		names = append(names, f.Filename)
	}
	return names, nil
}

func gridfsDeleteAllByName(c context.Context, filename string) error {
	cur, err := GridFSBucket.Find(c, bson.M{"filename": filename})
	if err != nil {
		return err
	}
	var files []struct {
		ID interface{} `bson:"_id"`
	}
	if err := cur.All(c, &files); err != nil {
		return err
	}
	for _, f := range files {
		if err := GridFSBucket.Delete(c, f.ID); err != nil {
			return err
		}
	}
	return nil
}
