package biz

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	// ErrScheduleNotFound 课表记录不存在。
	ErrScheduleNotFound = errors.New("schedule not found")
	// ErrInvalidSchedule 课表参数不合法。
	ErrInvalidSchedule = errors.New("排课信息不合法")
	// ErrScheduleConflict 同一学员或老师在该时段已有课。
	ErrScheduleConflict = errors.New("schedule conflict")
	// ErrScheduleGradeMismatch 班课只能安排同年级学员。
	ErrScheduleGradeMismatch = errors.New("班课只能排同年级学员")
)

const (
	ScheduleAttendancePending = "pending"

	RatingExcellent = "excellent"
	RatingGood      = "good"
	RatingImprove   = "improve"

	ScheduleHomeworkPending   = "pending"
	ScheduleHomeworkSubmitted = "submitted"
	ScheduleHomeworkReviewed  = "reviewed"
)

// ScheduleHomework 是一节课上的作业条目。
type ScheduleHomework struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

// ExtraAttendance 是点名时补记的临时学员。
type ExtraAttendance struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	At     string `json:"at"`
}

// Schedule 是排课表里的一节课。
type Schedule struct {
	ID              string
	StudentID       string
	StudentName     string
	Grade           string
	Course          string
	CourseMode      string
	TeacherID       string
	TeacherName     string
	Date            string // YYYY-MM-DD
	StartTime       string // HH:MM
	EndTime         string // HH:MM
	Room            string
	Color           string
	Attendance      string
	Rating          string
	Note            string
	Photos          []string
	Homework        []ScheduleHomework
	ExtraAttendance []ExtraAttendance
	RemainingHours  float64
	LessonLedgerID  string
	ConsumedAt      *time.Time
	CreatedBy       string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// ScheduleTeacher 是排课表可选的老师。
type ScheduleTeacher struct {
	ID   string
	Name string
}

// ScheduleFilter 是周视图的查询条件。
type ScheduleFilter struct {
	From      string // YYYY-MM-DD
	To        string // YYYY-MM-DD
	TeacherID string
	StudentID string
	Course    string // 课程类型名称
	Group     string // 学员分组：class_active/one_on_one/intent/visitor
}

// CreateScheduleInput 新建一节课；RepeatWeeks >1 时按周重复。
type CreateScheduleInput struct {
	StudentID   string
	Course      string
	TeacherID   string
	Date        string
	StartTime   string
	EndTime     string
	Room        string
	Color       string
	RepeatWeeks int
}

// UpdateScheduleInput 更新一节课；nil 表示不改该字段。
type UpdateScheduleInput struct {
	Course          *string
	TeacherID       *string
	Date            *string
	StartTime       *string
	EndTime         *string
	Room            *string
	Color           *string
	Attendance      *string
	Rating          *string
	Note            *string
	Photos          *[]string
	Homework        *[]ScheduleHomework
	ExtraAttendance *[]ExtraAttendance
}

// ScheduleConsume 是点名扣课时的结果。
type ScheduleConsume struct {
	Consumed     bool
	LedgerID     string
	BalanceHours float64
	Reason       string
}

// ScheduleRepo 持久化课表。
type ScheduleRepo interface {
	List(ctx context.Context, f ScheduleFilter) ([]Schedule, error)
	Get(ctx context.Context, id string) (*Schedule, error)
	CreateMany(ctx context.Context, items []*Schedule) error
	Update(ctx context.Context, id string, in UpdateScheduleInput) error
	Delete(ctx context.Context, id string) error
	ListTeachers(ctx context.Context) ([]ScheduleTeacher, error)
	// HasConflict 判断同一学员，或同一老师在同一时段是否已有冲突课。
	// 班课允许同一老师、同一课程名在同一时段给多名学员上课。
	HasConflict(ctx context.Context, excludeID, studentID, teacherID, date, start, end, course string, classMode bool) (bool, error)
	// ConsumeLesson 在“已到”时幂等扣 1 课时；余额不足/过期时不扣，返回原因。
	ConsumeLesson(ctx context.Context, scheduleID, operatorID string) (*ScheduleConsume, error)
	// ListCourseTypes 返回全部课程类型。
	ListCourseTypes(ctx context.Context) ([]CourseType, error)
	// GetCourseType 返回单个课程类型。
	GetCourseType(ctx context.Context, id string) (*CourseType, error)
	// CourseTypeByName 按名称返回课程类型；不存在返回 ErrCourseTypeNotFound。
	CourseTypeByName(ctx context.Context, name string) (*CourseType, error)
	// CreateCourseType 新增课程类型。
	CreateCourseType(ctx context.Context, item *CourseType) error
	// DeleteCourseType 删除课程类型。
	DeleteCourseType(ctx context.Context, id string) error
	// StudentGrade 返回学员年级，用于班课同年级校验。
	StudentGrade(ctx context.Context, studentID string) (string, error)
}

// ScheduleUsecase 排课表用例。
type ScheduleUsecase struct {
	repo ScheduleRepo
}

// NewScheduleUsecase 构造排课用例。
func NewScheduleUsecase(repo ScheduleRepo) *ScheduleUsecase {
	return &ScheduleUsecase{repo: repo}
}

// List 返回时间范围内的课表。
func (uc *ScheduleUsecase) List(ctx context.Context, f ScheduleFilter) ([]Schedule, error) {
	from, err := time.Parse("2006-01-02", strings.TrimSpace(f.From))
	if err != nil {
		return nil, ErrInvalidSchedule
	}
	to, err := time.Parse("2006-01-02", strings.TrimSpace(f.To))
	if err != nil || to.Before(from) {
		return nil, ErrInvalidSchedule
	}
	if to.Sub(from) > 62*24*time.Hour {
		return nil, ErrInvalidSchedule
	}
	f.From = from.Format("2006-01-02")
	f.To = to.Format("2006-01-02")
	return uc.repo.List(ctx, f)
}

// Get 返回单节课。
func (uc *ScheduleUsecase) Get(ctx context.Context, id string) (*Schedule, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrInvalidSchedule
	}
	return uc.repo.Get(ctx, id)
}

