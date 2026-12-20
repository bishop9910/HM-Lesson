package service

import (
	"errors"
	"net/http"
	"time"

	khttp "github.com/go-kratos/kratos/v3/transport/http"

	"github.com/bishop9910/hm-lesson/backend/internal/biz"
)

type scheduleDTO struct {
	ID              string                 `json:"id"`
	StudentID       string                 `json:"student_id"`
	StudentName     string                 `json:"student_name"`
	Grade           string                 `json:"grade"`
	Course          string                 `json:"course"`
	CourseMode      string                 `json:"course_mode"`
	TeacherID       string                 `json:"teacher_id"`
	TeacherName     string                 `json:"teacher_name"`
	Date            string                 `json:"date"`
	StartTime       string                 `json:"start_time"`
	EndTime         string                 `json:"end_time"`
	Room            string                 `json:"room"`
	Color           string                 `json:"color"`
	Attendance      string                 `json:"attendance"`
	Rating          string                 `json:"rating"`
	Note            string                 `json:"note"`
	Photos          []string               `json:"photos"`
	Homework        []biz.ScheduleHomework `json:"homework"`
	ExtraAttendance []biz.ExtraAttendance  `json:"extra_attendance"`
	RemainingHours  float64                `json:"remaining_hours"`
	Consumed        bool                   `json:"consumed"`
	ConsumeNote     string                 `json:"consume_note,omitempty"`
	ConsumedAt      string                 `json:"consumed_at,omitempty"`
}

func toScheduleDTO(s biz.Schedule) scheduleDTO {
	photos := s.Photos
	if photos == nil {
		photos = []string{}
	}
	homework := s.Homework
	if homework == nil {
		homework = []biz.ScheduleHomework{}
	}
	extra := s.ExtraAttendance
	if extra == nil {
		extra = []biz.ExtraAttendance{}
	}
	consumedAt := ""
	if s.ConsumedAt != nil {
		consumedAt = s.ConsumedAt.UTC().Format(time.RFC3339)
	}
	consumed := s.LessonLedgerID != ""
	consumeNote := ""
	if s.Attendance == biz.AttendancePresent && !consumed {
		consumeNote = "未扣课时（余额不足或账户已过期）"
	}
	return scheduleDTO{
		ID: s.ID, StudentID: s.StudentID, StudentName: s.StudentName, Grade: s.Grade,
		Course: s.Course, CourseMode: s.CourseMode, TeacherID: s.TeacherID, TeacherName: s.TeacherName,
		Date: s.Date, StartTime: s.StartTime, EndTime: s.EndTime, Room: s.Room,
		Color: s.Color, Attendance: s.Attendance, Rating: s.Rating, Note: s.Note,
		Photos: photos, Homework: homework, ExtraAttendance: extra,
		RemainingHours: s.RemainingHours, Consumed: consumed,
		ConsumeNote: consumeNote, ConsumedAt: consumedAt,
	}
}

var scheduleCST = time.FixedZone("CST", 8*3600)

func currentWeekRange(now time.Time) (string, string) {
	local := now.In(scheduleCST)
	offset := (int(local.Weekday()) + 6) % 7
	monday := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, scheduleCST).AddDate(0, 0, -offset)
	return monday.Format("2006-01-02"), monday.AddDate(0, 0, 6).Format("2006-01-02")
}

func (s *Server) ListSchedules(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, false); err != nil {
		return err
	}
	from := ctx.Query().Get("from")
	to := ctx.Query().Get("to")
	if from == "" || to == "" {
		from, to = currentWeekRange(time.Now())
	}
	items, err := s.schedules.List(ctx, biz.ScheduleFilter{
		From: from, To: to,
		TeacherID: ctx.Query().Get("teacher_id"),
		StudentID: ctx.Query().Get("student_id"),
		Course:    ctx.Query().Get("course"),
		Group:     ctx.Query().Get("group"),
	})
	if err != nil {
		return mapScheduleError(ctx, err)
	}
	out := make([]scheduleDTO, 0, len(items))
	for _, it := range items {
		out = append(out, toScheduleDTO(it))
	}
	return ctx.JSON(http.StatusOK, map[string]any{"items": out})
}

