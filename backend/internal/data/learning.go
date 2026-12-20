package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/bishop9910/hm-lesson/backend/internal/biz"
)

type learningRepo struct {
	db *gorm.DB
}

func NewLearningRepo(db *gorm.DB) biz.LearningRepo { return &learningRepo{db: db} }

type recordingServiceRow struct {
	ID          string
	StudentID   string
	StudentName string
	Name        string
	StartAt     time.Time
	EndAt       time.Time
	Note        string
	CreatedBy   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (r recordingServiceRow) toBiz() biz.RecordingService {
	return biz.RecordingService{
		ID: r.ID, StudentID: r.StudentID, StudentName: r.StudentName, Name: r.Name,
		StartAt: r.StartAt, EndAt: r.EndAt, Note: r.Note,
		CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

func (r *learningRepo) ListServices(ctx context.Context, studentID string) ([]biz.RecordingService, error) {
	var rows []recordingServiceRow
	err := r.db.WithContext(ctx).Raw(`
SELECT rs.id, rs.student_id, s.name AS student_name, rs.name, rs.start_at, rs.end_at, rs.note, rs.created_by, rs.created_at, rs.updated_at
FROM recording_services rs JOIN students s ON s.id = rs.student_id
WHERE rs.student_id = ? ORDER BY rs.start_at DESC`, studentID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]biz.RecordingService, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toBiz())
	}
	return out, nil
}

func (r *learningRepo) ListAllServices(ctx context.Context) ([]biz.RecordingService, error) {
	var rows []recordingServiceRow
	err := r.db.WithContext(ctx).Raw(`
SELECT rs.id, rs.student_id, s.name AS student_name, rs.name, rs.start_at, rs.end_at, rs.note, rs.created_by, rs.created_at, rs.updated_at
FROM recording_services rs
JOIN students s ON s.id = rs.student_id AND s.archived_at IS NULL
ORDER BY rs.end_at ASC, s.name ASC LIMIT 500`).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]biz.RecordingService, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toBiz())
	}
	return out, nil
}

func (r *learningRepo) CreateService(ctx context.Context, s *biz.RecordingService) error {
	return r.db.WithContext(ctx).Exec(`
INSERT INTO recording_services (id, student_id, name, start_at, end_at, note, created_by, created_at, updated_at)
VALUES (?,?,?,?,?,?,?,?,?)`,
		s.ID, s.StudentID, s.Name, s.StartAt, s.EndAt, s.Note, s.CreatedBy, s.CreatedAt, s.UpdatedAt).Error
}

func (r *learningRepo) UpdateService(ctx context.Context, studentID, id string, in biz.UpdateRecordingServiceInput) (*biz.RecordingService, error) {
	updates := map[string]any{}
	if in.Name != nil {
		updates["name"] = *in.Name
	}
	if in.StartAt != nil {
		updates["start_at"] = in.StartAt.UTC()
	}
	if in.EndAt != nil {
		updates["end_at"] = in.EndAt.UTC()
	}
	if in.Note != nil {
		updates["note"] = *in.Note
	}
	if len(updates) > 0 {
		res := r.db.WithContext(ctx).Table("recording_services").
			Where("id = ? AND student_id = ?", id, studentID).Updates(updates)
		if res.Error != nil {
			return nil, res.Error
		}
		if res.RowsAffected == 0 {
			return nil, biz.ErrRecordingServiceNotFound
		}
	}
	var row recordingServiceRow
	if err := r.db.WithContext(ctx).Raw(`
SELECT id, student_id, name, start_at, end_at, note, created_by, created_at, updated_at
FROM recording_services WHERE id = ? AND student_id = ?`, id, studentID).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == "" {
		return nil, biz.ErrRecordingServiceNotFound
	}
	s := row.toBiz()
	return &s, nil
}

func (r *learningRepo) DeleteService(ctx context.Context, studentID, id string) error {
	res := r.db.WithContext(ctx).Exec("DELETE FROM recording_services WHERE id = ? AND student_id = ?", id, studentID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return biz.ErrRecordingServiceNotFound
	}
	return nil
}

