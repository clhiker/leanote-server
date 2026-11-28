package api

import (
	"bytes"
	"github.com/revel/revel"
	//	"encoding/json"
	//	. "github.com/leanote/leanote/app/lea"
	//	"go.mongodb.org/mongo-driver/v2/bson"
	//	"github.com/leanote/leanote/app/lea/netutil"
	//	"github.com/leanote/leanote/app/info"
	//	"io/ioutil"
	"github.com/leanote/leanote/app/db"
	//	"strconv"
	"archive/tar"
	"compress/gzip"
	"time"
)

// 文件操作, 图片, 头像上传, 输出

type ApiFile struct {
	ApiBaseContrller
}

/*
// 协作时复制图片到owner
func (c ApiFile) CopyImage(userId, fileId, toUserId string) revel.Result {
	re := info.NewRe()

	re.Ok, re.Id = fileService.CopyImage(userId, fileId, toUserId)

	return c.RenderJSON(re)
}

// get all images by userId with page
func (c ApiFile) GetImages(albumId, key string, page int) revel.Result {
	imagesPage := fileService.ListImagesWithPage(c.getUserId(), albumId, key, page, 12)
	re := info.NewRe()
	re.Ok = true
	re.Item = imagesPage
	return c.RenderJSON(re)
}

func (c ApiFile) UpdateImageTitle(fileId, title string) revel.Result {
	re := info.NewRe()
	re.Ok = fileService.UpdateImageTitle(c.getUserId(), fileId, title)
	return c.RenderJSON(re)
}

func (c ApiFile) DeleteImage(fileId string) revel.Result {
	re := info.NewRe()
	re.Ok, re.Msg = fileService.DeleteImage(c.getUserId(), fileId)
	return c.RenderJSON(re)
}

*/

//-----------

// 输出image
// [OK]
func (c ApiFile) GetImage(fileId string) revel.Result {
	path := fileService.GetFile(c.getUserId(), fileId) // 得到路径
	if path == "" {
		return c.RenderText("")
	}
	rd, size, err := db.ReadFileReader(path)
	if err != nil {
		return c.RenderText("")
	}
	return &revel.BinaryResult{Reader: rd, Name: db.PathBase(path), Length: size, Delivery: revel.Inline}
}

// 下载附件
// [OK]
func (c ApiFile) GetAttach(fileId string) revel.Result {
	attach := attachService.GetAttach(fileId, c.getUserId()) // 得到路径
	path := attach.Path
	if path == "" {
		return c.RenderText("No Such File")
	}
	rd, size, err := db.ReadFileReader(path)
	if err != nil {
		return c.RenderText("No Such File")
	}
	return &revel.BinaryResult{Reader: rd, Name: attach.Title, Length: size, Delivery: revel.Attachment}
}

// 下载所有附件
// [OK]
func (c ApiFile) GetAllAttachs(noteId string) revel.Result {
	note := noteService.GetNoteById(noteId)
	if note.NoteId.IsZero() {
		return c.RenderText("")
	}
	// 得到文件列表
	attachs := attachService.ListAttachs(noteId, c.getUserId())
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