// Create 新建一节课；RepeatWeeks>1 时按 7 天重复，返回本次创建的全部课程。
func (uc *ScheduleUsecase) Create(ctx context.Context, actor string, in CreateScheduleInput) ([]Schedule, error) {
	studentID := strings.TrimSpace(in.StudentID)
	course := strings.TrimSpace(in.Course)
	teacherID := strings.TrimSpace(in.TeacherID)
	room := strings.TrimSpace(in.Room)
	color := strings.TrimSpace(in.Color)
	if studentID == "" || course == "" || len([]rune(course)) > 64 || len([]rune(room)) > 64 {
		return nil, ErrInvalidSchedule
	}
	date, err := time.Parse("2006-01-02", strings.TrimSpace(in.Date))
	if err != nil {
		return nil, ErrInvalidSchedule
	}
	start, err := parseClock(in.StartTime)
	if err != nil {
		return nil, err
	}
	end, err := parseClock(in.EndTime)
	if err != nil || end <= start {
		return nil, ErrInvalidSchedule
	}
	repeat := in.RepeatWeeks
	if repeat == 0 {
		repeat = 1
	}
	if repeat < 1 || repeat > 8 {
		return nil, ErrInvalidSchedule
	}
	if color == "" {
		color = "teal"
	}
	mode, classMode, err := uc.courseMode(ctx, course)
	if err != nil {
		return nil, err
	}
	grade := ""
	if classMode {
		grade, err = uc.repo.StudentGrade(ctx, studentID)
		if err != nil {
			return nil, err
		}
	}
	items := make([]*Schedule, 0, repeat)
	for i := 0; i < repeat; i++ {
		day := date.AddDate(0, 0, 7*i).Format("2006-01-02")
		if classMode {
			bad, err := uc.classGradeConflict(ctx, "", teacherID, day, start, end, course, grade)
			if err != nil {
				return nil, err
			}
			if bad {
				return nil, ErrScheduleGradeMismatch
			}
		}
		conflict, err := uc.repo.HasConflict(ctx, "", studentID, teacherID, day, start, end, course, classMode)
		if err != nil {
			return nil, err
		}
		if conflict {
			return nil, ErrScheduleConflict
		}
		items = append(items, &Schedule{
			ID: NewID(), StudentID: studentID, Course: course, CourseMode: mode, TeacherID: teacherID,
			Date: day, StartTime: start, EndTime: end, Room: room, Color: color,
			Attendance: ScheduleAttendancePending, Photos: []string{},
			Homework: []ScheduleHomework{}, ExtraAttendance: []ExtraAttendance{},
			CreatedBy: actor,
		})
	}
	if err := uc.repo.CreateMany(ctx, items); err != nil {
		return nil, err
	}
	out := make([]Schedule, 0, len(items))
	for _, item := range items {
		got, err := uc.repo.Get(ctx, item.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, *got)
	}
	return out, nil
}

