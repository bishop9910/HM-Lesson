package data

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/bishop9910/hm-lesson/backend/internal/biz"
)

type crmRepo struct {
	db *gorm.DB
}

func NewCRMRepo(db *gorm.DB) biz.CRMRepo { return &crmRepo{db: db} }

type studentRow struct {
	ID             string
	Name           string
	Grade          string
	School         string
	GroupCode      string
	Status         string
	Tags           []byte
	CourseTags     string
	NextFollowUpAt sql.NullTime
	Note           string
	CreatedBy      string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (r studentRow) toBiz() biz.Student {
	s := biz.Student{
		ID: r.ID, Name: r.Name, Grade: r.Grade, School: r.School,
		GroupCode: r.GroupCode, Status: r.Status, Note: r.Note,
		CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
		Tags: []string{}, CourseTags: []string{},
	}
	if len(r.Tags) > 0 {
		_ = json.Unmarshal(r.Tags, &s.Tags)
	}
	if r.CourseTags != "" {
		for _, v := range strings.Split(r.CourseTags, ",") {
			if v = strings.TrimSpace(v); v != "" {
				s.CourseTags = append(s.CourseTags, v)
			}
		}
	}
	if r.NextFollowUpAt.Valid {
		t := r.NextFollowUpAt.Time
		s.NextFollowUpAt = &t
	}
	return s
}

const studentColumns = "id,name,grade,school,group_code,status,tags,next_follow_up_at,note,created_by,created_at,updated_at"

// courseTagSelect 把课程标签聚合进列表/详情（MySQL 5.7 用相关子查询，避免 N+1）。
const courseTagSelect = "(SELECT COALESCE(GROUP_CONCAT(st.value ORDER BY st.value SEPARATOR ','), '') FROM student_tags st WHERE st.student_id = students.id AND st.dimension = 'course') AS course_tags"

func (r *crmRepo) ListStudents(ctx context.Context, f biz.StudentFilter) ([]biz.Student, int, error) {
	where := []string{"archived_at IS NULL"}
	args := []any{}
	if f.Group != "" {
		where = append(where, "group_code = ?")
		args = append(args, f.Group)
	}
	if len(f.Groups) > 0 {
		where = append(where, "group_code IN (?)")
		args = append(args, f.Groups)
	}
	if len(f.Grades) > 0 {
		where = append(where, "grade IN (?)")
		args = append(args, f.Grades)
	}
	if len(f.Courses) > 0 {
		where = append(where, "EXISTS (SELECT 1 FROM student_tags st WHERE st.student_id = students.id AND st.dimension = 'course' AND st.value IN (?))")
		args = append(args, f.Courses)
	}
	if f.Status != "" {
		where = append(where, "status = ?")
		args = append(args, f.Status)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		like := "%" + q + "%"
		where = append(where, "(name LIKE ? OR school LIKE ? OR note LIKE ?)")
		args = append(args, like, like, like)
	}
	cond := strings.Join(where, " AND ")
	var total int64
	if err := r.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM students WHERE "+cond, args...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (f.Page - 1) * f.PageSize
	var rows []studentRow
	err := r.db.WithContext(ctx).
		Raw("SELECT "+studentColumns+","+courseTagSelect+" FROM students WHERE "+cond+" ORDER BY created_at DESC LIMIT ? OFFSET ?", append(args, f.PageSize, offset)...).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	out := make([]biz.Student, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toBiz())
	}
	return out, int(total), nil
}

func (r *crmRepo) GetStudent(ctx context.Context, id string) (*biz.Student, error) {
	var row studentRow
	err := r.db.WithContext(ctx).Raw("SELECT "+studentColumns+","+courseTagSelect+" FROM students WHERE id = ?", id).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == "" {
		return nil, biz.ErrStudentNotFound
	}
	s := row.toBiz()
	return &s, nil
}

func (r *crmRepo) CreateStudent(ctx context.Context, s *biz.Student) (*biz.Student, error) {
	tags, _ := json.Marshal(s.Tags)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(
			`INSERT INTO students (id,name,grade,school,group_code,status,tags,next_follow_up_at,note,created_by)
			 VALUES (?,?,?,?,?,?,?,?,?,?)`,
			s.ID, s.Name, s.Grade, s.School, s.GroupCode, s.Status, string(tags), s.NextFollowUpAt, s.Note, s.CreatedBy,
		).Error; err != nil {
			return err
		}
		return insertStudentCourses(ctx, tx, s.ID, s.CourseTags)
	})
	if err != nil {
		return nil, err
	}
	return r.GetStudent(ctx, s.ID)
}

