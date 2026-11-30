package service

import (
	khttp "github.com/go-kratos/kratos/v3/transport/http"

	"github.com/bishop9910/hm-lesson/backend/internal/biz"
)

type staffNotificationDTO struct {
	ID        string `json:"id"`
	StudentID string `json:"student_id,omitempty"`
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	RefType   string `json:"ref_type"`
	RefID     string `json:"ref_id"`
	Read      bool   `json:"read"`
	CreatedAt string `json:"created_at"`
}

func toStaffNotificationDTO(n biz.StaffNotification) staffNotificationDTO {
	return staffNotificationDTO{
		ID:        n.ID,
		StudentID: n.StudentID,
		Kind:      n.Kind,
		Title:     n.Title,
		Body:      n.Body,
		RefType:   n.RefType,
		RefID:     n.RefID,
		Read:      n.ReadAt != nil,
		CreatedAt: fmtUTC(n.CreatedAt),
	}
}

// ListStaffNotifications 教师站内提醒列表。
func (s *Server) ListStaffNotifications(ctx khttp.Context) error {
	staff, err := s.requireStaff(ctx, false)
	if err != nil {
		return err
	}
	items, err := s.staffNotices.List(ctx, staff.ID, 20)
	if err != nil {
		return err
	}
	out := make([]staffNotificationDTO, 0, len(items))
	for _, n := range items {
		out = append(out, toStaffNotificationDTO(n))
	}
	return ctx.Result(200, map[string]any{"items": out})
}

// StaffNotificationUnread 未读数。
func (s *Server) StaffNotificationUnread(ctx khttp.Context) error {
	staff, err := s.requireStaff(ctx, false)
	if err != nil {
		return err
	}
	count, err := s.staffNotices.UnreadCount(ctx, staff.ID)
	if err != nil {
		return err
	}
	return ctx.Result(200, map[string]any{"unread": count})
}

// ReadStaffNotification 标记单条已读。
func (s *Server) ReadStaffNotification(ctx khttp.Context) error {
	staff, err := s.requireStaff(ctx, false)
	if err != nil {
		return err
	}
	if err := s.staffNotices.Read(ctx, staff.ID, ctx.Vars().Get("id")); err != nil {
		return err
	}
	return ctx.Result(200, map[string]any{"ok": true})
}

// ReadAllStaffNotifications 全部已读。
func (s *Server) ReadAllStaffNotifications(ctx khttp.Context) error {
	staff, err := s.requireStaff(ctx, false)
	if err != nil {
		return err
	}
	if err := s.staffNotices.ReadAll(ctx, staff.ID); err != nil {
		return err
	}
	return ctx.Result(200, map[string]any{"ok": true})
}
