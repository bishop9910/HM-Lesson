package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"

	"github.com/bishop9910/hm-lesson/backend/internal/biz"
)

type scheduleRepo struct {
	db *gorm.DB
}

func NewScheduleRepo(db *gorm.DB) biz.ScheduleRepo { return &scheduleRepo{db: db} }

type scheduleRow struct {
	ID              string
	StudentID       string
	StudentName     string
	Grade           string
	Course          string
	CourseMode      string
	TeacherID       sql.NullString
	TeacherName     sql.NullString
	Date            time.Time `gorm:"column:schedule_date"`
	StartTime       string
	EndTime         string
	Room            string
	Color           string
	Attendance      string
	Rating          string
	Note            string
	Photos          sql.NullString
	Homework        sql.NullString
	ExtraAttendance sql.NullString
	RemainingHours  float64
	LessonLedgerID  sql.NullString
	ConsumedAt      sql.NullTime
	CreatedBy       string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

const scheduleSelect = `
SELECT cs.id, cs.student_id, s.name AS student_name, s.grade, cs.course,
       COALESCE(ct.mode, 'one_on_one') AS course_mode,
       cs.teacher_id, st.name AS teacher_name,
       cs.schedule_date, cs.start_time, cs.end_time, cs.room, cs.color,
       cs.attendance, cs.rating, cs.note, cs.photos, cs.homework, cs.extra_attendance,
       (SELECT COALESCE(SUM(la.balance_hours),0) FROM lesson_accounts la
         WHERE la.student_id = cs.student_id AND la.status = 'active') AS remaining_hours,
       cs.lesson_ledger_id, cs.consumed_at,
       cs.created_by, cs.created_at, cs.updated_at
FROM course_schedules cs
JOIN students s ON s.id = cs.student_id
LEFT JOIN staff st ON st.id = cs.teacher_id
LEFT JOIN course_types ct ON ct.name = cs.course`

func (r *scheduleRepo) List(ctx context.Context, f biz.ScheduleFilter) ([]biz.Schedule, error) {
	q := scheduleSelect + ` WHERE cs.status = 'active' AND cs.schedule_date BETWEEN ? AND ?`
	args := []any{f.From, f.To}
	if f.TeacherID != "" {
		q += ` AND cs.teacher_id = ?`
		args = append(args, f.TeacherID)
	}
	if f.StudentID != "" {
		q += ` AND cs.student_id = ?`
		args = append(args, f.StudentID)
	}
	if f.Course != "" {
		q += ` AND cs.course = ?`
		args = append(args, f.Course)
	}
	if f.Group != "" {
		q += ` AND s.group_code = ?`
		args = append(args, f.Group)
	}
	q += ` ORDER BY cs.schedule_date ASC, cs.start_time ASC LIMIT 500`
	var rows []scheduleRow
	if err := r.db.WithContext(ctx).Raw(q, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]biz.Schedule, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toBiz())
	}
	return out, nil
}

func (r *scheduleRepo) Get(ctx context.Context, id string) (*biz.Schedule, error) {
	var rows []scheduleRow
	err := r.db.WithContext(ctx).Raw(scheduleSelect+` WHERE cs.id = ?`, id).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, biz.ErrScheduleNotFound
	}
	s := rows[0].toBiz()
	return &s, nil
}