func insertStudentCourses(ctx context.Context, tx *gorm.DB, studentID string, courses []string) error {
	for _, c := range courses {
		if err := tx.WithContext(ctx).Exec(
			`INSERT INTO student_tags (id, student_id, dimension, value, created_at) VALUES (?,?,?,?,NOW(3))`,
			biz.NewID(), studentID, "course", c,
		).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *crmRepo) UpdateStudent(ctx context.Context, id string, in biz.UpdateStudentInput) (*biz.Student, error) {
	updates := map[string]any{}
	if in.Name != nil {
		updates["name"] = *in.Name
	}
	if in.Grade != nil {
		updates["grade"] = *in.Grade
	}
	if in.School != nil {
		updates["school"] = *in.School
	}
	if in.GroupCode != nil {
		updates["group_code"] = *in.GroupCode
	}
	if in.Status != nil {
		updates["status"] = *in.Status
	}
	if in.Tags != nil {
		b, _ := json.Marshal(*in.Tags)
		updates["tags"] = string(b)
	}
	if in.ClearNextFollowUp {
		updates["next_follow_up_at"] = nil
	} else if in.NextFollowUpAt != nil {
		updates["next_follow_up_at"] = *in.NextFollowUpAt
	}
	if in.Note != nil {
		updates["note"] = strings.TrimSpace(*in.Note)
	}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(updates) > 0 {
			res := tx.Table("students").Where("id = ? AND archived_at IS NULL", id).Updates(updates)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return biz.ErrStudentNotFound
			}
		}
		if in.CourseTags != nil {
			if err := tx.Exec("DELETE FROM student_tags WHERE student_id = ? AND dimension = 'course'", id).Error; err != nil {
				return err
			}
			if err := insertStudentCourses(ctx, tx, id, *in.CourseTags); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if in.Status != nil {
		// 学员结课/流失后，家长若已没有任何在读学员，账号转为 disabled，进入 owner 的待清理列表。
		if err := r.syncGuardianStatus(ctx, id); err != nil {
			return nil, err
		}
	}
	return r.GetStudent(ctx, id)
}

// StudentDeleteStats 统计删除学员会连带清理的数据；不存在时返回 ErrStudentNotFound。
func (r *crmRepo) StudentDeleteStats(ctx context.Context, studentID string) (biz.StudentDeleteStats, error) {
	var out biz.StudentDeleteStats
	var exists int64
	if err := r.db.WithContext(ctx).
		Raw("SELECT COUNT(*) FROM students WHERE id = ?", studentID).
		Scan(&exists).Error; err != nil {
		return out, err
	}
	if exists == 0 {
		return out, biz.ErrStudentNotFound
	}
	var row struct {
		TaskAssignments int
		Bookings        int
		LessonLedger    int
		Guardians       int
	}
	err := r.db.WithContext(ctx).Raw(
		`SELECT
		   (SELECT COUNT(*) FROM task_assignments WHERE student_id = ?) AS task_assignments,
		   (SELECT COUNT(*) FROM bookings WHERE student_id = ?) AS bookings,
		   (SELECT COUNT(*) FROM lesson_ledger WHERE student_id = ?) AS lesson_ledger,
		   (SELECT COUNT(*) FROM student_guardians WHERE student_id = ?) AS guardians`,
		studentID, studentID, studentID, studentID).Scan(&row).Error
	if err != nil {
		return out, err
	}
	out.TaskAssignments = row.TaskAssignments
	out.Bookings = row.Bookings
	out.LessonLedger = row.LessonLedger
	out.Guardians = row.Guardians
	return out, nil
}

// DeleteStudent 物理删除学员及其业务数据，并让相关家长回到“未绑定”状态。
// 课时流水在调用方确认后才执行到这里；删除顺序按外键依赖从叶子到根。
func (r *crmRepo) DeleteStudent(ctx context.Context, studentID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var exists int64
		if err := tx.Raw("SELECT COUNT(*) FROM students WHERE id = ?", studentID).Scan(&exists).Error; err != nil {
			return err
		}
		if exists == 0 {
			return biz.ErrStudentNotFound
		}
		var guardianIDs []string
		if err := tx.Raw("SELECT guardian_id FROM student_guardians WHERE student_id = ?", studentID).
			Scan(&guardianIDs).Error; err != nil {
			return err
		}
		del := []struct {
			query string
			args  []any
		}{
			{"DELETE FROM submissions WHERE assignment_id IN (SELECT id FROM task_assignments WHERE student_id = ?)", []any{studentID}},
			{"DELETE FROM recording_submissions WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM recording_services WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM student_observations WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM student_tags WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM course_schedules WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM material_download_logs WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM notifications WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM task_assignments WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM bookings WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM lesson_ledger WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM lesson_accounts WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM binding_codes WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM follow_ups WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM class_members WHERE student_id = ?", []any{studentID}},
			{"DELETE FROM student_guardians WHERE student_id = ?", []any{studentID}},
		}
		for _, item := range del {
			if err := tx.Exec(item.query, item.args...).Error; err != nil {
				return err
			}
		}
		if err := tx.Exec("DELETE FROM students WHERE id = ?", studentID).Error; err != nil {
			return err
		}
		// 绑定关系已删除：家长若能登录但已无在读学员，置为 disabled（未绑定可清理）。
		for _, guardianID := range guardianIDs {
			if err := tx.Exec(
				`UPDATE guardians g SET g.status='disabled', g.updated_at=NOW(3)
				  WHERE g.id = ? AND g.status = 'active'
				    AND NOT EXISTS (
				      SELECT 1 FROM student_guardians sg JOIN students s ON s.id = sg.student_id
				       WHERE sg.guardian_id = g.id AND s.archived_at IS NULL AND s.status = 'active'
				    )`, guardianID).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// syncGuardianStatus 在学员状态变化后同步家长账号：
// 学员恢复在读 → 绑定家长恢复 active；没有在读学员的家长置为 disabled。
func (r *crmRepo) syncGuardianStatus(ctx context.Context, studentID string) error {
	var active int64
	if err := r.db.WithContext(ctx).Raw(
		"SELECT COUNT(*) FROM students WHERE id = ? AND archived_at IS NULL AND status = 'active'", studentID).
		Scan(&active).Error; err != nil {
		return err
	}
	if active > 0 {
		// 结课归档/流失后重新调回在读：把因“无在读学员”被停用的家长恢复，避免账号成为死号。
		return r.db.WithContext(ctx).Exec(
			`UPDATE guardians g SET g.status='active', g.updated_at=NOW(3)
			  WHERE g.status='disabled'
			    AND EXISTS (
			      SELECT 1 FROM student_guardians sg2 JOIN students s2 ON s2.id = sg2.student_id
			       WHERE sg2.guardian_id = g.id AND sg2.student_id = ?
			         AND s2.archived_at IS NULL AND s2.status='active'
			    )`, studentID).Error
	}
	return r.db.WithContext(ctx).Exec(
		`UPDATE guardians g SET g.status='disabled', g.updated_at=NOW(3)
		  WHERE g.status='active'
		    AND EXISTS (SELECT 1 FROM student_guardians sg WHERE sg.guardian_id = g.id AND sg.student_id = ?)
		    AND NOT EXISTS (
		      SELECT 1 FROM student_guardians sg2 JOIN students s2 ON s2.id = sg2.student_id
		       WHERE sg2.guardian_id = g.id AND s2.archived_at IS NULL AND s2.status='active'
		    )`, studentID).Error
}

type followUpRow struct {
	ID           string
	StudentID    string
	Method       string
	Content      string
	Concern      string
	NextAction   string
	NextFollowUp sql.NullTime
	CreatedBy    string
	CreatedAt    time.Time
}

func (r *crmRepo) AddFollowUp(ctx context.Context, f *biz.FollowUp) (*biz.FollowUp, error) {
	err := r.db.WithContext(ctx).Exec(
		`INSERT INTO follow_ups (id,student_id,method,content,concern,next_action,next_follow_up_at,created_by)
		 VALUES (?,?,?,?,?,?,?,?)`,
		f.ID, f.StudentID, f.Method, f.Content, f.Concern, f.NextAction, f.NextFollowUp, f.CreatedBy,
	).Error
	if err != nil {
		return nil, err
	}
	if f.NextFollowUp != nil {
		_ = r.db.WithContext(ctx).Table("students").Where("id = ?", f.StudentID).
			Update("next_follow_up_at", *f.NextFollowUp).Error
	}
	return f, nil
}

func (r *crmRepo) ListFollowUps(ctx context.Context, studentID string, limit int) ([]biz.FollowUp, error) {
	var rows []followUpRow
	err := r.db.WithContext(ctx).
		Raw(`SELECT id,student_id,method,content,concern,next_action,next_follow_up_at,created_by,created_at
		     FROM follow_ups WHERE student_id = ? ORDER BY created_at DESC LIMIT ?`, studentID, limit).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]biz.FollowUp, 0, len(rows))
	for _, row := range rows {
		f := biz.FollowUp{
			ID: row.ID, StudentID: row.StudentID, Method: row.Method, Content: row.Content,
			Concern: row.Concern, NextAction: row.NextAction, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt,
		}
		if row.NextFollowUp.Valid {
			t := row.NextFollowUp.Time
			f.NextFollowUp = &t
		}
		out = append(out, f)
	}
	return out, nil
}

func (r *crmRepo) ListPendingGuardians(ctx context.Context) ([]biz.GuardianRequest, error) {
	var rows []struct {
		ID        string
		Phone     string
		Name      string
		Status    string
		CreatedAt time.Time
	}
	err := r.db.WithContext(ctx).
		Raw(`SELECT g.id,g.phone,g.name,g.status,g.created_at
		     FROM guardians g
		     WHERE g.status = 'pending'
		        OR (g.status = 'active' AND NOT EXISTS (
		              SELECT 1 FROM student_guardians sg WHERE sg.guardian_id = g.id
		            ))
		     ORDER BY g.created_at ASC`).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]biz.GuardianRequest, 0, len(rows))
	for _, row := range rows {
		out = append(out, biz.GuardianRequest{ID: row.ID, Phone: row.Phone, Name: row.Name, Status: row.Status, CreatedAt: row.CreatedAt})
	}
	return out, nil
}

