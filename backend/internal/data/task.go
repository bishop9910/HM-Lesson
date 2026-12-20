package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/bishop9910/hm-lesson/backend/internal/biz"
)

// TaskRepo 实现任务读写。
type TaskRepo struct {
	db *gorm.DB
}

func NewTaskRepo(db *gorm.DB) *TaskRepo { return &TaskRepo{db: db} }

const taskSelect = `
SELECT t.id,t.title,t.description,t.file_ids,t.type,t.course_type,t.status,t.due_at,t.published_at,t.created_at,
 (SELECT COUNT(*) FROM task_assignments a WHERE a.task_id=t.id) AS assigned_count,
 (SELECT COUNT(DISTINCT a.student_id) FROM task_assignments a WHERE a.task_id=t.id AND a.status IN ('submitted','reviewed','returned')) AS submitted_count,
 (SELECT COUNT(*) FROM task_assignments a WHERE a.task_id=t.id AND a.status='reviewed') AS reviewed_count,
 (SELECT COUNT(*) FROM task_assignments a WHERE a.task_id=t.id AND a.status='submitted') AS pending_review,
 (SELECT COUNT(*) FROM task_assignments a WHERE a.task_id=t.id AND a.status='pending' AND t.due_at IS NOT NULL AND t.due_at < NOW(3)) AS overdue_count,
 (SELECT COALESCE(GROUP_CONCAT(tg.grade ORDER BY tg.grade SEPARATOR ','), '') FROM task_grades tg WHERE tg.task_id=t.id) AS grades
FROM tasks t`

func scanTask(row interface{ Scan(...any) error }) (*biz.Task, error) {
	var t biz.Task
	var due, published sql.NullTime
	var courseType sql.NullString
	var grades string
	var fileRaw []byte
	if err := row.Scan(&t.ID, &t.Title, &t.Description, &fileRaw, &t.Type, &courseType, &t.Status, &due, &published, &t.CreatedAt,
		&t.AssignedCount, &t.SubmittedCount, &t.ReviewedCount, &t.PendingReview, &t.OverdueCount, &grades); err != nil {
		return nil, err
	}
	t.FileIDs = decodeFileIDs(fileRaw)
	t.CourseType = courseType.String
	t.Grades = []string{}
	if grades != "" {
		for _, g := range strings.Split(grades, ",") {
			if g = strings.TrimSpace(g); g != "" {
				t.Grades = append(t.Grades, g)
			}
		}
	}
	if due.Valid {
		v := due.Time
		t.DueAt = &v
	}
	if published.Valid {
		v := published.Time
		t.PublishedAt = &v
	}
	return &t, nil
}

func (r *TaskRepo) ListTasks(ctx context.Context, f biz.TaskFilter) ([]biz.Task, int, error) {
	where := []string{"1=1"}
	args := []any{}
	if f.Status != "" {
		where = append(where, "t.status=?")
		args = append(args, f.Status)
	}
	if f.Query != "" {
		where = append(where, "t.title LIKE ?")
		args = append(args, "%"+f.Query+"%")
	}
	if f.CourseType != "" {
		where = append(where, "t.course_type=?")
		args = append(args, f.CourseType)
	}
	if len(f.Grades) > 0 {
		where = append(where, "EXISTS (SELECT 1 FROM task_grades tg WHERE tg.task_id=t.id AND tg.grade IN (?))")
		args = append(args, f.Grades)
	}
	if f.From != nil {
		where = append(where, "COALESCE(t.due_at, t.created_at) >= ?")
		args = append(args, *f.From)
	}
	if f.To != nil {
		where = append(where, "COALESCE(t.due_at, t.created_at) <= ?")
		args = append(args, *f.To)
	}
	clause := " WHERE " + strings.Join(where, " AND ")
	var total int64
	if err := r.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM tasks t"+clause, args...).Scan(&total).Error; err != nil {
		return nil, 0, err
	}
	rows, err := r.db.WithContext(ctx).Raw(taskSelect+clause+" ORDER BY t.created_at DESC LIMIT ? OFFSET ?",
		append(args, f.PageSize, (f.Page-1)*f.PageSize)...).Rows()
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]biz.Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *t)
	}
	return out, int(total), rows.Err()
}

