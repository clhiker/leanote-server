package db

import (
	"bytes"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// storage.go 统一文件存储抽象: 所有用户文件(笔记图片/附件/头像/主题)只存 GridFS,
// 不再落磁盘。filename 使用数据库里存储的相对路径原值(如 files/517/.../xxx.png、
// public/upload/517/.../images/logo/xx.jpg), 因此 DB 字段、前端 URL 全部零改动。

// NormalizeKey 把各种形态的路径归一化成 GridFS 的 filename key
//  - 去掉开头的 "/" 和 revel.BasePath 前缀
//  - 统一分隔符
// 结果形如: files/517/.../images/x.png 或 public/upload/517/.../images/logo/y.jpg
func NormalizeKey(p string) string {
	if p == "" {
		return ""
	}
	p = strings.ReplaceAll(p, "\\", "/")
	// 去掉绝对前缀(只保留从 files/ 或 public/ 或 upload/ 开始的部分)
	if i := strings.Index(p, "files/"); i >= 0 {
		return strings.TrimLeft(p[i:], "/")
	}
	if i := strings.Index(p, "public/"); i >= 0 {
		// public/upload/... 存 key 时保留 public 前缀, 与 DB 里 Path 一致
		return strings.TrimLeft(p[i:], "/")
	}
	if strings.HasPrefix(p, "upload/") {
		// 旧格式 /upload/... , DB 里是 /upload/..., 实际文件在 public/upload/...
		return "public/" + p
	}
	return strings.TrimLeft(p, "/")
}

// SaveFile 保存文件内容到 GridFS (覆盖同名)
func SaveFile(p string, data []byte) error {
	return GridFSPut(NormalizeKey(p), data)
}

// SaveFileStream 从 reader 保存文件到 GridFS
func SaveFileStream(p string, r io.Reader) error {
	return GridFSPutStream(NormalizeKey(p), r)
}

// OpenFile 打开文件返回流式 reader (调用方负责 Close)
func OpenFile(p string) (io.ReadCloser, error) {
	return GridFSOpen(NormalizeKey(p))
}

// ReadStorageFile 读取文件全部内容
func ReadStorageFile(p string) ([]byte, error) {
	return GridFSGet(NormalizeKey(p))
}

// ReadFileReader 读取文件返回 *bytes.Reader (实现 io.ReadSeeker, 便于 revel BinaryResult 计算长度),
// 同时返回文件大小供设置 Content-Length。
func ReadFileReader(p string) (*bytes.Reader, int64, error) {
	data, err := GridFSGet(NormalizeKey(p))
	if err != nil {
		return nil, 0, err
	}
	return bytes.NewReader(data), int64(len(data)), nil
}

// DeleteStorageFile 删除文件
func DeleteStorageFile(p string) {
	GridFSDelete(NormalizeKey(p))
}

// FileExists 文件是否存在
func FileExists(p string) bool {
	return GridFSExists(NormalizeKey(p))
}

// ListStorageDir 列出某目录(dirPath)下的直接文件名(不含子目录), 类似磁盘 ListStorageDir。
// dirPath 如 public/upload/{d3}/{uid}/themes/{tid}
func ListStorageDir(dirPath string) ([]string, error) {
	prefix := NormalizeKey(dirPath)
	if prefix != "" && !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}
	keys, err := GridFSListByPrefix(prefix)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(keys))
	for _, k := range keys {
		rest := strings.TrimPrefix(k, prefix)
		if rest == "" || strings.Contains(rest, "/") {
			continue // 只要直接子文件, 不含更深层级
		}
		names = append(names, rest)
	}
	return names, nil
}

// PathBase 取文件名
func PathBase(p string) string {
	return path.Base(strings.ReplaceAll(p, "\\", "/"))
}

// SyncDirToStorage 把磁盘目录 dir 下的所有文件递归存入 GridFS。
// keyPrefix 是 GridFS 中的路径前缀(如 public/upload/xxx/themes/{tid})。
// 用于主题新建/导入后把磁盘临时产物持久化到数据库。
func SyncDirToStorage(dir, keyPrefix string) error {
	keyPrefix = strings.Trim(keyPrefix, "/")
	return filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		rel, e := filepath.Rel(dir, p)
		if e != nil {
			return nil
		}
		rel = strings.ReplaceAll(rel, "\\", "/")
		data, e := os.ReadFile(p)
		if e != nil {
			return nil
		}
		return SaveFile(keyPrefix+"/"+rel, data)
	})
}