func (r *crmRepo) ApproveGuardian(ctx context.Context, guardianID, studentID, actorID, passwordHash string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Raw("SELECT COUNT(*) FROM students WHERE id = ? AND archived_at IS NULL", studentID).Scan(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return biz.ErrStudentNotFound
		}
		res := tx.Exec(
			`UPDATE guardians SET status='active', approved_by=?, approved_at=NOW(3), bound_at=NOW(3), rejected_reason=NULL,
			        password_hash=CASE WHEN ? = '' THEN password_hash ELSE ? END
			 WHERE id=?
			   AND (status='pending' OR (status='active' AND NOT EXISTS (
			         SELECT 1 FROM student_guardians sg WHERE sg.guardian_id = guardians.id
			       )))`, actorID, passwordHash, passwordHash, guardianID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return biz.ErrGuardianNotFound
		}
		return tx.Exec(
			`INSERT IGNORE INTO student_guardians (id,student_id,guardian_id,relation,is_primary)
			 VALUES (?,?,?,'parent',0)`, biz.NewID(), studentID, guardianID).Error
	})
}

func (r *crmRepo) RejectGuardian(ctx context.Context, guardianID, reason, actorID string) error {
	res := r.db.WithContext(ctx).Exec(
		`UPDATE guardians SET status='rejected', rejected_reason=?, approved_by=?, approved_at=NOW(3)
		 WHERE id=?
		   AND (status='pending' OR (status='active' AND NOT EXISTS (
		         SELECT 1 FROM student_guardians sg WHERE sg.guardian_id = guardians.id
		       )))`, reason, actorID, guardianID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return biz.ErrGuardianNotFound
	}
	return nil
}

func randomCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func (r *crmRepo) CreateBindingCode(ctx context.Context, studentID, actorID string, ttl time.Duration) (*biz.BindingCode, error) {
	var exists int64
	if err := r.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM students WHERE id = ? AND archived_at IS NULL", studentID).Scan(&exists).Error; err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, biz.ErrStudentNotFound
	}
	for i := 0; i < 4; i++ {
		code, err := randomCode()
		if err != nil {
			return nil, err
		}
		expires := time.Now().UTC().Add(ttl)
		err = r.db.WithContext(ctx).Exec(
			`INSERT INTO binding_codes (id,code,student_id,created_by,expires_at) VALUES (?,?,?,?,?)`,
			biz.NewID(), code, studentID, actorID, expires).Error
		if err == nil {
			return &biz.BindingCode{Code: code, StudentID: studentID, ExpiresAt: expires}, nil
		}
		if !strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return nil, err
		}
	}
	return nil, errors.New("could not allocate binding code")
}

