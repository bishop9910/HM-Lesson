package data

import (
	"context"

	"github.com/bishop9910/hm-lesson/backend/internal/biz"
	"gorm.io/gorm"
)

// staffNotificationRepo 教师站内提醒。
type staffNotificationRepo struct {
	db *gorm.DB
}

// NewStaffNotificationRepo 构造。
func NewStaffNotificationRepo(db *gorm.DB) biz.StaffNotificationRepo {
	return &staffNotificationRepo{db: db}
}

func (r *staffNotificationRepo) CreateStaffNotification(ctx context.Context, n *biz.StaffNotification) error {
	student := any(nil)
	if n.StudentID != "" {
		student = n.StudentID
	}
	return r.db.WithContext(ctx).Exec(`
INSERT INTO staff_notifications (id,staff_id,student_id,kind,title,body,ref_type,ref_id,created_at)
VALUES (?,?,?,?,?,?,?,?,NOW(3))`,
		n.ID, n.StaffID, student, n.Kind, n.Title, n.Body, n.RefType, n.RefID).Error
}

func (r *staffNotificationRepo) ListStaffNotifications(ctx context.Context, staffID string, limit int) ([]biz.StaffNotification, error) {
	rows, err := r.db.WithContext(ctx).Raw(`
SELECT id,staff_id,COALESCE(student_id,''),kind,title,body,ref_type,ref_id,read_at,created_at
FROM staff_notifications WHERE staff_id=? ORDER BY created_at DESC LIMIT ?`, staffID, limit).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]biz.StaffNotification, 0)
	for rows.Next() {
		var n biz.StaffNotification
		if err := rows.Scan(&n.ID, &n.StaffID, &n.StudentID, &n.Kind, &n.Title, &n.Body, &n.RefType, &n.RefID, &n.ReadAt, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r *staffNotificationRepo) CountUnreadStaffNotifications(ctx context.Context, staffID string) (int, error) {
	var count int
	err := r.db.WithContext(ctx).Raw(
		"SELECT COUNT(*) FROM staff_notifications WHERE staff_id=? AND read_at IS NULL", staffID).Scan(&count).Error
	return count, err
}

func (r *staffNotificationRepo) MarkStaffNotificationRead(ctx context.Context, staffID, id string) error {
	return r.db.WithContext(ctx).Exec(
		"UPDATE staff_notifications SET read_at=NOW(3) WHERE id=? AND staff_id=? AND read_at IS NULL", id, staffID).Error
}

func (r *staffNotificationRepo) MarkAllStaffNotificationsRead(ctx context.Context, staffID string) error {
	return r.db.WithContext(ctx).Exec(
		"UPDATE staff_notifications SET read_at=NOW(3) WHERE staff_id=? AND read_at IS NULL", staffID).Error
}