type submissionRow struct {
	ID           string
	StudentID    string
	StudentName  string
	GuardianID   string
	GuardianName string
	Title        string
	Note         string
	FileIDs      []byte
	Status       string
	Feedback     string
	Score        sql.NullInt64
	ReviewedBy   string
	ReviewedAt   sql.NullTime
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (r submissionRow) toBiz() biz.RecordingSubmission {
	s := biz.RecordingSubmission{
		ID: r.ID, StudentID: r.StudentID, StudentName: r.StudentName,
		GuardianID: r.GuardianID, GuardianName: r.GuardianName,
		Title: r.Title, Note: r.Note, Status: r.Status, Feedback: r.Feedback,
		ReviewedBy: r.ReviewedBy, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
		FileIDs: []string{},
	}
	if len(r.FileIDs) > 0 {
		_ = json.Unmarshal(r.FileIDs, &s.FileIDs)
	}
	if s.FileIDs == nil {
		s.FileIDs = []string{}
	}
	if r.Score.Valid {
		v := int(r.Score.Int64)
		s.Score = &v
	}
	if r.ReviewedAt.Valid {
		v := r.ReviewedAt.Time
		s.ReviewedAt = &v
	}
	return s
}

const submissionSelect = `
SELECT rs.id, rs.student_id, s.name AS student_name, rs.guardian_id, COALESCE(g.name, '') AS guardian_name,
       rs.title, rs.note, rs.file_ids, rs.status, rs.feedback, rs.score, rs.reviewed_by, rs.reviewed_at,
       rs.created_at, rs.updated_at
FROM recording_submissions rs
JOIN students s ON s.id = rs.student_id
LEFT JOIN guardians g ON g.id = rs.guardian_id`

func (r *learningRepo) ListSubmissions(ctx context.Context, f biz.SubmissionFilter) ([]biz.RecordingSubmission, int, error) {
	where := []string{"1=1"}
	args := []any{}
	if f.StudentID != "" {
		where = append(where, "rs.student_id = ?")
		args = append(args, f.StudentID)
	}
	if f.GuardianID != "" {
		where = append(where, "rs.guardian_id = ?")
		args = append(args, f.GuardianID)
	}
	if f.Status != "" {
		where = append(where, "rs.status = ?")
		args = append(args, f.Status)
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	if f.PageSize <= 0 || f.PageSize > 100 {
		f.PageSize = 20
	}
	var total int64
	if err := r.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM recording_submissions rs WHERE "+strings.Join(where, " AND "), args...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []submissionRow
	if err := r.db.WithContext(ctx).Raw(
		submissionSelect+" WHERE "+strings.Join(where, " AND ")+" ORDER BY rs.created_at DESC LIMIT ? OFFSET ?",
		append(args, f.PageSize, (f.Page-1)*f.PageSize)...).Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]biz.RecordingSubmission, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toBiz())
	}
	return out, int(total), nil
}

// CreateSubmission 用 INSERT ... SELECT 校验家长与学员的有效绑定，越权时 RowsAffected=0。
func (r *learningRepo) CreateSubmission(ctx context.Context, s *biz.RecordingSubmission) error {
	files, _ := json.Marshal(s.FileIDs)
	res := r.db.WithContext(ctx).Exec(`
INSERT INTO recording_submissions (id, student_id, guardian_id, title, note, file_ids, status, created_at, updated_at)
SELECT ?, st.id, sg.guardian_id, ?, ?, ?, 'pending', ?, ?
FROM students st
JOIN student_guardians sg ON sg.student_id = st.id
JOIN guardians g ON g.id = sg.guardian_id AND g.status = 'active'
WHERE st.id = ? AND sg.guardian_id = ? AND st.archived_at IS NULL
LIMIT 1`,
		s.ID, s.Title, s.Note, string(files), s.CreatedAt, s.UpdatedAt, s.StudentID, s.GuardianID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return biz.ErrLearningForbidden
	}
	return nil
}

func (r *learningRepo) ReviewSubmission(ctx context.Context, id, reviewerID, status, feedback string, score *int) (*biz.RecordingSubmission, error) {
	now := time.Now().UTC()
	var scoreArg any
	if score != nil {
		scoreArg = *score
	}
	res := r.db.WithContext(ctx).Exec(`
UPDATE recording_submissions SET status = ?, feedback = ?, score = ?, reviewed_by = ?, reviewed_at = ?, updated_at = NOW(3)
WHERE id = ?`, status, feedback, scoreArg, reviewerID, now, id)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, biz.ErrRecordingSubmissionNotFound
	}
	var row submissionRow
	if err := r.db.WithContext(ctx).Raw(submissionSelect+" WHERE rs.id = ?", id).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == "" {
		return nil, biz.ErrRecordingSubmissionNotFound
	}
	s := row.toBiz()
	return &s, nil
}