func (r *crmRepo) RedeemBindingCode(ctx context.Context, phone, code string) (*biz.GuardianRequest, []biz.Student, error) {
	var guardian biz.GuardianRequest
	var students []biz.Student
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var bc struct {
			ID        string
			StudentID string
			ExpiresAt time.Time
			UsedAt    sql.NullTime
		}
		err := tx.Raw(`SELECT id,student_id,expires_at,used_at FROM binding_codes WHERE code = ? FOR UPDATE`, code).Scan(&bc).Error
		if err != nil {
			return err
		}
		if bc.ID == "" {
			return biz.ErrInvalidCode
		}
		if bc.UsedAt.Valid {
			return biz.ErrCodeUsed
		}
		if time.Now().UTC().After(bc.ExpiresAt) {
			return biz.ErrCodeExpired
		}
		var student studentRow
		if err := tx.Raw("SELECT "+studentColumns+" FROM students WHERE id = ? AND archived_at IS NULL", bc.StudentID).Scan(&student).Error; err != nil {
			return err
		}
		if student.ID == "" {
			return biz.ErrStudentNotFound
		}
		var existing struct {
			ID     string
			Status string
		}
		_ = tx.Raw(`SELECT id,status FROM guardians WHERE phone = ? ORDER BY FIELD(status,'active','pending','rejected','disabled'), created_at LIMIT 1`, phone).Scan(&existing).Error
		// 停用（disabled）只表示“当前没有在读学员”，不是封号：老师重新生成绑定码后，
		// 家长应能凭绑定码重新绑定并恢复为 active。否则家长既不能登录、也不能重新绑定，账号成死号。
		gid := existing.ID
		if gid == "" {
			gid = biz.NewID()
			if err := tx.Exec(`INSERT INTO guardians (id,phone,status) VALUES (?,?, 'active')`, gid, phone).Error; err != nil {
				return err
			}
		} else if err := tx.Exec(`UPDATE guardians SET status='active', bound_at=NOW(3), rejected_reason=NULL WHERE id=?`, gid).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT IGNORE INTO student_guardians (id,student_id,guardian_id,relation,is_primary) VALUES (?,?,?,'parent',0)`,
			biz.NewID(), bc.StudentID, gid).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE binding_codes SET used_at=NOW(3), used_by_guardian_id=? WHERE id=?`, gid, bc.ID).Error; err != nil {
			return err
		}
		guardian = biz.GuardianRequest{ID: gid, Phone: phone, Status: "active"}
		students = append(students, student.toBiz())
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return &guardian, students, nil
}

// PreviewBindingCode 校验邀请码并返回学员卡片，不标记已使用。
func (r *crmRepo) PreviewBindingCode(ctx context.Context, guardianID, code string) (*biz.BindingPreview, error) {
	var bc struct {
		ID        string
		StudentID string
		ExpiresAt time.Time
		UsedAt    sql.NullTime
		UsedBy    sql.NullString
	}
	if err := r.db.WithContext(ctx).Raw(
		`SELECT id,student_id,expires_at,used_at,used_by_guardian_id AS used_by FROM binding_codes WHERE code = ?`, code).
		Scan(&bc).Error; err != nil {
		return nil, err
	}
	if bc.ID == "" {
		return nil, biz.ErrInvalidCode
	}
	var student studentRow
	if err := r.db.WithContext(ctx).Raw(
		"SELECT "+studentColumns+" FROM students WHERE id = ? AND archived_at IS NULL", bc.StudentID).
		Scan(&student).Error; err != nil {
		return nil, err
	}
	if student.ID == "" {
		return nil, biz.ErrStudentNotFound
	}
	already := r.bindingExists(ctx, guardianID, bc.StudentID)
	if bc.UsedAt.Valid {
		if bc.UsedBy.String != guardianID {
			return nil, biz.ErrCodeUsed
		}
		// 同一个家长重复查看自己用过的码：返回卡片；是否仍绑定以实际绑定关系为准。
		return &biz.BindingPreview{Student: student.toBiz(), AlreadyBound: already}, nil
	}
	if time.Now().UTC().After(bc.ExpiresAt) {
		return nil, biz.ErrCodeExpired
	}
	return &biz.BindingPreview{Student: student.toBiz(), AlreadyBound: already}, nil
}

// RedeemBindingCodeForGuardian 让已登录家长凭邀请码加绑学员；重复绑定幂等。
func (r *crmRepo) RedeemBindingCodeForGuardian(ctx context.Context, guardianID, code string) (*biz.BindingPreview, error) {
	var preview biz.BindingPreview
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var bc struct {
			ID        string
			StudentID string
			ExpiresAt time.Time
			UsedAt    sql.NullTime
			UsedBy    sql.NullString
		}
		if err := tx.Raw(
			`SELECT id,student_id,expires_at,used_at,used_by_guardian_id AS used_by FROM binding_codes WHERE code = ? FOR UPDATE`, code).
			Scan(&bc).Error; err != nil {
			return err
		}
		if bc.ID == "" {
			return biz.ErrInvalidCode
		}
		var student studentRow
		if err := tx.Raw("SELECT "+studentColumns+" FROM students WHERE id = ? AND archived_at IS NULL", bc.StudentID).
			Scan(&student).Error; err != nil {
			return err
		}
		if student.ID == "" {
			return biz.ErrStudentNotFound
		}
		var g struct {
			Status string
		}
		if err := tx.Raw("SELECT status FROM guardians WHERE id = ?", guardianID).Scan(&g).Error; err != nil {
			return err
		}
		if g.Status == "" {
			return biz.ErrGuardianNotFound
		}
		if bc.UsedAt.Valid {
			if bc.UsedBy.String != guardianID {
				return biz.ErrCodeUsed
			}
		} else if time.Now().UTC().After(bc.ExpiresAt) {
			return biz.ErrCodeExpired
		}
		var before int64
		if err := tx.Raw(`SELECT COUNT(*) FROM student_guardians WHERE guardian_id = ? AND student_id = ?`,
			guardianID, bc.StudentID).Scan(&before).Error; err != nil {
			return err
		}
		// 邀请码对同一个家长是幂等的；解绑后再次输同一个码也应允许恢复绑定。
		if err := tx.Exec(`INSERT IGNORE INTO student_guardians (id,student_id,guardian_id,relation,is_primary) VALUES (?,?,?,'parent',0)`,
			biz.NewID(), bc.StudentID, guardianID).Error; err != nil {
			return err
		}
		if !bc.UsedAt.Valid {
			if err := tx.Exec(`UPDATE binding_codes SET used_at=NOW(3), used_by_guardian_id=? WHERE id=?`, guardianID, bc.ID).Error; err != nil {
				return err
			}
		}
		if err := tx.Exec(`UPDATE guardians SET status='active', bound_at=COALESCE(bound_at,NOW(3)), rejected_reason=NULL WHERE id=?`, guardianID).Error; err != nil {
			return err
		}
		preview = biz.BindingPreview{Student: student.toBiz(), AlreadyBound: before > 0}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &preview, nil
}

