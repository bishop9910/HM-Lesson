package biz

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"path"
	"strings"
	"time"
)

var ErrInvalidUpload = errors.New("invalid upload")
var ErrUploadUnavailable = errors.New("upload unavailable")

type ObjectReader interface {
	ReadObject(context.Context, string, int64) ([]byte, error)
}

type Uploads struct {
	prefix string
	secret []byte
	reader ObjectReader
}

func NewUploads(prefix, secret string, reader ObjectReader) *Uploads {
	return &Uploads{strings.TrimSuffix(prefix, "/") + "/", []byte(secret), reader}
}

func (u *Uploads) ready() bool {
	return u != nil && u.reader != nil && strings.HasPrefix(u.prefix, "cloud://") && len(u.prefix) > len("cloud://") && len(u.secret) >= 16
}

func (u *Uploads) signature(actor, purpose, name string) string {
	h := hmac.New(sha256.New, u.secret)
	h.Write([]byte("hm-upload-v1\x00" + actor + "\x00" + purpose + "\x00" + name))
	return hex.EncodeToString(h.Sum(nil))
}

func uploadLimit(purpose, ext string) int64 {
	if purpose != "materials" && purpose != "submissions" {
		return 0
	}
	switch ext {
	case "jpg", "jpeg", "png":
		return 10 << 20
	case "pdf", "doc", "xls", "ppt", "zip", "docx", "xlsx", "pptx":
		if purpose == "materials" {
			return 20 << 20
		}
	}
	return 0
}

func (u *Uploads) Issue(actor, purpose, ext string) (string, error) {
	if !u.ready() {
		return "", ErrUploadUnavailable
	}
	if actor == "" || uploadLimit(purpose, ext) == 0 {
		return "", ErrInvalidUpload
	}
	name := NewID() + "." + ext
	return "hm/" + purpose + "/" + u.signature(actor, purpose, name) + "/" + name, nil
}

// Check reads the actual objects. File metadata sent by the app is untrusted.
func (u *Uploads) Check(ctx context.Context, actor, purpose string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	if !u.ready() {
		return ErrUploadUnavailable
	}
	if len(ids) > 9 || actor == "" {
		return ErrInvalidUpload
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for _, id := range ids {
		bucket, _, _ := strings.Cut(strings.TrimPrefix(id, "cloud://"), "/")
		if !strings.HasPrefix(bucket, strings.TrimSuffix(strings.TrimPrefix(u.prefix, "cloud://"), "/")+".") {
			return ErrInvalidUpload
		}
		root := "cloud://" + bucket + "/hm/" + purpose + "/"
		if !strings.HasPrefix(id, root) {
			return ErrInvalidUpload
		}
		sig, name, ok := strings.Cut(strings.TrimPrefix(id, root), "/")
		if !ok || !hmac.Equal([]byte(sig), []byte(u.signature(actor, purpose, name))) {
			return ErrInvalidUpload
		}
		ext := strings.TrimPrefix(path.Ext(name), ".")
		limit := uploadLimit(purpose, ext)
		if limit == 0 {
			return ErrInvalidUpload
		}
		content, err := u.reader.ReadObject(ctx, id, limit)
		if err != nil {
			return err
		}
		if int64(len(content)) > limit || !validContent(ext, content) {
			return ErrInvalidUpload
		}
	}
	return nil
}

func validContent(ext string, b []byte) bool {
	mime := http.DetectContentType(b)
	switch ext {
	case "jpg", "jpeg", "png":
		if ext == "jpg" {
			ext = "jpeg"
		}
		if mime != "image/"+ext {
			return false
		}
		config, format, err := image.DecodeConfig(bytes.NewReader(b))
		if err != nil || format != ext || config.Width <= 0 || config.Height <= 0 || config.Width > 20000000/config.Height {
			return false
		}
		_, _, err = image.Decode(bytes.NewReader(b))
		return err == nil
	case "pdf":
		return mime == "application/pdf" && bytes.Contains(b[max(0, len(b)-1024):], []byte("%%EOF"))
	case "doc", "xls", "ppt":
		// Legacy Office uses the shared OLE container.
		return len(b) >= 512 && bytes.HasPrefix(b, []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1})
	case "zip", "docx", "xlsx", "pptx":
		if mime != "application/zip" {
			return false
		}
		z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if err != nil || len(z.File) == 0 || len(z.File) > 4096 {
			return false
		}
		required := map[string]string{"docx": "word/document.xml", "xlsx": "xl/workbook.xml", "pptx": "ppt/presentation.xml"}[ext]
		var types, main bool
		var total uint64
		for _, f := range z.File {
			if !path.IsAbs(f.Name) && !strings.Contains(f.Name, "\\") && !strings.HasPrefix(path.Clean(f.Name)+"/", "../") && f.UncompressedSize64 <= 100<<20 {
				total += f.UncompressedSize64
			} else {
				return false
			}
			if total > 100<<20 {
				return false
			}
			types = types || f.Name == "[Content_Types].xml"
			main = main || f.Name == required
		}
		return ext == "zip" || (types && main)
	}
	return false
}