// Update 修改一节课；点名“已到”时幂等扣 1 课时。
func (uc *ScheduleUsecase) Update(ctx context.Context, actor, id string, in UpdateScheduleInput) (*Schedule, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrInvalidSchedule
	}
	cur, err := uc.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.Course != nil {
		v := strings.TrimSpace(*in.Course)
		if v == "" || len([]rune(v)) > 64 {
			return nil, ErrInvalidSchedule
		}
		in.Course = &v
	}
	if in.Room != nil {
		v := strings.TrimSpace(*in.Room)
		if len([]rune(v)) > 64 {
			return nil, ErrInvalidSchedule
		}
		in.Room = &v
	}
	if in.Date != nil {
		d, err := time.Parse("2006-01-02", strings.TrimSpace(*in.Date))
		if err != nil {
			return nil, ErrInvalidSchedule
		}
		v := d.Format("2006-01-02")
		in.Date = &v
	}
	if in.StartTime != nil {
		v, err := parseClock(*in.StartTime)
		if err != nil {
			return nil, err
		}
		in.StartTime = &v
	}
	if in.EndTime != nil {
		v, err := parseClock(*in.EndTime)
		if err != nil {
			return nil, err
		}
		in.EndTime = &v
	}
	if in.Photos != nil {
		v, err := validateSchedulePhotos(*in.Photos)
		if err != nil {
			return nil, err
		}
		in.Photos = &v
	}
	if in.Attendance != nil && !validScheduleAttendance(*in.Attendance) {
		return nil, ErrInvalidSchedule
	}
	if in.Rating != nil && !validRating(*in.Rating) {
		return nil, ErrInvalidSchedule
	}
	if in.Note != nil && len([]rune(*in.Note)) > 1000 {
		return nil, ErrInvalidSchedule
	}
	if in.Homework != nil {
		if len(*in.Homework) > 30 {
			return nil, ErrInvalidSchedule
		}
		for i := range *in.Homework {
			h := &(*in.Homework)[i]
			h.Title = strings.TrimSpace(h.Title)
			if h.Title == "" || len([]rune(h.Title)) > 120 {
				return nil, ErrInvalidSchedule
			}
			if h.ID == "" {
				h.ID = NewID()
			}
			if h.Status == "" {
				h.Status = ScheduleHomeworkPending
			}
			if h.Status != ScheduleHomeworkPending && h.Status != ScheduleHomeworkSubmitted && h.Status != ScheduleHomeworkReviewed {
				return nil, ErrInvalidSchedule
			}
		}
	}
	if in.ExtraAttendance != nil {
		if len(*in.ExtraAttendance) > 30 {
			return nil, ErrInvalidSchedule
		}
		for i := range *in.ExtraAttendance {
			e := &(*in.ExtraAttendance)[i]
			e.Name = strings.TrimSpace(e.Name)
			if e.Name == "" || len([]rune(e.Name)) > 64 {
				return nil, ErrInvalidSchedule
			}
			if !validScheduleAttendance(e.Status) || e.Status == ScheduleAttendancePending {
				return nil, ErrInvalidSchedule
			}
			if e.ID == "" {
				e.ID = NewID()
			}
		}
	}
	// 合并后校验时间与冲突：只改备注等字段时不额外查冲突。
	if in.Course != nil || in.Date != nil || in.StartTime != nil || in.EndTime != nil || in.TeacherID != nil {
		date, start, end := cur.Date, cur.StartTime, cur.EndTime
		teacherID := cur.TeacherID
		course := cur.Course
		if in.Course != nil {
			course = *in.Course
		}
		if in.Date != nil {
			date = *in.Date
		}
		if in.StartTime != nil {
			start = *in.StartTime
		}
		if in.EndTime != nil {
			end = *in.EndTime
		}
		if in.TeacherID != nil {
			teacherID = strings.TrimSpace(*in.TeacherID)
			in.TeacherID = &teacherID
		}
		if end <= start {
			return nil, ErrInvalidSchedule
		}
		_, classMode, err := uc.courseMode(ctx, course)
		if err != nil {
			return nil, err
		}
		if classMode {
			grade, err := uc.repo.StudentGrade(ctx, cur.StudentID)
			if err != nil {
				return nil, err
			}
			bad, err := uc.classGradeConflict(ctx, id, teacherID, date, start, end, course, grade)
			if err != nil {
				return nil, err
			}
			if bad {
				return nil, ErrScheduleGradeMismatch
			}
		}
		conflict, err := uc.repo.HasConflict(ctx, id, cur.StudentID, teacherID, date, start, end, course, classMode)
		if err != nil {
			return nil, err
		}
		if conflict {
			return nil, ErrScheduleConflict
		}
	}
	if in.Attendance != nil && *in.Attendance == "present" {
		if _, err := uc.repo.ConsumeLesson(ctx, id, actor); err != nil {
			return nil, err
		}
	}
	if err := uc.repo.Update(ctx, id, in); err != nil {
		return nil, err
	}
	return uc.repo.Get(ctx, id)
}