// DeleteSubmission 删除提交：教师端不限定归属与状态；家长端只能删自己的待反馈提交。
func (r *learningRepo) DeleteSubmission(ctx context.Context, id, guardianID string, onlyPending bool) error {
	if guardianID != "" {
		var status string
		if err := r.db.WithContext(ctx).Raw(
			`SELECT status FROM recording_submissions WHERE id = ? AND guardian_id = ?`, id, guardianID,
		).Scan(&status).Error; err != nil {
			return err
		}
		if status == "" {
			return biz.ErrRecordingSubmissionNotFound
		}
		if onlyPending && status != "pending" {
			return biz.ErrRecordingSubmissionLocked
		}
		res := r.db.WithContext(ctx).Exec(
			`DELETE FROM recording_submissions WHERE id = ? AND guardian_id = ?`, id, guardianID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return biz.ErrRecordingSubmissionNotFound
		}
		return nil
	}
	res := r.db.WithContext(ctx).Exec(`DELETE FROM recording_submissions WHERE id = ?`, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return biz.ErrRecordingSubmissionNotFound
	}
	return nil
}

type observationRow struct {
	ID                string
	StudentID         string
	ObservedAt        time.Time
	Category          string
	Content           string
	VisibleToGuardian bool
	CreatedBy         string
	CreatedByName     string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (r observationRow) toBiz() biz.Observation {
	return biz.Observation{
		ID: r.ID, StudentID: r.StudentID, ObservedAt: r.ObservedAt,
		Category: r.Category, Content: r.Content, VisibleToGuardian: r.VisibleToGuardian,
		CreatedBy: r.CreatedBy, CreatedByName: r.CreatedByName,
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

const observationSelect = `
SELECT o.id, o.student_id, o.observed_at, o.category, o.content, o.visible_to_guardian,
       o.created_by, COALESCE(st.name, '') AS created_by_name, o.created_at, o.updated_at
FROM student_observations o
LEFT JOIN staff st ON st.id = o.created_by`

func (r *learningRepo) ListObservations(ctx context.Context, studentID string, includePrivate bool) ([]biz.Observation, error) {
	where := "o.student_id = ?"
	if !includePrivate {
		where += " AND o.visible_to_guardian = 1"
	}
	var rows []observationRow
	if err := r.db.WithContext(ctx).Raw(observationSelect+" WHERE "+where+" ORDER BY o.observed_at DESC LIMIT 200", studentID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]biz.Observation, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toBiz())
	}
	return out, nil
}

func (r *learningRepo) CreateObservation(ctx context.Context, o *biz.Observation) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
INSERT INTO student_observations (id, student_id, observed_at, category, content, visible_to_guardian, created_by, created_at, updated_at)
VALUES (?,?,?,?,?,?,?,?,?)`,
			o.ID, o.StudentID, o.ObservedAt, o.Category, o.Content, o.VisibleToGuardian, o.CreatedBy, o.CreatedAt, o.UpdatedAt).Error; err != nil {
			return err
		}
		if !o.VisibleToGuardian {
			return nil
		}
		label := observationLabel(o.Category)
		body := []rune(label + "：" + o.Content)
		if len(body) > 80 {
			body = append(body[:80], '…')
		}
		return tx.Exec(`
INSERT INTO notifications (id,guardian_id,student_id,kind,title,body,ref_type,ref_id,created_at)
SELECT UUID(),sg.guardian_id,sg.student_id,'observation','新的学情记录',?,'observation',?,NOW(3)
FROM student_guardians sg
JOIN guardians g ON g.id=sg.guardian_id
WHERE sg.student_id=? AND g.status='active'`, string(body), o.ID, o.StudentID).Error
	})
}

func observationLabel(category string) string {
	switch category {
	case "classroom":
		return "课堂表现"
	case "homework":
		return "作业分析"
	case "study":
		return "学习状态"
	case "communication":
		return "沟通记录"
	default:
		return "学情反馈"
	}
}

func (r *learningRepo) UpdateObservation(ctx context.Context, studentID, id string, in biz.UpdateObservationInput) (*biz.Observation, error) {
	updates := map[string]any{}
	if in.ObservedAt != nil {
		updates["observed_at"] = in.ObservedAt.UTC()
	}
	if in.Category != nil {
		updates["category"] = *in.Category
	}
	if in.Content != nil {
		updates["content"] = *in.Content
	}
	if in.VisibleToGuardian != nil {
		updates["visible_to_guardian"] = *in.VisibleToGuardian
	}
	if len(updates) > 0 {
		res := r.db.WithContext(ctx).Table("student_observations").
			Where("id = ? AND student_id = ?", id, studentID).Updates(updates)
		if res.Error != nil {
			return nil, res.Error
		}
		if res.RowsAffected == 0 {
			return nil, biz.ErrObservationNotFound
		}
	}
	var row observationRow
	if err := r.db.WithContext(ctx).Raw(observationSelect+" WHERE o.id = ? AND o.student_id = ?", id, studentID).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == "" {
		return nil, biz.ErrObservationNotFound
	}
	o := row.toBiz()
	return &o, nil
}

func (r *learningRepo) DeleteObservation(ctx context.Context, studentID, id string) error {
	res := r.db.WithContext(ctx).Exec("DELETE FROM student_observations WHERE id = ? AND student_id = ?", id, studentID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return biz.ErrObservationNotFound
	}
	return nil
}

func (r *learningRepo) HomeworkSummary(ctx context.Context, studentID string) (*biz.HomeworkSummary, error) {
	var counts struct {
		Total     int64
		Submitted sql.NullInt64
		Reviewed  sql.NullInt64
		Pending   sql.NullInt64
		Overdue   sql.NullInt64
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT COUNT(*) AS total,
       SUM(a.status = 'submitted') AS submitted,
       SUM(a.status = 'reviewed') AS reviewed,
       SUM(a.status = 'pending') AS pending,
       SUM(a.status = 'pending' AND t.due_at IS NOT NULL AND t.due_at < NOW(3)) AS overdue
FROM task_assignments a JOIN tasks t ON t.id = a.task_id
WHERE a.student_id = ?`, studentID).Scan(&counts).Error; err != nil {
		return nil, err
	}
	out := &biz.HomeworkSummary{
		Total: int(counts.Total), Submitted: int(counts.Submitted.Int64),
		Reviewed: int(counts.Reviewed.Int64), Pending: int(counts.Pending.Int64),
		Overdue: int(counts.Overdue.Int64),
	}
	var rows []struct {
		AssignmentID string
		TaskID       string
		Title        string
		Type         string
		Status       string
		DueAt        sql.NullTime
		SubmittedAt  sql.NullTime
		ReviewedAt   sql.NullTime
		Score        sql.NullFloat64
		Comment      string
		Late         int
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT a.id AS assignment_id, a.task_id, t.title, t.type, a.status,
       t.due_at, a.submitted_at, a.reviewed_at, a.score, a.comment,
       EXISTS(SELECT 1 FROM submissions sub WHERE sub.assignment_id = a.id AND sub.is_late = 1) AS late
FROM task_assignments a JOIN tasks t ON t.id = a.task_id
WHERE a.student_id = ?
ORDER BY COALESCE(a.reviewed_at, a.submitted_at, a.updated_at) DESC
LIMIT 20`, studentID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		item := biz.HomeworkItem{
			AssignmentID: row.AssignmentID, TaskID: row.TaskID, Title: row.Title,
			Type: row.Type, Status: row.Status, Comment: row.Comment, IsLate: row.Late == 1,
		}
		if row.DueAt.Valid {
			v := row.DueAt.Time
			item.DueAt = &v
		}
		if row.SubmittedAt.Valid {
			v := row.SubmittedAt.Time
			item.SubmittedAt = &v
		}
		if row.ReviewedAt.Valid {
			v := row.ReviewedAt.Time
			item.ReviewedAt = &v
		}
		if row.Score.Valid {
			v := row.Score.Float64
			item.Score = &v
		}
		out.Recent = append(out.Recent, item)
	}
	if out.Recent == nil {
		out.Recent = []biz.HomeworkItem{}
	}
	return out, nil
}

func (r *learningRepo) GuardianStudentOK(ctx context.Context, guardianID, studentID string) (bool, error) {
	return guardianStudentOK(r.db.WithContext(ctx), guardianID, studentID)
}

func guardianStudentOK(db *gorm.DB, guardianID, studentID string) (bool, error) {
	var n int64
	err := db.Raw(`
SELECT COUNT(*) FROM students st
JOIN student_guardians sg ON sg.student_id = st.id
JOIN guardians g ON g.id = sg.guardian_id AND g.status = 'active'
WHERE st.id = ? AND sg.guardian_id = ? AND st.archived_at IS NULL`, studentID, guardianID).Scan(&n).Error
	return n > 0, err
}