func (r *crmRepo) GuardianByPhone(ctx context.Context, phone string) (*biz.GuardianRequest, error) {
	var row struct {
		ID           string
		Phone        string
		Name         string
		Status       string
		PasswordHash string
		LastLoginAt  sql.NullTime
		CreatedAt    time.Time
	}
	err := r.db.WithContext(ctx).
		Raw(`SELECT id,phone,name,status,password_hash,last_login_at,created_at FROM guardians WHERE phone = ?
		     ORDER BY FIELD(status,'active','pending','rejected','disabled'), created_at LIMIT 1`, phone).
		Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == "" {
		return nil, biz.ErrGuardianNotFound
	}
	out := &biz.GuardianRequest{
		ID: row.ID, Phone: row.Phone, Name: row.Name, Status: row.Status,
		PasswordHash: row.PasswordHash, CreatedAt: row.CreatedAt,
	}
	if row.LastLoginAt.Valid {
		t := row.LastLoginAt.Time
		out.LastLoginAt = &t
	}
	return out, nil
}

// BindGuardianOpenID 记录网关注入的 openid。同一 openid 已被另一条家长记录占用时忽略，
// 不阻断登录（唯一索引 uq_guardians_openid 会拒绝重复写入）。
func (r *crmRepo) BindGuardianOpenID(ctx context.Context, guardianID, openid string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing string
		if err := tx.Raw("SELECT id FROM guardians WHERE openid = ? LIMIT 1", openid).Scan(&existing).Error; err != nil {
			return err
		}
		if existing != "" && existing != guardianID {
			return nil
		}
		return tx.Exec(
			"UPDATE guardians SET openid=?, updated_at=NOW(3) WHERE id=? AND (openid IS NULL OR openid <> ?)",
			openid, guardianID, openid).Error
	})
}

// SetGuardianPassword 写入密码哈希；空哈希表示清除密码（不可用于登录）。
func (r *crmRepo) SetGuardianPassword(ctx context.Context, guardianID, passwordHash string) error {
	res := r.db.WithContext(ctx).Exec(
		"UPDATE guardians SET password_hash=?, updated_at=NOW(3) WHERE id=?", passwordHash, guardianID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return biz.ErrGuardianNotFound
	}
	return nil
}

func (r *crmRepo) GuardianPasswordHash(ctx context.Context, guardianID string) (string, error) {
	var row struct{ PasswordHash string }
	if err := r.db.WithContext(ctx).
		Raw("SELECT password_hash FROM guardians WHERE id = ?", guardianID).
		Scan(&row).Error; err != nil {
		return "", err
	}
	if row.PasswordHash == "" {
		// 分不清“没设过密码”和“账号不存在”会掩盖越权，先确认账号存在。
		var exists int64
		if err := r.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM guardians WHERE id = ?", guardianID).Scan(&exists).Error; err != nil {
			return "", err
		}
		if exists == 0 {
			return "", biz.ErrGuardianNotFound
		}
	}
	return row.PasswordHash, nil
}

func (r *crmRepo) TouchGuardianLogin(ctx context.Context, guardianID string) error {
	return r.db.WithContext(ctx).Exec(
		"UPDATE guardians SET last_login_at=NOW(3) WHERE id=?", guardianID).Error
}

// ListGuardians 列出家长账号，带上仍绑定（学员未归档）的学员姓名，供 owner 清理。
func (r *crmRepo) ListGuardians(ctx context.Context, status string) ([]biz.GuardianAccount, error) {
	args := make([]any, 0, 1)
	where := ""
	if status != "" {
		where = "WHERE g.status = ?"
		args = append(args, status)
	}
	var rows []struct {
		ID          string
		Phone       string
		Name        string
		Status      string
		PasswordLen int
		LastLoginAt sql.NullTime
		CreatedAt   time.Time
		StudentIDs  string
		StudentName string
	}
	err := r.db.WithContext(ctx).Raw(
		`SELECT g.id, g.phone, g.name, g.status, CHAR_LENGTH(g.password_hash) AS password_len,
		        g.last_login_at, g.created_at,
		        COALESCE(GROUP_CONCAT(DISTINCT s.id ORDER BY s.created_at), '') AS student_ids,
		        COALESCE(GROUP_CONCAT(DISTINCT s.name ORDER BY s.created_at SEPARATOR ','), '') AS student_name
		   FROM guardians g
		   LEFT JOIN student_guardians sg ON sg.guardian_id = g.id
		   LEFT JOIN students s ON s.id = sg.student_id AND s.archived_at IS NULL
		   `+where+`
		  GROUP BY g.id, g.phone, g.name, g.status, g.password_hash, g.last_login_at, g.created_at
		  ORDER BY FIELD(g.status,'pending','active','disabled','rejected'), g.created_at DESC`,
		args...).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]biz.GuardianAccount, 0, len(rows))
	for _, row := range rows {
		acc := biz.GuardianAccount{
			ID: row.ID, Phone: row.Phone, Name: row.Name, Status: row.Status,
			HasPassword: row.PasswordLen > 0, CreatedAt: row.CreatedAt,
			StudentIDs: splitConcat(row.StudentIDs), StudentNames: splitConcat(row.StudentName),
		}
		if row.LastLoginAt.Valid {
			t := row.LastLoginAt.Time
			acc.LastLoginAt = &t
		}
		out = append(out, acc)
	}
	return out, nil
}

