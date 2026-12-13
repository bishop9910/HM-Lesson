package biz

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	ErrRecordingServiceNotFound    = errors.New("录播服务期不存在")
	ErrRecordingSubmissionNotFound = errors.New("录播提交不存在")
	ErrRecordingSubmissionLocked   = errors.New("已反馈的提交不能删除")
	ErrObservationNotFound         = errors.New("学情记录不存在")
	ErrInvalidLearning             = errors.New("学习档案参数不合法")
	ErrLearningForbidden           = errors.New("无权访问该学员的学习档案")
)

// 录播服务期（ADR-033）：学员级手工登记，一个学员可以有多期。
type RecordingService struct {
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

// 录播练习/笔记自主提交（ADR-033），不写任务与课时流水。
type RecordingSubmission struct {
	ID           string
	StudentID    string
	StudentName  string
	GuardianID   string
	GuardianName string
	Title        string
	Note         string
	FileIDs      []string
	Status       string
	Feedback     string
	Score        *int
	ReviewedBy   string
	ReviewedAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type SubmissionFilter struct {
	StudentID  string
	GuardianID string
	Status     string
	Page       int
	PageSize   int
}

// 学情时间线（ADR-036）：默认仅老师可见，逐条控制家长可见。
type Observation struct {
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

type UpdateObservationInput struct {
	ObservedAt        *time.Time
	Category          *string
	Content           *string
	VisibleToGuardian *bool
}

type UpdateRecordingServiceInput struct {
	Name    *string
	StartAt *time.Time
	EndAt   *time.Time
	Note    *string
}

// 作业汇总：实时聚合 task_assignments + tasks，不建汇总表。
type HomeworkItem struct {
	AssignmentID string
	TaskID       string
	Title        string
	Type         string
	Status       string
	DueAt        *time.Time
	SubmittedAt  *time.Time
	ReviewedAt   *time.Time
	Score        *float64
	Comment      string
	IsLate       bool
}

type HomeworkSummary struct {
	Total     int
	Submitted int
	Reviewed  int
	Pending   int
	Overdue   int
	Recent    []HomeworkItem
}

var observationCategories = map[string]bool{
	"classroom": true, "study": true, "homework": true, "communication": true, "other": true,
}

var submissionStatuses = map[string]bool{
	"pending": true, "reviewed": true, "returned": true,
}

type LearningRepo interface {
	ListServices(ctx context.Context, studentID string) ([]RecordingService, error)
	ListAllServices(ctx context.Context) ([]RecordingService, error)
	CreateService(ctx context.Context, s *RecordingService) error
	UpdateService(ctx context.Context, studentID, id string, in UpdateRecordingServiceInput) (*RecordingService, error)
	DeleteService(ctx context.Context, studentID, id string) error

	ListSubmissions(ctx context.Context, f SubmissionFilter) ([]RecordingSubmission, int, error)
	CreateSubmission(ctx context.Context, s *RecordingSubmission) error
	ReviewSubmission(ctx context.Context, id, reviewerID, status, feedback string, score *int) (*RecordingSubmission, error)
	DeleteSubmission(ctx context.Context, id, guardianID string, onlyPending bool) error

	ListObservations(ctx context.Context, studentID string, includePrivate bool) ([]Observation, error)
	CreateObservation(ctx context.Context, o *Observation) error
	UpdateObservation(ctx context.Context, studentID, id string, in UpdateObservationInput) (*Observation, error)
	DeleteObservation(ctx context.Context, studentID, id string) error

	HomeworkSummary(ctx context.Context, studentID string) (*HomeworkSummary, error)

	// GuardianStudentOK 校验家长与学员的有效绑定（门户读服务期/学情用）。
	GuardianStudentOK(ctx context.Context, guardianID, studentID string) (bool, error)
}

type LearningUsecase struct {
	repo LearningRepo
	now  func() time.Time
}

func NewLearningUsecase(repo LearningRepo) *LearningUsecase {
	return &LearningUsecase{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func (uc *LearningUsecase) ListServices(ctx context.Context, studentID string) ([]RecordingService, error) {
	return uc.repo.ListServices(ctx, studentID)
}

// ListAllServices 教师端录播服务总览（按结束时间升序，临期在前）。
func (uc *LearningUsecase) ListAllServices(ctx context.Context) ([]RecordingService, error) {
	return uc.repo.ListAllServices(ctx)
}

func (uc *LearningUsecase) CreateService(ctx context.Context, studentID, name string, startAt, endAt time.Time, note, actorID string) (*RecordingService, error) {
	name = strings.TrimSpace(name)
	note = strings.TrimSpace(note)
	if studentID == "" || name == "" || len([]rune(name)) > 64 || len([]rune(note)) > 500 || startAt.IsZero() || endAt.IsZero() || !endAt.After(startAt) {
		return nil, ErrInvalidLearning
	}
	now := uc.now()
	s := &RecordingService{
		ID: NewID(), StudentID: studentID, Name: name,
		StartAt: startAt.UTC(), EndAt: endAt.UTC(), Note: note,
		CreatedBy: actorID, CreatedAt: now, UpdatedAt: now,
	}
	if err := uc.repo.CreateService(ctx, s); err != nil {
		return nil, err
	}
	return s, nil
}

func (uc *LearningUsecase) UpdateService(ctx context.Context, studentID, id string, in UpdateRecordingServiceInput) (*RecordingService, error) {
	if in.Name != nil {
		v := strings.TrimSpace(*in.Name)
		if v == "" || len([]rune(v)) > 64 {
			return nil, ErrInvalidLearning
		}
		in.Name = &v
	}
	if in.Note != nil {
		v := strings.TrimSpace(*in.Note)
		if len([]rune(v)) > 500 {
			return nil, ErrInvalidLearning
		}
		in.Note = &v
	}
	return uc.repo.UpdateService(ctx, studentID, id, in)
}

func (uc *LearningUsecase) DeleteService(ctx context.Context, studentID, id string) error {
	return uc.repo.DeleteService(ctx, studentID, id)
}

func (uc *LearningUsecase) ListSubmissions(ctx context.Context, f SubmissionFilter) ([]RecordingSubmission, int, error) {
	if f.Status != "" && !submissionStatuses[f.Status] {
		return nil, 0, ErrInvalidLearning
	}
	return uc.repo.ListSubmissions(ctx, f)
}

func (uc *LearningUsecase) CreateSubmission(ctx context.Context, studentID, guardianID, title, note string, fileIDs []string) (*RecordingSubmission, error) {
	title = strings.TrimSpace(title)
	note = strings.TrimSpace(note)
	if studentID == "" || title == "" || len([]rune(title)) > 64 || len([]rune(note)) > 1000 || len(fileIDs) > 9 {
		return nil, ErrInvalidLearning
	}
	cleaned := make([]string, 0, len(fileIDs))
	for _, f := range fileIDs {
		if f = strings.TrimSpace(f); f != "" {
			cleaned = append(cleaned, f)
		}
	}
	now := uc.now()
	s := &RecordingSubmission{
		ID: NewID(), StudentID: studentID, GuardianID: guardianID,
		Title: title, Note: note, FileIDs: cleaned, Status: "pending",
		CreatedAt: now, UpdatedAt: now,
	}
	if err := uc.repo.CreateSubmission(ctx, s); err != nil {
		return nil, err
	}
	return s, nil
}

func (uc *LearningUsecase) ReviewSubmission(ctx context.Context, id, reviewerID, status, feedback string, score *int) (*RecordingSubmission, error) {
	if !submissionStatuses[status] || status == "pending" {
		return nil, ErrInvalidLearning
	}
	feedback = strings.TrimSpace(feedback)
	if status == "returned" && feedback == "" {
		return nil, ErrInvalidLearning
	}
	if len([]rune(feedback)) > 1000 {
		return nil, ErrInvalidLearning
	}
	if score != nil && (*score < 0 || *score > 100) {
		return nil, ErrInvalidLearning
	}
	return uc.repo.ReviewSubmission(ctx, id, reviewerID, status, feedback, score)
}

// DeleteSubmissionByStaff 教师端删除提交（含已反馈记录），用于清理误交/测试数据。
func (uc *LearningUsecase) DeleteSubmissionByStaff(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return ErrInvalidLearning
	}
	return uc.repo.DeleteSubmission(ctx, id, "", false)
}

// DeleteSubmissionByGuardian 家长撤回自己的提交；已反馈/已打回的提交不允许删除。
func (uc *LearningUsecase) DeleteSubmissionByGuardian(ctx context.Context, id, guardianID string) error {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(guardianID) == "" {
		return ErrInvalidLearning
	}
	return uc.repo.DeleteSubmission(ctx, id, guardianID, true)
}

func (uc *LearningUsecase) ListObservations(ctx context.Context, studentID string, includePrivate bool) ([]Observation, error) {
	return uc.repo.ListObservations(ctx, studentID, includePrivate)
}

func (uc *LearningUsecase) CreateObservation(ctx context.Context, studentID, category, content string, observedAt time.Time, visible bool, actorID string) (*Observation, error) {
	category = strings.TrimSpace(category)
	content = strings.TrimSpace(content)
	if studentID == "" || !observationCategories[category] || content == "" || len([]rune(content)) > 2000 || observedAt.IsZero() {
		return nil, ErrInvalidLearning
	}
	now := uc.now()
	o := &Observation{
		ID: NewID(), StudentID: studentID, ObservedAt: observedAt.UTC(),
		Category: category, Content: content, VisibleToGuardian: visible,
		CreatedBy: actorID, CreatedAt: now, UpdatedAt: now,
	}
	if err := uc.repo.CreateObservation(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}

func (uc *LearningUsecase) UpdateObservation(ctx context.Context, studentID, id string, in UpdateObservationInput) (*Observation, error) {
	if in.Category != nil && !observationCategories[*in.Category] {
		return nil, ErrInvalidLearning
	}
	if in.Content != nil {
		v := strings.TrimSpace(*in.Content)
		if v == "" || len([]rune(v)) > 2000 {
			return nil, ErrInvalidLearning
		}
		in.Content = &v
	}
	return uc.repo.UpdateObservation(ctx, studentID, id, in)
}

func (uc *LearningUsecase) DeleteObservation(ctx context.Context, studentID, id string) error {
	return uc.repo.DeleteObservation(ctx, studentID, id)
}

func (uc *LearningUsecase) Homework(ctx context.Context, studentID string) (*HomeworkSummary, error) {
	return uc.repo.HomeworkSummary(ctx, studentID)
}

func (uc *LearningUsecase) GuardianStudentOK(ctx context.Context, guardianID, studentID string) (bool, error) {
	return uc.repo.GuardianStudentOK(ctx, guardianID, studentID)
}