// Delete 删除一节课。
func (uc *ScheduleUsecase) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return ErrInvalidSchedule
	}
	return uc.repo.Delete(ctx, id)
}

// Teachers 返回可排课的老师。
func (uc *ScheduleUsecase) Teachers(ctx context.Context) ([]ScheduleTeacher, error) {
	return uc.repo.ListTeachers(ctx)
}

// classGradeConflict 检查同老师、同课程、同时段的班课是否已有其他年级学员。
func (uc *ScheduleUsecase) classGradeConflict(ctx context.Context, excludeID, teacherID, date, start, end, course, grade string) (bool, error) {
	if teacherID == "" || grade == "" {
		return false, nil
	}
	list, err := uc.repo.List(ctx, ScheduleFilter{From: date, To: date, TeacherID: teacherID})
	if err != nil {
		return false, err
	}
	for _, s := range list {
		if s.ID == excludeID || s.Course != course {
			continue
		}
		if s.StartTime < end && s.EndTime > start && s.Grade != "" && s.Grade != grade {
			return true, nil
		}
	}
	return false, nil
}

// courseMode 解析课程名对应的授课模式；类型被删除时按一对一处理（更保守）。
func (uc *ScheduleUsecase) courseMode(ctx context.Context, course string) (string, bool, error) {
	ct, err := uc.repo.CourseTypeByName(ctx, course)
	if err != nil {
		if errors.Is(err, ErrCourseTypeNotFound) {
			return CourseModeOneOnOne, false, nil
		}
		return "", false, err
	}
	if ct.Mode == CourseModeClass {
		return CourseModeClass, true, nil
	}
	return CourseModeOneOnOne, false, nil
}

// validateSchedulePhotos 校验云存储 fileID：最多 6 张、去重、禁止本地路径。
func validateSchedulePhotos(in []string) ([]string, error) {
	if len(in) > 6 {
		return nil, ErrInvalidSchedule
	}
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, raw := range in {
		v := strings.TrimSpace(raw)
		if v == "" || len(v) > 512 {
			return nil, ErrInvalidSchedule
		}
		if !strings.HasPrefix(v, "cloud://") && !strings.HasPrefix(v, "https://") {
			return nil, ErrInvalidSchedule
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out, nil
}

func parseClock(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	for _, layout := range []string{"15:04", "15:04:05"} {
		if t, err := time.Parse(layout, v); err == nil {
			return t.Format("15:04"), nil
		}
	}
	return "", ErrInvalidSchedule
}

func validScheduleAttendance(v string) bool {
	switch v {
	case ScheduleAttendancePending, AttendancePresent, AttendanceLeave, AttendanceAbsent:
		return true
	}
	return false
}

func validRating(v string) bool {
	switch v {
	case "", RatingExcellent, RatingGood, RatingImprove:
		return true
	}
	return false
}