func (r *scheduleRepo) CreateMany(ctx context.Context, items []*biz.Schedule) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, s := range items {
			photos, _ := json.Marshal(s.Photos)
			homework, _ := json.Marshal(s.Homework)
			extra, _ := json.Marshal(s.ExtraAttendance)
			var teacherID any
			if s.TeacherID != "" {
				teacherID = s.TeacherID
			}
			if err := tx.Exec(`
INSERT INTO course_schedules
 (id, student_id, course, teacher_id, schedule_date, start_time, end_time, room, color,
  attendance, rating, note, photos, homework, extra_attendance, status, created_by)
VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,'active',?)`,
				s.ID, s.StudentID, s.Course, teacherID, s.Date, s.StartTime, s.EndTime, s.Room, s.Color,
				s.Attendance, s.Rating, s.Note, string(photos), string(homework), string(extra), s.CreatedBy).Error; err != nil {
				return err
			}
			if err := checkScheduleSlot(tx, s.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

// HasConflict 判断同一学员，或同一老师在同一时段是否已有冲突课。
// 班课允许同一老师、同一课程名在同一时段给多名学员上课。
func (r *scheduleRepo) HasConflict(ctx context.Context, excludeID, studentID, teacherID, date, start, end, course string, classMode bool) (bool, error) {
	// 标准重叠判定：已有课开始 < 新课后结束，且已有课结束 > 新课开始。
	q := `SELECT COUNT(*) FROM course_schedules cs
LEFT JOIN course_types ct ON ct.name = cs.course
WHERE cs.status = 'active' AND cs.schedule_date = ? AND cs.start_time < ? AND cs.end_time > ? AND (cs.student_id = ?`
	args := []any{date, end, start, studentID}
	allowedClass := 0
	if classMode {
		allowedClass = 1
	}
	if teacherID != "" {
		q += ` OR (cs.teacher_id = ? AND NOT (? = 1 AND COALESCE(ct.mode,'') = 'class' AND cs.course = ? AND cs.start_time=? AND cs.end_time=?))`
		args = append(args, teacherID, allowedClass, course, start, end)
	}
	q += `)`
	if excludeID != "" {
		q += ` AND cs.id <> ?`
		args = append(args, excludeID)
	}
	var count int
	if err := r.db.WithContext(ctx).Raw(q, args...).Scan(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// 调用方在同一事务内写点名。锁定排课后再锁账户，重复请求复用原流水。
func consumeSchedule(tx *gorm.DB, scheduleID, operatorID string) error {
	var studentID string
	var ledgerID sql.NullString
	row := tx.Raw(`SELECT student_id, lesson_ledger_id FROM course_schedules WHERE id = ? FOR UPDATE`, scheduleID).Row()
	if err := row.Scan(&studentID, &ledgerID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return biz.ErrScheduleNotFound
		}
		return err
	}
	if ledgerID.Valid && ledgerID.String != "" {
		return nil
	}
	if err := tx.Exec(`INSERT IGNORE INTO lesson_accounts (student_id, purchased_hours, used_hours, balance_hours, status)
			VALUES (?, 0, 0, 0, 'active')`, studentID).Error; err != nil {
		return mapFKError(err)
	}
	var purchased, used, balance float64
	var status string
	var validUntil sql.NullTime
	if err := tx.Raw(`SELECT purchased_hours, used_hours, balance_hours, status, valid_until
			FROM lesson_accounts WHERE student_id = ? FOR UPDATE`, studentID).Row().
		Scan(&purchased, &used, &balance, &status, &validUntil); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return biz.ErrLessonAccountNotFound
		}
		return err
	}
	if err := checkOtherCharge(tx, studentID, scheduleID, false); err != nil {
		return err
	}
	if !biz.CanConsumeHours(status, balance, 1, validUntil.Time, time.Now()) {
		return nil
	}
	newLedgerID := biz.NewID()
	balanceAfter := math.Round((balance-1)*100) / 100
	if err := notifyLowBalance(tx, studentID, balance, balanceAfter); err != nil {
		return err
	}
	newStatus := biz.LessonActive
	if balanceAfter <= 0 {
		newStatus = biz.LessonExhausted
	}
	now := time.Now().UTC()
	if err := tx.Exec(`INSERT INTO lesson_ledger
			(id, student_id, type, delta_hours, balance_after, ref_type, ref_id, reason, operator_id, occurred_at)
			VALUES (?, ?, ?, ?, ?, 'schedule', ?, ?, ?, ?)`,
		newLedgerID, studentID, biz.LedgerConsume, -1.0, balanceAfter, scheduleID,
		"排课点名消课", operatorID, now).Error; err != nil {
		return err
	}
	if err := tx.Exec(`UPDATE lesson_accounts SET used_hours = ?, balance_hours = ?, status = ?, updated_at = NOW(3)
			WHERE student_id = ?`, math.Round((used+1)*100)/100, balanceAfter, newStatus, studentID).Error; err != nil {
		return err
	}
	if err := tx.Exec(`UPDATE course_schedules
			SET attendance = 'present', lesson_ledger_id = ?, consumed_at = NOW(3) WHERE id = ?`,
		newLedgerID, scheduleID).Error; err != nil {
		return err
	}
	return nil
}

func (r *scheduleRepo) Update(ctx context.Context, id string, in biz.UpdateScheduleInput) error {
	if id == "" {
		return biz.ErrScheduleNotFound
	}
	sets := make([]string, 0, 14)
	args := make([]any, 0, 15)
	add := func(expr string, v any) {
		sets = append(sets, expr)
		args = append(args, v)
	}
	if in.Course != nil {
		add("course = ?", *in.Course)
	}
	if in.TeacherID != nil {
		if *in.TeacherID == "" {
			add("teacher_id = NULL", nil)
			args = args[:len(args)-1]
		} else {
			add("teacher_id = ?", *in.TeacherID)
		}
	}
	if in.Date != nil {
		add("schedule_date = ?", *in.Date)
	}
	if in.StartTime != nil {
		add("start_time = ?", *in.StartTime)
	}
	if in.EndTime != nil {
		add("end_time = ?", *in.EndTime)
	}
	if in.Room != nil {
		add("room = ?", strings.TrimSpace(*in.Room))
	}
	if in.Color != nil {
		add("color = ?", *in.Color)
	}
	if in.Attendance != nil {
		add("attendance = ?", *in.Attendance)
	}
	if in.Rating != nil {
		add("rating = ?", *in.Rating)
	}
	if in.Note != nil {
		add("note = ?", *in.Note)
	}
	if in.Photos != nil {
		b, _ := json.Marshal(*in.Photos)
		add("photos = ?", string(b))
	}
	if in.Homework != nil {
		b, _ := json.Marshal(*in.Homework)
		add("homework = ?", string(b))
	}
	if in.ExtraAttendance != nil {
		b, _ := json.Marshal(*in.ExtraAttendance)
		add("extra_attendance = ?", string(b))
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id)
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var before struct {
			StudentID string
			Course    string
			Date      time.Time
			StartTime string
			EndTime   string
			TeacherID string
			Room      string
			Rating    sql.NullString
			Note      sql.NullString
		}
		if err := tx.Raw(`SELECT student_id, course, schedule_date AS date, start_time,end_time,COALESCE(teacher_id,'') AS teacher_id,room,rating, note
			FROM course_schedules WHERE id = ? FOR UPDATE`, id).Scan(&before).Error; err != nil {
			return err
		}
		if before.StudentID == "" {
			return biz.ErrScheduleNotFound
		}
		res := tx.Exec(`UPDATE course_schedules SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...)
		if res.Error != nil {
			return res.Error
		}
		if (in.Course != nil && *in.Course != before.Course) || (in.Date != nil && *in.Date != before.Date.Format("2006-01-02")) ||
			(in.StartTime != nil && *in.StartTime != before.StartTime[:5]) || (in.EndTime != nil && *in.EndTime != before.EndTime[:5]) ||
			(in.TeacherID != nil && *in.TeacherID != before.TeacherID) || (in.Room != nil && *in.Room != before.Room) {
			if err := alertGuardians(tx, before.StudentID, "schedule_change", "课程安排已调整", before.Course+" · 请查看最新课表", "schedule", id); err != nil {
				return err
			}
			if err := checkScheduleSlot(tx, id); err != nil {
				return err
			}
		}
		if in.ConsumeBy != "" {
			if err := consumeSchedule(tx, id, in.ConsumeBy); err != nil {
				return err
			}
		}
		// 课堂表现（评分/评语）发生变化时，给绑定家长写站内反馈；点名、照片等更新不打扰家长。
		rating := before.Rating.String
		if in.Rating != nil {
			rating = strings.TrimSpace(*in.Rating)
		}
		note := before.Note.String
		if in.Note != nil {
			note = strings.TrimSpace(*in.Note)
		}
		ratingChanged := in.Rating != nil && rating != before.Rating.String
		noteChanged := in.Note != nil && note != before.Note.String
		if (ratingChanged || noteChanged) && (rating != "" || note != "") {
			body := fmt.Sprintf("%s %s %s", before.Course, before.Date.Format("01-02"), before.StartTime)
			if label := classroomRatingLabel(rating); label != "" {
				body += " · " + label
			}
			if note != "" {
				body += " · " + note
			}
			if len([]rune(body)) > 500 {
				body = string([]rune(body)[:500])
			}
			if err := tx.Exec(`
INSERT INTO notifications (id,guardian_id,student_id,kind,title,body,ref_type,ref_id,created_at)
SELECT UUID(),sg.guardian_id,?,?,?,?,'schedule',?,NOW(3)
FROM student_guardians sg
JOIN guardians g ON g.id=sg.guardian_id
WHERE sg.student_id=? AND g.status='active'`,
				before.StudentID, "classroom", "课堂表现反馈", body, id, before.StudentID).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func classroomRatingLabel(rating string) string {
	switch rating {
	case "excellent":
		return "表现优秀"
	case "good":
		return "表现良好"
	case "improve":
		return "需要提升"
	default:
		return ""
	}
}

func (r *scheduleRepo) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var student, body string
		err := tx.Raw(`SELECT student_id,CONCAT(course,' · ',schedule_date,' ',start_time) FROM course_schedules WHERE id=? FOR UPDATE`, id).Row().Scan(&student, &body)
		if errors.Is(err, sql.ErrNoRows) {
			return biz.ErrScheduleNotFound
		}
		if err != nil {
			return err
		}
		if err := alertGuardians(tx, student, "schedule_cancel", "课程已取消", body, "lesson", student); err != nil {
			return err
		}
		return tx.Exec("DELETE FROM course_schedules WHERE id=?", id).Error
	})
}

func (r *scheduleRepo) ListTeachers(ctx context.Context) ([]biz.ScheduleTeacher, error) {
	var rows []struct {
		ID   string
		Name string
	}
	err := r.db.WithContext(ctx).Raw(`
SELECT id, name FROM staff
WHERE status = 'active' AND hidden = 0 AND deleted_at IS NULL
ORDER BY name ASC`).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]biz.ScheduleTeacher, 0, len(rows))
	for _, row := range rows {
		out = append(out, biz.ScheduleTeacher{ID: row.ID, Name: row.Name})
	}
	return out, nil
}

type courseTypeRow struct {
	ID        string
	Name      string
	Mode      string
	SortOrder int
	CreatedBy sql.NullString
	CreatedAt time.Time
}

func (row courseTypeRow) toBiz() biz.CourseType {
	createdBy := ""
	if row.CreatedBy.Valid {
		createdBy = row.CreatedBy.String
	}
	return biz.CourseType{
		ID: row.ID, Name: row.Name, Mode: row.Mode, SortOrder: row.SortOrder,
		CreatedBy: createdBy, CreatedAt: row.CreatedAt,
	}
}

func (r *scheduleRepo) StudentGrade(ctx context.Context, studentID string) (string, error) {
	var grade string
	err := r.db.WithContext(ctx).Raw(`SELECT grade FROM students WHERE id = ? LIMIT 1`, studentID).Scan(&grade).Error
	if err != nil {
		return "", err
	}
	if grade == "" {
		return "", biz.ErrStudentNotFound
	}
	return grade, nil
}

func (r *scheduleRepo) ListCourseTypes(ctx context.Context) ([]biz.CourseType, error) {
	var rows []courseTypeRow
	err := r.db.WithContext(ctx).Raw(`
SELECT id, name, mode, sort_order, created_by, created_at
FROM course_types
ORDER BY sort_order ASC, name ASC`).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]biz.CourseType, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toBiz())
	}
	return out, nil
}

func (r *scheduleRepo) GetCourseType(ctx context.Context, id string) (*biz.CourseType, error) {
	var rows []courseTypeRow
	err := r.db.WithContext(ctx).Raw(`
SELECT id, name, mode, sort_order, created_by, created_at
FROM course_types WHERE id = ?`, id).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, biz.ErrCourseTypeNotFound
	}
	item := rows[0].toBiz()
	return &item, nil
}

func (r *scheduleRepo) CourseTypeByName(ctx context.Context, name string) (*biz.CourseType, error) {
	var rows []courseTypeRow
	err := r.db.WithContext(ctx).Raw(`
SELECT id, name, mode, sort_order, created_by, created_at
FROM course_types WHERE name = ?`, name).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, biz.ErrCourseTypeNotFound
	}
	item := rows[0].toBiz()
	return &item, nil
}

func (r *scheduleRepo) CreateCourseType(ctx context.Context, item *biz.CourseType) error {
	var sortOrder int
	if err := r.db.WithContext(ctx).Raw(`SELECT COALESCE(MAX(sort_order), 0) + 1 FROM course_types`).Scan(&sortOrder).Error; err != nil {
		return err
	}
	var createdBy any
	if item.CreatedBy != "" {
		createdBy = item.CreatedBy
	}
	mode := item.Mode
	if mode == "" {
		mode = biz.CourseModeOneOnOne
	}
	err := r.db.WithContext(ctx).Exec(`
INSERT INTO course_types (id, name, mode, sort_order, created_by)
VALUES (?, ?, ?, ?, ?)`, item.ID, item.Name, mode, sortOrder, createdBy).Error
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return biz.ErrCourseTypeExists
		}
		return mapFKError(err)
	}
	item.SortOrder = sortOrder
	return nil
}

func (r *scheduleRepo) DeleteCourseType(ctx context.Context, id string) error {
	res := r.db.WithContext(ctx).Exec(`DELETE FROM course_types WHERE id = ?`, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return biz.ErrCourseTypeNotFound
	}
	return nil
}

func (row scheduleRow) toBiz() biz.Schedule {
	start := row.StartTime
	if len(start) >= 5 {
		start = start[:5]
	}
	end := row.EndTime
	if len(end) >= 5 {
		end = end[:5]
	}
	teacherID := ""
	if row.TeacherID.Valid {
		teacherID = row.TeacherID.String
	}
	teacherName := ""
	if row.TeacherName.Valid {
		teacherName = row.TeacherName.String
	}
	photos := decodeStrings(row.Photos)
	homework := make([]biz.ScheduleHomework, 0)
	if row.Homework.Valid && row.Homework.String != "" {
		_ = json.Unmarshal([]byte(row.Homework.String), &homework)
	}
	extra := make([]biz.ExtraAttendance, 0)
	if row.ExtraAttendance.Valid && row.ExtraAttendance.String != "" {
		_ = json.Unmarshal([]byte(row.ExtraAttendance.String), &extra)
	}
	ledgerID := ""
	if row.LessonLedgerID.Valid {
		ledgerID = row.LessonLedgerID.String
	}
	var consumedAt *time.Time
	if row.ConsumedAt.Valid {
		t := row.ConsumedAt.Time
		consumedAt = &t
	}
	return biz.Schedule{
		ID: row.ID, StudentID: row.StudentID, StudentName: row.StudentName, Grade: row.Grade,
		Course: row.Course, CourseMode: row.CourseMode, TeacherID: teacherID, TeacherName: teacherName,
		Date: row.Date.Format("2006-01-02"), StartTime: start, EndTime: end,
		Room: row.Room, Color: row.Color, Attendance: row.Attendance, Rating: row.Rating,
		Note: row.Note, Photos: photos, Homework: homework, ExtraAttendance: extra,
		RemainingHours: row.RemainingHours, LessonLedgerID: ledgerID, ConsumedAt: consumedAt,
		CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func decodeStrings(v sql.NullString) []string {
	out := make([]string, 0)
	if v.Valid && v.String != "" && v.String != "null" {
		_ = json.Unmarshal([]byte(v.String), &out)
	}
	return out
}
