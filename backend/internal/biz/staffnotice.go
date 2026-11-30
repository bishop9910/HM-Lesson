package biz

import (
	"context"
	"strings"
	"time"
)

// StaffNotification 是教师端站内提醒（学员提交、预约申请等）。
type StaffNotification struct {
	ID        string
	StaffID   string
	StudentID string
	Kind      string
	Title     string
	Body      string
	RefType   string
	RefID     string
	ReadAt    *time.Time
	CreatedAt time.Time
}

// StaffNotificationRepo 教师提醒的读写。
type StaffNotificationRepo interface {
	CreateStaffNotification(ctx context.Context, n *StaffNotification) error
	ListStaffNotifications(ctx context.Context, staffID string, limit int) ([]StaffNotification, error)
	CountUnreadStaffNotifications(ctx context.Context, staffID string) (int, error)
	MarkStaffNotificationRead(ctx context.Context, staffID, id string) error
	MarkAllStaffNotificationsRead(ctx context.Context, staffID string) error
}

// StaffNotificationUsecase 教师提醒用例。
type StaffNotificationUsecase struct {
	repo StaffNotificationRepo
}

// NewStaffNotificationUsecase 构造。
func NewStaffNotificationUsecase(repo StaffNotificationRepo) *StaffNotificationUsecase {
	return &StaffNotificationUsecase{repo: repo}
}

// List 返回教师最近的站内提醒。
func (uc *StaffNotificationUsecase) List(ctx context.Context, staffID string, limit int) ([]StaffNotification, error) {
	staffID = strings.TrimSpace(staffID)
	if staffID == "" {
		return nil, ErrInvalidNotice
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	return uc.repo.ListStaffNotifications(ctx, staffID, limit)
}

// UnreadCount 未读数量。
func (uc *StaffNotificationUsecase) UnreadCount(ctx context.Context, staffID string) (int, error) {
	staffID = strings.TrimSpace(staffID)
	if staffID == "" {
		return 0, ErrInvalidNotice
	}
	return uc.repo.CountUnreadStaffNotifications(ctx, staffID)
}

// Read 标记单条已读。
func (uc *StaffNotificationUsecase) Read(ctx context.Context, staffID, id string) error {
	if strings.TrimSpace(staffID) == "" || strings.TrimSpace(id) == "" {
		return ErrInvalidNotice
	}
	return uc.repo.MarkStaffNotificationRead(ctx, staffID, id)
}

// ReadAll 全部已读。
func (uc *StaffNotificationUsecase) ReadAll(ctx context.Context, staffID string) error {
	if strings.TrimSpace(staffID) == "" {
		return ErrInvalidNotice
	}
	return uc.repo.MarkAllStaffNotificationsRead(ctx, staffID)
}