func (r *TaskRepo) CreateTask(ctx context.Context, t *biz.Task) error {
	var due any
	if t.DueAt != nil {
		due = *t.DueAt
	}
	var courseType any
	if t.CourseType != "" {
		courseType = t.CourseType
	}
	var files any
	if len(t.FileIDs) > 0 {
		raw, err := json.Marshal(t.FileIDs)
		if err != nil {
			return err
		}
		files = string(raw)
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(
			`INSERT INTO tasks (id,title,description,file_ids,type,course_type,status,due_at,created_by,created_at)
			 VALUES (?,?,?,?,?,?,?,?,?,NOW(3))`,
			t.ID, t.Title, t.Description, files, t.Type, courseType, t.Status, due, t.CreatedBy,
		).Error; err != nil {
			return err
		}
		for _, g := range t.Grades {
			if err := tx.Exec("INSERT INTO task_grades (id,task_id,grade,created_at) VALUES (?,?,?,NOW(3))",
				biz.NewID(), t.ID, g).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *TaskRepo) GetTask(ctx context.Context, id string) (*biz.Task, error) {
	t, err := scanTask(r.db.WithContext(ctx).Raw(taskSelect+" WHERE t.id=?", id).Row())
	if err == sql.ErrNoRows {
		return nil, biz.ErrTaskNotFound
	}
	return t, err
}

func (r *TaskRepo) SetTaskStatus(ctx context.Context, id, from, to string) error {
	res := r.db.WithContext(ctx).Exec("UPDATE tasks SET status=? WHERE id=? AND status=?", to, id, from)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return biz.ErrTaskState
	}
	return nil
}

// DeleteTask 删除任意状态任务，连同 assignment 与提交历史一起删除。
func (r *TaskRepo) DeleteTask(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var exists int
		if err := tx.Raw("SELECT COUNT(*) FROM tasks WHERE id=? FOR UPDATE", id).Row().Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return biz.ErrTaskNotFound
		}
		if err := tx.Exec(`
DELETE FROM notifications
WHERE (ref_type='task' AND ref_id=?)
   OR (ref_type='assignment' AND ref_id IN (SELECT id FROM task_assignments WHERE task_id=?))`, id, id).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM submissions WHERE assignment_id IN (SELECT id FROM task_assignments WHERE task_id=?)", id).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM task_assignments WHERE task_id=?", id).Error; err != nil {
			return err
		}
		res := tx.Exec("DELETE FROM tasks WHERE id=?", id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return biz.ErrTaskNotFound
		}
		return nil
	})
}

func (r *TaskRepo) DeleteSubmissions(ctx context.Context, assignmentID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var exists int
		if err := tx.Raw("SELECT COUNT(*) FROM task_assignments WHERE id=? FOR UPDATE", assignmentID).Row().Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return biz.ErrAssignmentNotFound
		}
		if err := tx.Exec("DELETE FROM submissions WHERE assignment_id=?", assignmentID).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM notifications WHERE ref_type='assignment' AND ref_id=?", assignmentID).Error; err != nil {
			return err
		}
		return tx.Exec(`
UPDATE task_assignments
SET status='pending', submitted_at=NULL, reviewed_at=NULL, score=NULL,
    comment='', return_reason='', review_file_ids=NULL
WHERE id=?`, assignmentID).Error
	})
}

