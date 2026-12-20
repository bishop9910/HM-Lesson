package service

import (
	"errors"
	"strings"

	"github.com/bishop9910/hm-lesson/backend/internal/biz"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
)

func uploadError(ctx khttp.Context, err error) error {
	if errors.Is(err, biz.ErrInvalidUpload) {
		return fail(ctx, 400, "INVALID_UPLOAD", "附件路径、格式、大小或内容无效，请重新上传")
	}
	return fail(ctx, 503, "UPLOAD_UNAVAILABLE", "暂时无法校验附件，请稍后重试")
}

func (s *Server) IssueUpload(ctx khttp.Context) error {
	var req struct {
		Purpose  string `json:"purpose"`
		Ext      string `json:"ext"`
		Guardian bool   `json:"guardian"`
	}
	if err := ctx.Bind(&req); err != nil {
		return uploadError(ctx, biz.ErrInvalidUpload)
	}
	var actor string
	if req.Guardian {
		id, err := s.requireGuardian(ctx)
		if err != nil {
			return err
		}
		if req.Purpose != "submissions" {
			return uploadError(ctx, biz.ErrInvalidUpload)
		}
		actor = id
	} else {
		staff, err := s.requireStaff(ctx, false)
		if err != nil {
			return err
		}
		actor = staff.ID
	}
	key, err := s.Uploads.Issue(actor, req.Purpose, strings.ToLower(req.Ext))
	if err != nil {
		return uploadError(ctx, err)
	}
	return ctx.JSON(200, map[string]string{"cloud_path": key})
}

func (s *Server) checkFiles(ctx khttp.Context, actor, purpose string, ids, original []string) error {
	known := make(map[string]bool, len(original))
	for _, id := range original {
		known[id] = true
	}
	var added []string
	for _, id := range ids {
		if !known[id] {
			added = append(added, id)
			known[id] = true
		}
	}
	if err := s.Uploads.Check(ctx, actor, purpose, added); err != nil {
		return uploadError(ctx, err)
	}
	return nil
}