// DeleteGuardian 删除家长账号：先清掉通知/订阅额度/学员关联（外键要求），再删主体。
// 仍绑定在读学员时拒绝——学员先退课归档，再清理家长账号。
func (r *crmRepo) DeleteGuardian(ctx context.Context, guardianID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var bound int64
		if err := tx.Raw(
			`SELECT COUNT(*) FROM student_guardians sg
			   JOIN students s ON s.id = sg.student_id
			  WHERE sg.guardian_id = ? AND s.archived_at IS NULL`, guardianID).Scan(&bound).Error; err != nil {
			return err
		}
		if bound > 0 {
			return biz.ErrGuardianHasStudents
		}
		for _, stmt := range []string{
			"DELETE FROM notice_receipts WHERE guardian_id = ?",
			"DELETE FROM material_download_logs WHERE guardian_id = ?",
			"DELETE FROM submissions WHERE submitted_by = ?",
			"DELETE FROM bookings WHERE guardian_id = ?",
			"UPDATE binding_codes SET used_by_guardian_id = NULL WHERE used_by_guardian_id = ?",
			"DELETE FROM notification_deliveries WHERE guardian_id = ?",
			"DELETE FROM subscription_grants WHERE guardian_id = ?",
			"DELETE FROM notifications WHERE guardian_id = ?",
			"DELETE FROM student_guardians WHERE guardian_id = ?",
		} {
			if err := tx.Exec(stmt, guardianID).Error; err != nil {
				return err
			}
		}
		res := tx.Exec("DELETE FROM guardians WHERE id = ?", guardianID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return biz.ErrGuardianNotFound
		}
		return nil
	})
}