func (r *TaskRepo) PublishTask(ctx context.Context, taskID string, studentIDs []string) (int, error) {
	count := 0
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var status, title string
		var due sql.NullTime
		if err := tx.Raw("SELECT status,due_at,title FROM tasks WHERE id=? FOR UPDATE", taskID).
			Row().Scan(&status, &due, &title); err != nil {
			if err == sql.ErrNoRows {
				return biz.ErrTaskNotFound
			}
			return err
		}
		if status != biz.TaskDraft {
			return biz.ErrTaskState
		}
		if !due.Valid || !due.Time.After(time.Now()) {
			return biz.ErrInvalidTask
		}
		var students []struct {
			ID   string
			Name string
		}
		if err := tx.Raw("SELECT id,name FROM students WHERE id IN (?) AND archived_at IS NULL", studentIDs).
			Scan(&students).Error; err != nil {
			return err
		}
		if len(students) != len(studentIDs) {
			return biz.ErrInvalidTask
		}
		names := make(map[string]string, len(students))
		for _, st := range students {
			names[st.ID] = st.Name
		}
		for _, sid := range studentIDs {
			assignmentID := biz.NewID()
			if err := tx.Exec(
				"INSERT INTO task_assignments (id,task_id,student_id,status,created_at) VALUES (?,?,?,?,NOW(3))",
				assignmentID, taskID, sid, biz.AssignmentPending,
			).Error; err != nil {
				return err
			}
			count++
			payload := map[string]string{"title": title, "student": names[sid]}
			if due.Valid {
				payload["due_at"] = cnTimeText(due.Time)
			}
			if err := enqueueDeliveries(tx, sid, biz.TemplateTaskPublished,
				"/pages/portal/tasks/detail?id="+assignmentID, payload); err != nil {
				return err
			}
		}
		// 发布时把实际对象的年级并入 task_grades，供列表按年级筛选（M10-B）。
		if err := tx.Exec(`
INSERT IGNORE INTO task_grades (id, task_id, grade, created_at)
SELECT UUID(), ?, grade, NOW(3) FROM students
WHERE id IN (?) AND grade IS NOT NULL AND grade <> ''
GROUP BY grade`, taskID, studentIDs).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
INSERT INTO notifications (id,guardian_id,student_id,kind,title,body,ref_type,ref_id,created_at)
SELECT UUID(),sg.guardian_id,sg.student_id,'task_published',
       CONCAT('新作业：',t.title),
       CONCAT('截止 ',DATE_FORMAT(t.due_at,'%m月%d日 %H:%i')),
       'task',t.id,NOW(3)
FROM student_guardians sg
JOIN guardians g ON g.id=sg.guardian_id
JOIN tasks t ON t.id=?
WHERE sg.student_id IN (?) AND g.status='active'`, taskID, studentIDs).Error; err != nil {
			return err
		}
		return tx.Exec("UPDATE tasks SET status=?,published_at=NOW(3) WHERE id=?", biz.TaskPublished, taskID).Error
	})
	return count, err
}

// cnTimeText 把库里的 UTC 时间格式化为北京时间文案，用于微信模板字段与站内信。
// 中国无夏令时，固定 +8 偏移即可，避免容器缺少 tzdata 导致 LoadLocation 失败。
func cnTimeText(t time.Time) string {
	return t.Add(8 * time.Hour).Format("2006年01月02日 15:04")
}

func scanAssignment(row interface{ Scan(...any) error }) (*biz.TaskAssignment, error) {
	var a biz.TaskAssignment
	var due, submitted, reviewed sql.NullTime
	var score sql.NullFloat64
	var reviewRaw []byte
	var taskFileRaw []byte
	if err := row.Scan(&a.ID, &a.TaskID, &a.TaskTitle, &a.TaskType, &a.CourseType, &a.TaskDesc, &taskFileRaw, &a.StudentID, &a.StudentName,
		&a.Status, &a.TaskStatus, &due, &submitted, &reviewed, &score, &a.Comment, &a.ReturnReason, &reviewRaw, &a.CreatedAt); err != nil {
		return nil, err
	}
	a.TaskFiles = decodeFileIDs(taskFileRaw)
	if len(reviewRaw) > 0 {
		_ = json.Unmarshal(reviewRaw, &a.ReviewFileIDs)
		if a.ReviewFileIDs == nil {
			a.ReviewFileIDs = []string{}
		}
	}
	if due.Valid {
		v := due.Time
		a.DueAt = &v
	}
	if submitted.Valid {
		v := submitted.Time
		a.SubmittedAt = &v
	}
	if reviewed.Valid {
		v := reviewed.Time
		a.ReviewedAt = &v
	}
	if score.Valid {
		v := score.Float64
		a.Score = &v
	}
	return &a, nil
}

const assignmentSelect = `
SELECT a.id,a.task_id,t.title,t.type,t.course_type,t.description,t.file_ids,a.student_id,s.name,a.status,t.status,t.due_at,
 a.submitted_at,a.reviewed_at,a.score,a.comment,a.return_reason,a.review_file_ids,a.created_at
FROM task_assignments a
JOIN tasks t ON t.id=a.task_id
JOIN students s ON s.id=a.student_id`

func (r *TaskRepo) ListAssignmentsByStudent(ctx context.Context, studentID string) ([]biz.TaskAssignment, error) {
	rows, err := r.db.WithContext(ctx).Raw(assignmentSelect+
		" WHERE a.student_id=? ORDER BY COALESCE(t.due_at,t.created_at) DESC LIMIT 200", studentID).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]biz.TaskAssignment, 0)
	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		subs, err := r.submissionsByAssignment(ctx, out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].History = subs
		if len(subs) > 0 {
			latest := subs[len(subs)-1]
			out[i].Submission = &latest
		}
	}
	return out, nil
}

func (r *TaskRepo) ListAssignments(ctx context.Context, taskID string) ([]biz.TaskAssignment, error) {
	rows, err := r.db.WithContext(ctx).Raw(assignmentSelect+" WHERE a.task_id=? ORDER BY s.name", taskID).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]biz.TaskAssignment, 0)
	byID := map[string]int{}
	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			return nil, err
		}
		byID[a.ID] = len(out)
		out = append(out, *a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	subs, err := r.submissionsByTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	for id, list := range subs {
		idx, ok := byID[id]
		if !ok {
			continue
		}
		out[idx].History = list
		if len(list) > 0 {
			latest := list[len(list)-1]
			out[idx].Submission = &latest
		}
	}
	return out, nil
}

func (r *TaskRepo) submissionsByTask(ctx context.Context, taskID string) (map[string][]biz.Submission, error) {
	rows, err := r.db.WithContext(ctx).Raw(`
SELECT s.id,s.assignment_id,s.version,s.text_content,s.file_ids,s.submitted_at,s.is_late
FROM submissions s JOIN task_assignments a ON a.id=s.assignment_id
WHERE a.task_id=? ORDER BY s.assignment_id,s.version`, taskID).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]biz.Submission{}
	for rows.Next() {
		var s biz.Submission
		var aid string
		var raw []byte
		var late bool
		if err := rows.Scan(&s.ID, &aid, &s.Version, &s.Text, &raw, &s.SubmittedAt, &late); err != nil {
			return nil, err
		}
		s.IsLate = late
		s.FileIDs = decodeFileIDs(raw)
		out[aid] = append(out[aid], s)
	}
	return out, rows.Err()
}

func decodeFileIDs(raw []byte) []string {
	out := []string{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	if out == nil {
		out = []string{}
	}
	return out
}

func (r *TaskRepo) ReviewQueue(ctx context.Context, limit int) ([]biz.TaskAssignment, error) {
	rows, err := r.db.WithContext(ctx).Raw(assignmentSelect+" WHERE a.status='submitted' ORDER BY t.due_at ASC LIMIT ?", limit).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]biz.TaskAssignment, 0)
	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (r *TaskRepo) ReviewAssignment(ctx context.Context, assignmentID, reviewerID string, score *float64, comment, returnReason string, reviewFileIDs []string) error {
	status := biz.AssignmentReviewed
	if returnReason != "" {
		status = biz.AssignmentReturned
	}
	var scoreArg any
	if score != nil {
		scoreArg = *score
	}
	reviewJSON := []byte("[]")
	if len(reviewFileIDs) > 0 {
		b, err := json.Marshal(reviewFileIDs)
		if err != nil {
			return err
		}
		reviewJSON = b
	}
	kind := biz.TemplateTaskReviewed
	title := "作业已批阅"
	body := "老师已完成批阅，点击查看评分和评语。"
	if status == biz.AssignmentReturned {
		kind = biz.TemplateTaskReturned
		title = "作业被打回"
		body = "请按老师意见修改后重新提交。"
		if returnReason != "" {
			body = returnReason
		}
	} else if score != nil {
		body = fmt.Sprintf("评分 %.0f 分，点击查看评语。", *score)
	}
	if len([]rune(body)) > 500 {
		body = string([]rune(body)[:500])
	}
	// 批阅、站内通知与订阅消息入队必须在同一事务内：否则会出现“通知有了但消息没发/反之”。
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`
UPDATE task_assignments
SET status=?,score=?,comment=?,return_reason=?,review_file_ids=?,reviewed_at=NOW(3),updated_at=NOW(3)
WHERE id=? AND status='submitted'`, status, scoreArg, comment, returnReason, reviewJSON, assignmentID)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			var exists int
			if err := tx.Raw("SELECT COUNT(*) FROM task_assignments WHERE id=?", assignmentID).Scan(&exists).Error; err != nil {
				return err
			}
			if exists == 0 {
				return biz.ErrAssignmentNotFound
			}
			return biz.ErrAlreadyReviewed
		}
		if err := tx.Exec(`
INSERT INTO notifications (id,guardian_id,student_id,kind,title,body,ref_type,ref_id,created_at)
SELECT UUID(),sg.guardian_id,a.student_id,?,?,?,'assignment',a.id,NOW(3)
FROM task_assignments a
JOIN student_guardians sg ON sg.student_id=a.student_id
JOIN guardians g ON g.id=sg.guardian_id
WHERE a.id=? AND g.status='active'`, kind, title, body, assignmentID).Error; err != nil {
			return err
		}
		var info struct {
			StudentID   string
			StudentName string
			TaskTitle   string
		}
		if err := tx.Raw(`
SELECT a.student_id AS student_id, s.name AS student_name, t.title AS task_title
FROM task_assignments a
JOIN students s ON s.id=a.student_id
JOIN tasks t ON t.id=a.task_id
WHERE a.id=?`, assignmentID).Scan(&info).Error; err != nil {
			return err
		}
		payload := map[string]string{"title": info.TaskTitle, "student": info.StudentName}
		if status == biz.AssignmentReturned {
			payload["reason"] = returnReason
			return enqueueDeliveries(tx, info.StudentID, kind,
				"/pages/portal/tasks/detail?id="+assignmentID, payload)
		}
		// 批改完成模板要求 number2（分数）必填；老师只写评语不打分时没有可渲染的分数，
		// 发送会被微信拒绝（47003 data.number2.value is empty）并白白消耗一次订阅额度。
		// 这种情况只保留站内通知，不创建订阅投递。
		if score == nil {
			return nil
		}
		payload["score"] = fmt.Sprintf("%.0f", *score)
		payload["comment"] = comment
		return enqueueDeliveries(tx, info.StudentID, kind,
			"/pages/portal/tasks/detail?id="+assignmentID, payload)
	})
}

func (r *TaskRepo) portalAssignments(ctx context.Context, guardianID, extra string, args ...any) ([]biz.TaskAssignment, error) {
	where := ` WHERE sg.guardian_id=? AND g.status='active' AND s.archived_at IS NULL`
	baseArgs := []any{guardianID}
	if extra != "" {
		where += " AND " + extra
		baseArgs = append(baseArgs, args...)
	}
	rows, err := r.db.WithContext(ctx).Raw(assignmentSelect+`
JOIN student_guardians sg ON sg.student_id=a.student_id
JOIN guardians g ON g.id=sg.guardian_id`+where+` ORDER BY t.published_at DESC, t.created_at DESC`, baseArgs...).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]biz.TaskAssignment, 0)
	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (r *TaskRepo) PortalTasks(ctx context.Context, guardianID string) ([]biz.TaskAssignment, error) {
	return r.portalAssignments(ctx, guardianID, "")
}

func (r *TaskRepo) PortalArchive(ctx context.Context, guardianID string) ([]biz.TaskAssignment, error) {
	return r.portalAssignments(ctx, guardianID, "a.status='reviewed'")
}

func (r *TaskRepo) PortalTask(ctx context.Context, guardianID, assignmentID string) (*biz.TaskAssignment, error) {
	list, err := r.portalAssignments(ctx, guardianID, "a.id=?", assignmentID)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, biz.ErrAssignmentNotFound
	}
	a := list[0]
	subs, err := r.submissionsByAssignment(ctx, assignmentID)
	if err != nil {
		return nil, err
	}
	a.History = subs
	if len(subs) > 0 {
		latest := subs[len(subs)-1]
		a.Submission = &latest
	}
	return &a, nil
}

func (r *TaskRepo) submissionsByAssignment(ctx context.Context, assignmentID string) ([]biz.Submission, error) {
	rows, err := r.db.WithContext(ctx).Raw(`
SELECT id,version,text_content,file_ids,submitted_at,is_late FROM submissions
WHERE assignment_id=? ORDER BY version`, assignmentID).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []biz.Submission{}
	for rows.Next() {
		var s biz.Submission
		var raw []byte
		var late bool
		if err := rows.Scan(&s.ID, &s.Version, &s.Text, &raw, &s.SubmittedAt, &late); err != nil {
			return nil, err
		}
		s.IsLate = late
		s.FileIDs = decodeFileIDs(raw)
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *TaskRepo) Submit(ctx context.Context, guardianID, assignmentID, text string, fileIDs []string) (*biz.Submission, error) {
	var sub *biz.Submission
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var status, taskStatus string
		var due sql.NullTime
		err := tx.Raw(`
SELECT a.status,t.status,t.due_at FROM task_assignments a
JOIN tasks t ON t.id=a.task_id
JOIN student_guardians sg ON sg.student_id=a.student_id
JOIN guardians g ON g.id=sg.guardian_id
JOIN students s ON s.id=a.student_id AND s.archived_at IS NULL
WHERE a.id=? AND sg.guardian_id=? AND g.status='active'
FOR UPDATE`, assignmentID, guardianID).Row().Scan(&status, &taskStatus, &due)
		if err == sql.ErrNoRows {
			return biz.ErrAssignmentNotFound
		}
		if err != nil {
			return err
		}
		if !biz.CanSubmitAssignment(taskStatus, status) {
			return biz.ErrTaskState
		}
		var next int
		if err := tx.Raw("SELECT COALESCE(MAX(version),0)+1 FROM submissions WHERE assignment_id=?", assignmentID).Scan(&next).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		late := due.Valid && now.After(due.Time)
		raw, _ := json.Marshal(fileIDs)
		id := biz.NewID()
		if err := tx.Exec(`
INSERT INTO submissions (id,assignment_id,version,text_content,file_ids,submitted_by,submitted_at,is_late)
VALUES (?,?,?,?,?,?,NOW(3),?)`, id, assignmentID, next, text, string(raw), guardianID, late).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
UPDATE task_assignments SET status='submitted',submitted_at=NOW(3),reviewed_at=NULL,score=NULL,comment='',return_reason='',updated_at=NOW(3)
WHERE id=?`, assignmentID).Error; err != nil {
			return err
		}
		var info struct {
			StaffID     string `gorm:"column:staff_id"`
			TaskTitle   string `gorm:"column:task_title"`
			StudentID   string `gorm:"column:student_id"`
			StudentName string `gorm:"column:student_name"`
		}
		if err := tx.Raw(`
SELECT t.created_by AS staff_id, t.title AS task_title, s.id AS student_id, s.name AS student_name
FROM task_assignments a
JOIN tasks t ON t.id=a.task_id
JOIN students s ON s.id=a.student_id
WHERE a.id=?`, assignmentID).Scan(&info).Error; err == nil && info.StaffID != "" {
			if err := tx.Exec(`
INSERT INTO staff_notifications (id,staff_id,student_id,kind,title,body,ref_type,ref_id,created_at)
VALUES (?,?,?,'assignment_submitted','学员提交了作业',?,?,?,NOW(3))`,
				biz.NewID(), info.StaffID, info.StudentID, info.StudentName+" 提交了《"+info.TaskTitle+"》", "assignment", assignmentID).Error; err != nil {
				return err
			}
		}
		sub = &biz.Submission{ID: id, Version: next, Text: text, FileIDs: fileIDs, SubmittedAt: now, IsLate: late}
		return nil
	})
	return sub, err
}

