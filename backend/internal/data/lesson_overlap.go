package data

import (
	"database/sql"
	"time"

	"github.com/bishop9910/hm-lesson/backend/internal/biz"
	"gorm.io/gorm"
)

// All writers lock the same resources before the first consistent read.
// Slots are UTC, schedule_date/start_time/end_time are China wall time.
func lockLesson(tx *gorm.DB, student, teacher string) error {
	var id string
	if err := tx.Raw("SELECT id FROM students WHERE id=? FOR UPDATE", student).Row().Scan(&id); err != nil {
		return err
	}
	if teacher != "" {
		return lockStaff(tx, teacher)
	}
	return nil
}

func checkBookingSlot(tx *gorm.DB, student, slot string) error {
	var teacher string
	var start, end time.Time
	if err := tx.Raw("SELECT staff_id,start_at,end_at FROM slots WHERE id=? FOR UPDATE", slot).Row().Scan(&teacher, &start, &end); err != nil {
		return err
	}
	if err := lockLesson(tx, student, teacher); err != nil {
		return err
	}
	var n int
	err := tx.Raw(`SELECT COUNT(*) FROM course_schedules
 WHERE status='active' AND (student_id=? OR teacher_id=?)
 AND TIMESTAMP(schedule_date,start_time)<DATE_ADD(?,INTERVAL 8 HOUR)
 AND TIMESTAMP(schedule_date,end_time)>DATE_ADD(?,INTERVAL 8 HOUR)`, student, teacher, end, start).Row().Scan(&n)
	if err != nil {
		return err
	}
	if n > 0 {
		return biz.ErrScheduleConflict
	}
	return nil
}

// Recheck after the write, before commit, including moves and recurring lessons.
func checkScheduleSlot(tx *gorm.DB, id string) error {
	var student, course, date, start, end string
	var teacher sql.NullString
	if err := tx.Raw(`SELECT student_id,teacher_id,course,DATE_FORMAT(schedule_date,'%Y-%m-%d'),start_time,end_time
 FROM course_schedules WHERE id=? FOR UPDATE`, id).Row().Scan(&student, &teacher, &course, &date, &start, &end); err != nil {
		return err
	}
	if err := lockLesson(tx, student, teacher.String); err != nil {
		return err
	}
	var n int
	if err := tx.Raw(`SELECT COUNT(*) FROM bookings b JOIN slots s ON s.id=b.slot_id
 WHERE b.active_flag=1 AND (b.student_id=? OR s.staff_id=?)
 AND s.start_at<DATE_SUB(TIMESTAMP(?,?),INTERVAL 8 HOUR)
 AND s.end_at>DATE_SUB(TIMESTAMP(?,?),INTERVAL 8 HOUR)`, student, teacher, date, end, date, start).Row().Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return biz.ErrScheduleConflict
	}
	var mode string
	if err := tx.Raw("SELECT COALESCE(MAX(mode),'one_on_one') FROM course_types WHERE name=?", course).Row().Scan(&mode); err != nil {
		return err
	}
	repo := &scheduleRepo{db: tx}
	conflict, err := repo.HasConflict(tx.Statement.Context, id, student, teacher.String, date, start, end, course, mode == "class")
	if err != nil {
		return err
	}
	if conflict {
		return biz.ErrScheduleConflict
	}
	if mode == "class" && teacher.Valid {
		err = tx.Raw(`SELECT COUNT(*) FROM course_schedules cs JOIN students a ON a.id=cs.student_id JOIN students b ON b.id=?
 WHERE cs.status='active' AND cs.teacher_id=? AND cs.course=? AND cs.schedule_date=? AND cs.start_time=? AND cs.end_time=?
 AND a.grade<>'' AND b.grade<>'' AND a.grade<>b.grade`, student, teacher, course, date, start, end).Row().Scan(&n)
		if err != nil {
			return err
		}
		if n > 0 {
			return biz.ErrScheduleGradeMismatch
		}
	}
	return nil
}

// The account lock serializes the two charging paths for the student.
func checkOtherCharge(tx *gorm.DB, student, id string, booking bool) error {
	q := `SELECT COUNT(*) FROM course_schedules c JOIN bookings b ON b.student_id=c.student_id
 JOIN slots s ON s.id=b.slot_id WHERE c.student_id=?
 AND TIMESTAMP(c.schedule_date,c.start_time)<DATE_ADD(s.end_at,INTERVAL 8 HOUR)
 AND TIMESTAMP(c.schedule_date,c.end_time)>DATE_ADD(s.start_at,INTERVAL 8 HOUR)`
	if booking {
		q += " AND b.id=? AND c.lesson_ledger_id IS NOT NULL"
	} else {
		q += " AND c.id=? AND b.lesson_ledger_id IS NOT NULL"
	}
	var n int
	if err := tx.Raw(q+" FOR UPDATE", student, id).Row().Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return biz.ErrLessonAlreadyCharged
	}
	return nil
}