// splitConcat 把 GROUP_CONCAT 的逗号串拆开；空串返回 nil 切片。
func splitConcat(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

// bindingExists 判断学员与家长是否已绑定。
func (r *crmRepo) bindingExists(ctx context.Context, guardianID, studentID string) bool {
	var n int64
	if err := r.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) FROM student_guardians WHERE guardian_id = ? AND student_id = ?`,
		guardianID, studentID).Scan(&n).Error; err != nil {
		return false
	}
	return n > 0
}

// ListStudentGuardians 返回学员已绑定的家长（含停用），供老师事后审核。
func (r *crmRepo) ListStudentGuardians(ctx context.Context, studentID string) ([]biz.StudentGuardian, error) {
	var rows []struct {
		GuardianID string
		Phone      string
		Name       string
		Status     string
		IsPrimary  bool
		BoundAt    time.Time
	}
	err := r.db.WithContext(ctx).Raw(
		`SELECT g.id AS guardian_id, g.phone, g.name, g.status, sg.is_primary, sg.created_at AS bound_at
		   FROM student_guardians sg
		   JOIN guardians g ON g.id = sg.guardian_id
		  WHERE sg.student_id = ?
		  ORDER BY FIELD(g.status,'active','disabled','pending','rejected'), sg.created_at`,
		studentID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]biz.StudentGuardian, 0, len(rows))
	for _, row := range rows {
		t := row.BoundAt
		out = append(out, biz.StudentGuardian{
			GuardianID: row.GuardianID, Phone: row.Phone, Name: row.Name,
			Status: row.Status, IsPrimary: row.IsPrimary, BoundAt: &t,
		})
	}
	return out, nil
}

// UnbindStudentGuardian 解除绑定；家长没有任何在读学员时置为停用。
func (r *crmRepo) UnbindStudentGuardian(ctx context.Context, studentID, guardianID, actorID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`DELETE FROM student_guardians WHERE student_id = ? AND guardian_id = ?`, studentID, guardianID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return biz.ErrBindingNotFound
		}
		return syncGuardianStatusTx(tx, guardianID)
	})
}

// SetStudentGuardianStatus 启用/停用家长账号；要求该家长仍绑定此学员。
func (r *crmRepo) SetStudentGuardianStatus(ctx context.Context, studentID, guardianID, status, actorID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var n int64
		if err := tx.Raw(`SELECT COUNT(*) FROM student_guardians WHERE student_id = ? AND guardian_id = ?`,
			studentID, guardianID).Scan(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			return biz.ErrBindingNotFound
		}
		res := tx.Exec(`UPDATE guardians SET status = ? WHERE id = ?`, status, guardianID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return biz.ErrGuardianNotFound
		}
		return nil
	})
}

// ListBindingCodes 返回学员的发码记录（最近 50 条），供老师追溯“谁在何时给谁发过码”。
func (r *crmRepo) ListBindingCodes(ctx context.Context, studentID string) ([]biz.BindingCodeRecord, error) {
	var rows []struct {
		Code          string
		StudentID     string
		StudentName   string
		CreatedBy     string
		CreatedByName string
		CreatedAt     time.Time
		ExpiresAt     time.Time
		UsedAt        sql.NullTime
		UsedByPhone   sql.NullString
	}
	err := r.db.WithContext(ctx).Raw(
		`SELECT bc.code, bc.student_id, s.name AS student_name, bc.created_by,
		        COALESCE(st.name, '') AS created_by_name,
		        bc.created_at, bc.expires_at, bc.used_at, g.phone AS used_by_phone
		   FROM binding_codes bc
		   JOIN students s ON s.id = bc.student_id
		   LEFT JOIN staff st ON st.id = bc.created_by
		   LEFT JOIN guardians g ON g.id = bc.used_by_guardian_id
		  WHERE bc.student_id = ?
		  ORDER BY bc.created_at DESC
		  LIMIT 50`, studentID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]biz.BindingCodeRecord, 0, len(rows))
	for _, row := range rows {
		rec := biz.BindingCodeRecord{
			Code: row.Code, StudentID: row.StudentID, StudentName: row.StudentName,
			CreatedBy: row.CreatedBy, CreatedByName: row.CreatedByName,
			CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt,
			UsedByPhone: row.UsedByPhone.String,
		}
		if row.UsedAt.Valid {
			t := row.UsedAt.Time
			rec.UsedAt = &t
		}
		out = append(out, rec)
	}
	return out, nil
}

// syncGuardianStatusTx 按“是否仍有在读学员”重算家长状态，供解绑/删除学员共用。
func syncGuardianStatusTx(tx *gorm.DB, guardianID string) error {
	var active int64
	if err := tx.Raw(
		`SELECT COUNT(*) FROM student_guardians sg
		   JOIN students s ON s.id = sg.student_id
		  WHERE sg.guardian_id = ? AND s.archived_at IS NULL AND s.status = 'active'`,
		guardianID).Scan(&active).Error; err != nil {
		return err
	}
	status := "disabled"
	if active > 0 {
		status = "active"
	}
	return tx.Exec(`UPDATE guardians SET status = ? WHERE id = ?`, status, guardianID).Error
}

func (r *crmRepo) PortalHome(ctx context.Context, guardianID string) (*biz.PortalHome, error) {
	var g struct {
		Name  string
		Phone string
	}
	if err := r.db.WithContext(ctx).Raw(`SELECT name,phone FROM guardians WHERE id = ? AND status='active'`, guardianID).Scan(&g).Error; err != nil {
		return nil, err
	}
	if g.Phone == "" {
		return nil, biz.ErrGuardianNotFound
	}
	var rows []studentRow
	err := r.db.WithContext(ctx).Raw(
		`SELECT `+prefixColumns("s.")+` FROM students s
		 JOIN student_guardians sg ON sg.student_id = s.id
		 WHERE sg.guardian_id = ? AND s.archived_at IS NULL ORDER BY s.created_at DESC`, guardianID).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := &biz.PortalHome{GuardianName: g.Name, GuardianPhone: g.Phone, Students: []biz.Student{}}
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		out.Students = append(out.Students, row.toBiz())
		ids = append(ids, row.ID)
	}
	if len(ids) > 0 {
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
		args := make([]any, 0, len(ids))
		for _, id := range ids {
			args = append(args, id)
		}
		_ = r.db.WithContext(ctx).Raw(
			`SELECT COUNT(*) FROM task_assignments a JOIN tasks t ON t.id=a.task_id WHERE t.status='published' AND a.status IN ('pending','returned') AND a.student_id IN (`+placeholders+`)`, args...).
			Scan(&out.PendingTasks).Error
		var balance sql.NullFloat64
		_ = r.db.WithContext(ctx).Raw(
			`SELECT COALESCE(SUM(balance_hours),0) FROM lesson_accounts WHERE student_id IN (`+placeholders+`)`, args...).
			Scan(&balance).Error
		if balance.Valid {
			out.BalanceHours = balance.Float64
		}
		// 待确认回执（只统计已发送且需要回执的通知）。
		_ = r.db.WithContext(ctx).Raw(
			`SELECT COUNT(*) FROM notice_receipts nr JOIN notices n ON n.id = nr.notice_id
			 WHERE nr.guardian_id = ? AND nr.status = 'pending' AND n.status = 'sent' AND n.need_receipt = 1`, guardianID).
			Scan(&out.PendingReceipts).Error
		// 待上预约：已通过且还没结束的时段。
		var upcoming struct {
			Total  int
			NextAt *time.Time
		}
		_ = r.db.WithContext(ctx).Raw(
			`SELECT COUNT(*) AS total, MIN(s.start_at) AS next_at
			 FROM bookings b JOIN slots s ON s.id = b.slot_id
			 WHERE b.guardian_id = ? AND b.status = 'approved' AND s.start_at > NOW(3)`, guardianID).
			Scan(&upcoming).Error
		out.UpcomingBookings = upcoming.Total
		out.NextBookingAt = upcoming.NextAt
		// 可见资料数量与最新一份，统一走 portalMaterialSelect（含 audience AND/OR 与矩阵回退）。
		var material struct {
			Total int
			Title string
		}
		_ = r.db.WithContext(ctx).Raw(
			`SELECT COUNT(*) AS total,
			        COALESCE((SELECT pm2.title FROM (`+portalMaterialSelect+`) pm2
			                   ORDER BY pm2.published_at DESC LIMIT 1), '') AS title
			 FROM (`+portalMaterialSelect+`) pm`, guardianID, guardianID).
			Scan(&material).Error
		out.MaterialsCount = material.Total
		out.LatestMaterialName = material.Title
	}
	return out, nil
}

func (r *crmRepo) PortalStudent(ctx context.Context, guardianID, studentID string) (*biz.PortalStudent, error) {
	ok, err := guardianStudentOK(r.db.WithContext(ctx), guardianID, studentID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, biz.ErrStudentNotFound
	}
	var row studentRow
	if err := r.db.WithContext(ctx).Raw(`SELECT `+studentColumns+` FROM students WHERE id = ? AND archived_at IS NULL`, studentID).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == "" {
		return nil, biz.ErrStudentNotFound
	}
	out := &biz.PortalStudent{Student: row.toBiz(), Tasks: []biz.PortalTask{}, Lessons: []biz.PortalLesson{}}
	if err := r.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM task_assignments a
		JOIN tasks t ON t.id=a.task_id WHERE a.student_id=? AND t.status='published'
		AND a.status IN ('pending','returned')`, studentID).Scan(&out.PendingTasks).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM bookings b JOIN slots s ON s.id=b.slot_id
		WHERE b.guardian_id=? AND b.student_id=? AND b.status='approved' AND s.start_at>NOW(3)`, guardianID, studentID).Scan(&out.UpcomingBookings).Error; err != nil {
		return nil, err
	}
	var tasks []struct {
		TaskStatus string
		ID         string
		Title      string
		Status     string
		DueAt      sql.NullTime
	}
	if err := r.db.WithContext(ctx).Raw(
		`SELECT ta.id, t.title, ta.status,t.status AS task_status, t.due_at
		 FROM task_assignments ta JOIN tasks t ON t.id = ta.task_id
		 WHERE ta.student_id = ? ORDER BY (t.status='published' AND ta.status IN ('pending','returned')) DESC, t.due_at IS NULL, t.due_at ASC LIMIT 50`,
		studentID,
	).Scan(&tasks).Error; err != nil {
		return nil, err
	}
	for _, t := range tasks {
		item := biz.PortalTask{TaskStatus: t.TaskStatus, ID: t.ID, Title: t.Title, Status: t.Status}
		if t.DueAt.Valid {
			v := t.DueAt.Time
			item.DueAt = &v
		}
		out.Tasks = append(out.Tasks, item)
	}
	var account struct {
		Balance   sql.NullFloat64
		ExpiresAt sql.NullTime
	}
	if err := r.db.WithContext(ctx).Raw(
		`SELECT balance_hours AS balance, valid_until AS expires_at FROM lesson_accounts WHERE student_id = ?`, studentID,
	).Scan(&account).Error; err != nil {
		return nil, err
	} else {
		if account.Balance.Valid {
			out.BalanceHours = account.Balance.Float64
		}
		if account.ExpiresAt.Valid {
			v := account.ExpiresAt.Time
			out.ExpiresAt = &v
		}
	}
	var lessons []struct {
		ID           string
		Kind         string
		DeltaHours   float64
		BalanceAfter float64
		Note         string
		CreatedAt    time.Time
	}
	if err := r.db.WithContext(ctx).Raw(
		`SELECT id, type AS kind, delta_hours, balance_after, reason AS note, created_at
		 FROM lesson_ledger WHERE student_id = ? ORDER BY created_at DESC LIMIT 20`, studentID,
	).Scan(&lessons).Error; err != nil {
		return nil, err
	}
	for _, l := range lessons {
		out.Lessons = append(out.Lessons, biz.PortalLesson{
			ID: l.ID, Kind: l.Kind, DeltaHours: l.DeltaHours,
			BalanceAfter: l.BalanceAfter, Note: l.Note, CreatedAt: l.CreatedAt,
		})
	}
	return out, nil
}

func prefixColumns(prefix string) string {
	cols := strings.Split(studentColumns, ",")
	for i := range cols {
		cols[i] = prefix + cols[i]
	}
	return strings.Join(cols, ",")
}

// Apply the same live binding and observation checks to history and read actions.
const notificationScope = ` n.guardian_id=? AND EXISTS (SELECT 1 FROM guardians g WHERE g.id=n.guardian_id AND g.status='active')
AND (n.student_id IS NULL OR EXISTS (SELECT 1 FROM student_guardians sg JOIN students st ON st.id=sg.student_id
 WHERE sg.guardian_id=n.guardian_id AND sg.student_id=n.student_id AND st.archived_at IS NULL))
