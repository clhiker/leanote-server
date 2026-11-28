package controllers

import (
	"os"
	"path"
	"strings"

	"github.com/revel/revel"
	"github.com/leanote/leanote/app/db"
)

// StaticFS 从 GridFS 提供用户上传的静态文件(头像、博客logo、自定义主题资源等)。
// 独立于 File 控制器, 不挂登录拦截, 因为头像/主题资源需公开访问。
type StaticFS struct {
	*revel.Controller
}

// ServeUpload 处理 /upload/* 和 /public/upload/*
// GridFS 没有时(如默认主题/内置静态文件)回退磁盘 public/upload。
func (c StaticFS) ServeUpload(filepath string) revel.Result {
	// 防路径穿越
	clean := path.Clean("/" + strings.ReplaceAll(filepath, "\\", "/"))
	if strings.Contains(clean, "..") {
		return c.NotFound("")
	}
	filepath = strings.TrimPrefix(clean, "/")

	key := "public/upload/" + filepath
	rd, size, err := db.ReadFileReader(key)
	if err != nil {
		// 回退磁盘
		base := path.Join(revel.BasePath, "public", "upload")
		fn := path.Join(base, filepath)
		if !strings.HasPrefix(fn, base) {
			return c.NotFound("")
		}
		if _, statErr := os.Stat(fn); statErr == nil {
			f, ferr := os.Open(fn)
			if ferr == nil {
				return c.RenderFile(f, revel.Inline)
			}
		}
		return c.NotFound("")
	}
	return &revel.BinaryResult{Reader: rd, Name: db.PathBase(filepath), Length: size, Delivery: revel.Inline}
}