func (r *TaskRepo) ListTemplates(ctx context.Context) ([]biz.TaskTemplate, error) {
	var rows []struct {
		ID             string    `gorm:"column:id"`
		Title          string    `gorm:"column:title"`
		Description    string    `gorm:"column:description"`
		Type           string    `gorm:"column:type"`
		DueOffsetHours int       `gorm:"column:due_offset_hours"`
		CreatedBy      string    `gorm:"column:created_by"`
		CreatedAt      time.Time `gorm:"column:created_at"`
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT id,title,description,type,due_offset_hours,created_by,created_at
FROM task_templates ORDER BY created_at DESC LIMIT 100`).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]biz.TaskTemplate, 0, len(rows))
	for _, row := range rows {
		out = append(out, biz.TaskTemplate{
			ID: row.ID, Title: row.Title, Description: row.Description, Type: row.Type,
			DueOffsetHours: row.DueOffsetHours, CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt,
		})
	}
	return out, nil
}

func (r *TaskRepo) CreateTemplate(ctx context.Context, t *biz.TaskTemplate) error {
	return r.db.WithContext(ctx).Exec(`
INSERT INTO task_templates (id,title,description,type,due_offset_hours,created_by)
VALUES (?,?,?,?,?,?)`,
		t.ID, t.Title, t.Description, t.Type, t.DueOffsetHours, t.CreatedBy).Error
}

func (r *TaskRepo) UpdateTemplate(ctx context.Context, t *biz.TaskTemplate) error {
	res := r.db.WithContext(ctx).Exec(`
UPDATE task_templates SET title=?,description=?,type=?,due_offset_hours=? WHERE id=?`,
		t.Title, t.Description, t.Type, t.DueOffsetHours, t.ID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return biz.ErrTaskNotFound
	}
	var row struct {
		ID             string    `gorm:"column:id"`
		Title          string    `gorm:"column:title"`
		Description    string    `gorm:"column:description"`
		Type           string    `gorm:"column:type"`
		DueOffsetHours int       `gorm:"column:due_offset_hours"`
		CreatedBy      string    `gorm:"column:created_by"`
		CreatedAt      time.Time `gorm:"column:created_at"`
	}
	if err := r.db.WithContext(ctx).Raw(`
SELECT id,title,description,type,due_offset_hours,created_by,created_at
FROM task_templates WHERE id=?`, t.ID).Scan(&row).Error; err != nil {
		return err
	}
	t.Title, t.Description, t.Type = row.Title, row.Description, row.Type
	t.DueOffsetHours, t.CreatedBy, t.CreatedAt = row.DueOffsetHours, row.CreatedBy, row.CreatedAt
	return nil
}

func (r *TaskRepo) DeleteTemplate(ctx context.Context, id string) error {
	res := r.db.WithContext(ctx).Exec("DELETE FROM task_templates WHERE id=?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return biz.ErrTaskNotFound
	}
	return nil
}