// PortalSchedules 家长只读周课表：按学员返回课程安排，不再走预约。
func (s *Server) PortalSchedules(ctx khttp.Context) error {
	gid, err := s.requireGuardian(ctx)
	if err != nil {
		return err
	}
	studentID := ctx.Query().Get("student_id")
	if studentID == "" {
		return fail(ctx, http.StatusBadRequest, "INVALID_STUDENT", "缺少学员")
	}
	ok, err := s.learning.GuardianStudentOK(ctx, gid, studentID)
	if err != nil {
		return fail(ctx, http.StatusInternalServerError, "INTERNAL", "读取失败")
	}
	if !ok {
		return fail(ctx, http.StatusNotFound, "NOT_FOUND", "学员不存在")
	}
	from := ctx.Query().Get("from")
	to := ctx.Query().Get("to")
	if from == "" || to == "" {
		from, to = currentWeekRange(time.Now())
	}
	items, err := s.schedules.List(ctx, biz.ScheduleFilter{From: from, To: to, StudentID: studentID})
	if err != nil {
		return mapScheduleError(ctx, err)
	}
	out := make([]scheduleDTO, 0, len(items))
	for _, it := range items {
		out = append(out, toScheduleDTO(it))
	}
	return ctx.JSON(http.StatusOK, map[string]any{"items": out})
}

func (s *Server) GetSchedule(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, false); err != nil {
		return err
	}
	item, err := s.schedules.Get(ctx, ctx.Vars().Get("id"))
	if err != nil {
		return mapScheduleError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]any{"schedule": toScheduleDTO(*item)})
}

type scheduleTeacherDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s *Server) ListScheduleTeachers(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, false); err != nil {
		return err
	}
	items, err := s.schedules.Teachers(ctx)
	if err != nil {
		return mapScheduleError(ctx, err)
	}
	out := make([]scheduleTeacherDTO, 0, len(items))
	for _, it := range items {
		out = append(out, scheduleTeacherDTO{ID: it.ID, Name: it.Name})
	}
	return ctx.JSON(http.StatusOK, map[string]any{"items": out})
}