AND (n.ref_type <> 'observation' OR EXISTS (SELECT 1 FROM student_observations o
 WHERE o.id=n.ref_id AND o.student_id=n.student_id AND o.visible_to_guardian=1))`

func (r *crmRepo) Notifications(ctx context.Context, guardianID, category string, all bool, offset, limit int) ([]biz.Notification, int, error) {
	db := r.db.WithContext(ctx)
	where := notificationScope
	args := []interface{}{guardianID}
	switch category {
	case "task":
		where += " AND n.ref_type IN ('task','assignment')"
	case "observation", "schedule", "booking", "notice":
		where += " AND n.ref_type=?"
		args = append(args, category)
	}
	if !all {
		where += " AND n.read_at IS NULL"
	}
	var total int
	if err := db.Raw("SELECT COUNT(*) FROM notifications n WHERE "+where, args...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}
	out := make([]biz.Notification, 0)
	err := db.Raw(`SELECT n.id,n.kind,n.title,n.body,n.ref_type,n.ref_id,n.created_at,n.read_at,
		COALESCE(n.student_id,'') AS student_id, COALESCE(st.name,'') AS student_name,
		COALESCE(a.id,'') AS assignment_id, COALESCE(DATE_FORMAT(cs.schedule_date,'%Y-%m-%d'),'') AS schedule_date
		FROM notifications n LEFT JOIN students st ON st.id=n.student_id
		LEFT JOIN task_assignments a ON n.ref_type='task' AND a.task_id=n.ref_id AND a.student_id=n.student_id
		LEFT JOIN course_schedules cs ON n.ref_type='schedule' AND cs.id=n.ref_id AND cs.student_id=n.student_id
		WHERE `+where+` ORDER BY n.created_at DESC,n.id DESC LIMIT ? OFFSET ?`, append(args, limit, offset)...).Scan(&out).Error
	return out, total, err
}

func (r *crmRepo) MarkNotificationRead(ctx context.Context, guardianID, id string) error {
	db := r.db.WithContext(ctx)
	res := db.Exec("UPDATE notifications n SET read_at=NOW(3) WHERE "+notificationScope+" AND n.id=? AND n.read_at IS NULL", guardianID, id)
	if res.Error != nil || res.RowsAffected > 0 {
		return res.Error
	}
	var count int
	if err := db.Raw("SELECT COUNT(*) FROM notifications n WHERE "+notificationScope+" AND n.id=?", guardianID, id).Scan(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return biz.ErrGuardianNotFound
	}
	return nil
}

func (r *crmRepo) MarkAllNotificationsRead(ctx context.Context, guardianID string) error {
	return r.db.WithContext(ctx).Exec("UPDATE notifications n SET read_at=NOW(3) WHERE "+notificationScope+" AND n.read_at IS NULL", guardianID).Error
}
