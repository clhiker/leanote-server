package controllers

import (
	"github.com/revel/revel"
	//	"encoding/json"
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"github.com/leanote/leanote/app/info"
	. "github.com/leanote/leanote/app/lea"
	"go.mongodb.org/mongo-driver/v2/bson"
	"github.com/leanote/leanote/app/db"
	"strings"
	"time"
)

// 附件
type Attach struct {
	BaseController
}

// 上传附件
func (c Attach) UploadAttach(noteId string) revel.Result {
	re := c.uploadAttach(noteId)
	return c.RenderJSON(re)
}
func (c Attach) uploadAttach(noteId string) (re info.Re) {
	var fileId = ""
	var resultMsg = "error" // 错误信息
	var Ok = false
	var fileInfo info.Attach

	re = info.NewRe()

	defer func() {
		re.Id = fileId // 只是id, 没有其它信息
		re.Msg = resultMsg
		re.Ok = Ok
		re.Item = fileInfo
	}()

	// 判断是否有权限为笔记添加附件
	if !shareService.HasUpdateNotePerm(noteId, c.GetUserId()) {
		return re
	}

	var data []byte
	c.Params.Bind(&data, "file")

	// file, handel, err := c.Request.FormFile("file")
	// if err != nil {
	// 	return re
	// }
	// defer file.Close()

	// data, err := ioutil.ReadAll(file)
	if data == nil || len(data) == 0 {
		return re
	}
	// > 5M?
	maxFileSize := configService.GetUploadSize("uploadAttachSize")
	if maxFileSize <= 0 {
		maxFileSize = 1000
	}
	if float64(len(data)) > maxFileSize*float64(1024*1024) {
		resultMsg = fmt.Sprintf("The file's size is bigger than %vM", maxFileSize)
		return re
	}

	// 生成上传路径
	newGuid := NewGuid()
	filePath := "files/" + GetRandomFilePath(c.GetUserId(), newGuid) + "/attachs"

	handel := c.Params.Files["file"][0]

	// 生成新的文件名
	filename := handel.Filename
	_, ext := SplitFilename(filename) // .doc
	filename = newGuid + ext
	toPath := filePath + "/" + filename
	// 存入 GridFS
	if err := db.SaveFile(toPath, data); err != nil {
		return re
	}

	// add File to db
	fileType := ""
	if ext != "" {
		fileType = strings.ToLower(ext[1:])
	}
	filesize := int64(len(data))
	fileInfo = info.Attach{Name: filename,
		Title:        handel.Filename,
		NoteId:       db.MustObjectID(noteId),
		UploadUserId: c.GetObjectUserId(),
		Path:         filePath + "/" + filename,
		Type:         fileType,
		Size:         filesize}

	id := bson.NewObjectID()
	fileInfo.AttachId = id
	fileId = id.Hex()
	Ok, resultMsg = attachService.AddAttach(fileInfo, false)
	if resultMsg != "" {
		resultMsg = c.Message(resultMsg)
	}

	fileInfo.Path = "" // 不要返回
	if Ok {
		resultMsg = "success"
	}
	return re
}

// 删除附件
func (c Attach) DeleteAttach(attachId string) revel.Result {
	re := info.NewRe()
	re.Ok, re.Msg = attachService.DeleteAttach(attachId, c.GetUserId())
	return c.RenderJSON(re)
}

// get all attachs by noteId
func (c Attach) GetAttachs(noteId string) revel.Result {
	re := info.NewRe()
	re.Ok = true
	re.List = attachService.ListAttachs(noteId, c.GetUserId())
	return c.RenderJSON(re)
}

// 下载附件
// 权限判断
func (c Attach) Download(attachId string) revel.Result {
	attach := attachService.GetAttach(attachId, c.GetUserId()) // 得到路径
	path := attach.Path
	if path == "" {
		return c.RenderText("")
	}
	rd, size, err := db.ReadFileReader(path)
	if err != nil {
		return c.RenderText("")
	}
	return &revel.BinaryResult{Reader: rd, Name: attach.Title, Length: size, Delivery: revel.Attachment}
}

func (c Attach) DownloadAll(noteId string) revel.Result {
	note := noteService.GetNoteById(noteId)
	if note.NoteId.IsZero() {
		return c.RenderText("")
	}
	// 得到文件列表
	attachs := attachService.ListAttachs(noteId, c.GetUserId())
	if attachs == nil || len(attachs) == 0 {
		return c.RenderText("")
	}

	/*
		dir := revel.BasePath + "/files/tmp"
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			return c.RenderText("")
		}
	*/

	filename := note.Title + ".tar.gz"
	if note.Title == "" {
		filename = "all.tar.gz"
	}

	// 打包到内存 (从 GridFS 读取各附件)
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)

	for _, attach := range attachs {
		data, err := db.ReadStorageFile(attach.Path)
		if err != nil {
			continue // 跳过缺失文件
		}
		h := new(tar.Header)
		h.Name = attach.Title
		h.Size = int64(len(data))
		h.Mode = 0644
		h.ModTime = time.Now()
		if err = tw.WriteHeader(h); err != nil {
			continue
		}
		if _, err = tw.Write(data); err != nil {
			continue
		}
	} // for

	tw.Close()
	gw.Close()
	return &revel.BinaryResult{Reader: bytes.NewReader(buf.Bytes()), Name: filename, Delivery: revel.Attachment}
}
