package data

import (
	"context"
	"fmt"
	"github.com/bishop9910/hm-lesson/backend/internal/biz"
	"gorm.io/gorm"
	"time"
)

func alertGuardians(tx *gorm.DB, student, kind, title, body, ref, id string) error {
	return tx.Exec(`INSERT INTO notifications(id,guardian_id,student_id,kind,title,body,ref_type,ref_id,created_at)
 SELECT UUID(),sg.guardian_id,sg.student_id,?,?,?,?,?,NOW(3) FROM student_guardians sg
 JOIN guardians g ON g.id=sg.guardian_id AND g.status='active' WHERE sg.student_id=?`,
		kind, title, body, ref, id, student).Error
}

func notifyLowBalance(tx *gorm.DB, student string, before, after float64) error {
	if before <= biz.LowBalanceThreshold || after > biz.LowBalanceThreshold {
		return nil
	}
	return alertGuardians(tx, student, "low_balance", "课时余额提醒", fmt.Sprintf("当前剩余 %.2f 课时", after), "lesson", student)
}

func NotifyExpiring(ctx context.Context, db *gorm.DB) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var ids []string
		if err := tx.Raw(`SELECT student_id FROM lesson_accounts WHERE valid_until BETWEEN UTC_DATE() AND DATE_ADD(UTC_DATE(),INTERVAL 7 DAY) ORDER BY student_id FOR UPDATE`).Scan(&ids).Error; err != nil {
			return err
		}
		if len(ids) == 0 {
			return nil
		}
		return tx.Exec(`INSERT INTO notifications(id,guardian_id,student_id,kind,title,body,ref_type,ref_id,created_at)
 SELECT UUID(),g.id,a.student_id,'lesson_expiry','课时到期提醒',CONCAT('课时有效期至 ',a.valid_until),'lesson',a.student_id,NOW(3)
 FROM lesson_accounts a JOIN student_guardians sg ON sg.student_id=a.student_id JOIN guardians g ON g.id=sg.guardian_id AND g.status='active'
 LEFT JOIN notifications n ON n.guardian_id=g.id AND n.student_id=a.student_id AND n.kind='lesson_expiry' AND n.body=CONCAT('课时有效期至 ',a.valid_until)
 WHERE a.student_id IN ? AND n.id IS NULL`, ids).Error
	})
}