type createScheduleRequest struct {
	StudentID   string `json:"student_id"`
	Course      string `json:"course"`
	TeacherID   string `json:"teacher_id"`
	Date        string `json:"date"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
	Room        string `json:"room"`
	Color       string `json:"color"`
	RepeatWeeks int    `json:"repeat_weeks"`
}

func (s *Server) CreateSchedule(ctx khttp.Context) error {
	actor, err := s.requireStaff(ctx, false)
	if err != nil {
		return err
	}
	var req createScheduleRequest
	if err := ctx.Bind(&req); err != nil {
		return fail(ctx, http.StatusBadRequest, "BAD_REQUEST", "请求格式错误")
	}
	created, err := s.schedules.Create(ctx, actor.ID, biz.CreateScheduleInput{
		StudentID: req.StudentID, Course: req.Course, TeacherID: req.TeacherID,
		Date: req.Date, StartTime: req.StartTime, EndTime: req.EndTime,
		Room: req.Room, Color: req.Color, RepeatWeeks: req.RepeatWeeks,
	})
	if err != nil {
		return mapScheduleError(ctx, err)
	}
	out := make([]scheduleDTO, 0, len(created))
	for _, item := range created {
		out = append(out, toScheduleDTO(item))
	}
	return ctx.JSON(http.StatusCreated, map[string]any{"items": out, "created": len(out)})
}

type updateScheduleRequest struct {
	Course          *string                 `json:"course"`
	TeacherID       *string                 `json:"teacher_id"`
	Date            *string                 `json:"date"`
	StartTime       *string                 `json:"start_time"`
	EndTime         *string                 `json:"end_time"`
	Room            *string                 `json:"room"`
	Color           *string                 `json:"color"`
	Attendance      *string                 `json:"attendance"`
	Rating          *string                 `json:"rating"`
	Note            *string                 `json:"note"`
	Photos          *[]string               `json:"photos"`
	Homework        *[]biz.ScheduleHomework `json:"homework"`
	ExtraAttendance *[]biz.ExtraAttendance  `json:"extra_attendance"`
}

func (s *Server) UpdateSchedule(ctx khttp.Context) error {
	actor, err := s.requireStaff(ctx, false)
	if err != nil {
		return err
	}
	var req updateScheduleRequest
	if err := ctx.Bind(&req); err != nil {
		return fail(ctx, http.StatusBadRequest, "BAD_REQUEST", "请求格式错误")
	}
	if req.Photos != nil && len(*req.Photos) > 0 {
		previous, err := s.schedules.Get(ctx, ctx.Vars().Get("id"))
		if err != nil {
			return mapScheduleError(ctx, err)
		}
		if err := s.checkFiles(ctx, actor.ID, "submissions", *req.Photos, previous.Photos); err != nil {
			return err
		}
	}
	updated, err := s.schedules.Update(ctx, actor.ID, ctx.Vars().Get("id"), biz.UpdateScheduleInput{
		Course: req.Course, TeacherID: req.TeacherID, Date: req.Date,
		StartTime: req.StartTime, EndTime: req.EndTime, Room: req.Room,
		Color: req.Color, Attendance: req.Attendance, Rating: req.Rating,
		Note: req.Note, Photos: req.Photos, Homework: req.Homework,
		ExtraAttendance: req.ExtraAttendance,
	})
	if err != nil {
		return mapScheduleError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]any{"schedule": toScheduleDTO(*updated)})
}

func (s *Server) DeleteSchedule(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, false); err != nil {
		return err
	}
	if err := s.schedules.Delete(ctx, ctx.Vars().Get("id")); err != nil {
		return mapScheduleError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]any{"status": "ok"})
}

type courseTypeDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Mode      string `json:"mode"`
	SortOrder int    `json:"sort_order"`
}

func (s *Server) ListCourseTypes(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, false); err != nil {
		return err
	}
	items, err := s.schedules.CourseTypes(ctx)
	if err != nil {
		return mapScheduleError(ctx, err)
	}
	out := make([]courseTypeDTO, 0, len(items))
	for _, it := range items {
		out = append(out, courseTypeDTO{ID: it.ID, Name: it.Name, Mode: it.Mode, SortOrder: it.SortOrder})
	}
	return ctx.JSON(http.StatusOK, map[string]any{"items": out})
}

type createCourseTypeRequest struct {
	Name string `json:"name"`
	Mode string `json:"mode"`
}

func (s *Server) CreateCourseType(ctx khttp.Context) error {
	staff, err := s.requireStaff(ctx, true)
	if err != nil {
		return err
	}
	var req createCourseTypeRequest
	if err := ctx.Bind(&req); err != nil {
		return fail(ctx, http.StatusBadRequest, "BAD_REQUEST", "请求格式错误")
	}
	item, err := s.schedules.CreateCourseType(ctx, staff.ID, req.Name, req.Mode)
	if err != nil {
		return mapScheduleError(ctx, err)
	}
	s.ops.Record(ctx, staff, "course_type.create", "course_type", item.ID, `{"ok":true}`)
	return ctx.JSON(http.StatusCreated, map[string]any{
		"course_type": courseTypeDTO{ID: item.ID, Name: item.Name, Mode: item.Mode, SortOrder: item.SortOrder},
	})
}

func (s *Server) DeleteCourseType(ctx khttp.Context) error {
	staff, err := s.requireStaff(ctx, true)
	if err != nil {
		return err
	}
	id := ctx.Vars().Get("id")
	if err := s.schedules.DeleteCourseType(ctx, id); err != nil {
		return mapScheduleError(ctx, err)
	}
	s.ops.Record(ctx, staff, "course_type.delete", "course_type", id, `{"ok":true}`)
	return ctx.JSON(http.StatusOK, map[string]any{"status": "ok"})
}

func mapScheduleError(ctx khttp.Context, err error) error {
	switch {
	case errors.Is(err, biz.ErrScheduleNotFound):
		return fail(ctx, http.StatusNotFound, "SCHEDULE_NOT_FOUND", "课程不存在")
	case errors.Is(err, biz.ErrLessonAlreadyCharged):
		return fail(ctx, 409, "LESSON_ALREADY_CHARGED", "同一时段已有消课流水，请核对记录")
	case errors.Is(err, biz.ErrScheduleConflict):
		return fail(ctx, http.StatusConflict, "SCHEDULE_CONFLICT", "该学员或老师在这个时间段已有课")
	case errors.Is(err, biz.ErrScheduleGradeMismatch):
		return fail(ctx, http.StatusConflict, "SCHEDULE_GRADE_MISMATCH", "班课只能排同年级学员，请先检查这个时段已有学员的年级")
	case errors.Is(err, biz.ErrInvalidSchedule):
		return fail(ctx, http.StatusBadRequest, "INVALID_SCHEDULE", "排课参数不合法")
	case errors.Is(err, biz.ErrCourseTypeNotFound):
		return fail(ctx, http.StatusNotFound, "COURSE_TYPE_NOT_FOUND", "课程类型不存在")
	case errors.Is(err, biz.ErrCourseTypeExists):
		return fail(ctx, http.StatusConflict, "COURSE_TYPE_EXISTS", "课程类型已存在")
	case errors.Is(err, biz.ErrInvalidCourseType):
		return fail(ctx, http.StatusBadRequest, "INVALID_COURSE_TYPE", "课程类型不合法")
	default:
		return fail(ctx, http.StatusInternalServerError, "INTERNAL", "排课操作失败")
	}
}
