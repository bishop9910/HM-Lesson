package service

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	khttp "github.com/go-kratos/kratos/v3/transport/http"

	"github.com/bishop9910/hm-lesson/backend/internal/biz"
)

type recordingServiceDTO struct {
	ID            string `json:"id"`
	StudentID     string `json:"student_id"`
	StudentName   string `json:"student_name"`
	Name          string `json:"name"`
	StartAt       string `json:"start_at"`
	EndAt         string `json:"end_at"`
	Note          string `json:"note"`
	Status        string `json:"status"`
	RemainingDays int    `json:"remaining_days"`
	CreatedAt     string `json:"created_at"`
}

func toRecordingServiceDTO(s biz.RecordingService, now time.Time) recordingServiceDTO {
	d := recordingServiceDTO{
		ID: s.ID, StudentID: s.StudentID, StudentName: s.StudentName, Name: s.Name,
		StartAt: fmtUTC(s.StartAt), EndAt: fmtUTC(s.EndAt), Note: s.Note,
		Status: "ended", CreatedAt: fmtUTC(s.CreatedAt),
	}
	switch {
	case now.Before(s.StartAt):
		d.Status = "upcoming"
	case now.After(s.EndAt):
		d.Status = "ended"
	default:
		d.Status = "active"
	}
	if s.EndAt.After(now) {
		d.RemainingDays = int(s.EndAt.Sub(now).Hours()/24) + 1
	}
	return d
}

type recordingSubmissionDTO struct {
	ID           string   `json:"id"`
	StudentID    string   `json:"student_id"`
	StudentName  string   `json:"student_name"`
	GuardianName string   `json:"guardian_name"`
	Title        string   `json:"title"`
	Note         string   `json:"note"`
	FileIDs      []string `json:"file_ids"`
	Status       string   `json:"status"`
	Feedback     string   `json:"feedback"`
	Score        *int     `json:"score,omitempty"`
	ReviewedAt   *string  `json:"reviewed_at,omitempty"`
	CreatedAt    string   `json:"created_at"`
}

func toRecordingSubmissionDTO(s biz.RecordingSubmission) recordingSubmissionDTO {
	d := recordingSubmissionDTO{
		ID: s.ID, StudentID: s.StudentID, StudentName: s.StudentName,
		GuardianName: s.GuardianName, Title: s.Title, Note: s.Note,
		FileIDs: s.FileIDs, Status: s.Status, Feedback: s.Feedback, Score: s.Score,
		CreatedAt: fmtUTC(s.CreatedAt),
	}
	if d.FileIDs == nil {
		d.FileIDs = []string{}
	}
	if s.ReviewedAt != nil {
		v := fmtUTC(*s.ReviewedAt)
		d.ReviewedAt = &v
	}
	return d
}

type observationDTO struct {
	ID                string `json:"id"`
	StudentID         string `json:"student_id"`
	ObservedAt        string `json:"observed_at"`
	Category          string `json:"category"`
	Content           string `json:"content"`
	VisibleToGuardian bool   `json:"visible_to_guardian"`
	CreatedByName     string `json:"created_by_name"`
	CreatedAt         string `json:"created_at"`
}

func toObservationDTO(o biz.Observation) observationDTO {
	return observationDTO{
		ID: o.ID, StudentID: o.StudentID, ObservedAt: fmtUTC(o.ObservedAt),
		Category: o.Category, Content: o.Content, VisibleToGuardian: o.VisibleToGuardian,
		CreatedByName: o.CreatedByName, CreatedAt: fmtUTC(o.CreatedAt),
	}
}

func fmtUTC(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05Z") }

// parseDateTimeAny 接受 date 或 RFC3339；前端日期选择器只给 YYYY-MM-DD。
func parseDateTimeAny(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

func (s *Server) ListRecordingServices(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, false); err != nil {
		return err
	}
	items, err := s.learning.ListServices(ctx, ctx.Vars().Get("id"))
	if err != nil {
		return mapLearningError(ctx, err)
	}
	now := time.Now().UTC()
	out := make([]recordingServiceDTO, 0, len(items))
	for _, it := range items {
		out = append(out, toRecordingServiceDTO(it, now))
	}
	return ctx.JSON(http.StatusOK, map[string]any{"items": out})
}

// ListAllRecordingServices 教师端录播服务总览（按结束时间升序）。
func (s *Server) ListAllRecordingServices(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, false); err != nil {
		return err
	}
	items, err := s.learning.ListAllServices(ctx)
	if err != nil {
		return mapLearningError(ctx, err)
	}
	now := time.Now().UTC()
	out := make([]recordingServiceDTO, 0, len(items))
	for _, it := range items {
		out = append(out, toRecordingServiceDTO(it, now))
	}
	return ctx.JSON(http.StatusOK, map[string]any{"items": out})
}

type recordingServiceRequest struct {
	Name    string `json:"name"`
	StartAt string `json:"start_at"`
	EndAt   string `json:"end_at"`
	Note    string `json:"note"`
}

func (s *Server) CreateRecordingService(ctx khttp.Context) error {
	actor, err := s.requireStaff(ctx, true)
	if err != nil {
		return err
	}
	var req recordingServiceRequest
	if err := ctx.Bind(&req); err != nil {
		return fail(ctx, http.StatusBadRequest, "BAD_REQUEST", "请求格式错误")
	}
	start, ok1 := parseDateTimeAny(req.StartAt)
	end, ok2 := parseDateTimeAny(req.EndAt)
	if !ok1 || !ok2 {
		return fail(ctx, http.StatusBadRequest, "INVALID_TIME", "请填写开始与结束日期")
	}
	created, err := s.learning.CreateService(ctx, ctx.Vars().Get("id"), req.Name, start, end, req.Note, actor.ID)
	if err != nil {
		return mapLearningError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, map[string]any{"service": toRecordingServiceDTO(*created, time.Now().UTC())})
}

type updateRecordingServiceRequest struct {
	Name    *string `json:"name"`
	StartAt *string `json:"start_at"`
	EndAt   *string `json:"end_at"`
	Note    *string `json:"note"`
}

func (s *Server) UpdateRecordingService(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, true); err != nil {
		return err
	}
	var req updateRecordingServiceRequest
	if err := ctx.Bind(&req); err != nil {
		return fail(ctx, http.StatusBadRequest, "BAD_REQUEST", "请求格式错误")
	}
	in := biz.UpdateRecordingServiceInput{Name: req.Name, Note: req.Note}
	if req.StartAt != nil {
		t, ok := parseDateTimeAny(*req.StartAt)
		if !ok {
			return fail(ctx, http.StatusBadRequest, "INVALID_TIME", "开始日期格式错误")
		}
		in.StartAt = &t
	}
	if req.EndAt != nil {
		t, ok := parseDateTimeAny(*req.EndAt)
		if !ok {
			return fail(ctx, http.StatusBadRequest, "INVALID_TIME", "结束日期格式错误")
		}
		in.EndAt = &t
	}
	updated, err := s.learning.UpdateService(ctx, ctx.Vars().Get("id"), ctx.Vars().Get("sid"), in)
	if err != nil {
		return mapLearningError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]any{"service": toRecordingServiceDTO(*updated, time.Now().UTC())})
}

func (s *Server) DeleteRecordingService(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, true); err != nil {
		return err
	}
	if err := s.learning.DeleteService(ctx, ctx.Vars().Get("id"), ctx.Vars().Get("sid")); err != nil {
		return mapLearningError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]any{"ok": true})
}

// 录播练习/笔记：教师查看与反馈。

func (s *Server) ListRecordingSubmissions(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, false); err != nil {
		return err
	}
	page, _ := strconv.Atoi(ctx.Query().Get("page"))
	size, _ := strconv.Atoi(ctx.Query().Get("page_size"))
	items, total, err := s.learning.ListSubmissions(ctx, biz.SubmissionFilter{
		StudentID: ctx.Query().Get("student_id"), Status: ctx.Query().Get("status"),
		Page: page, PageSize: size,
	})
	if err != nil {
		return mapLearningError(ctx, err)
	}
	out := make([]recordingSubmissionDTO, 0, len(items))
	for _, it := range items {
		out = append(out, toRecordingSubmissionDTO(it))
	}
	return ctx.JSON(http.StatusOK, map[string]any{"items": out, "total": total})
}

type reviewSubmissionRequest struct {
	Status   string `json:"status"`
	Feedback string `json:"feedback"`
	Score    *int   `json:"score"`
}

func (s *Server) ReviewRecordingSubmission(ctx khttp.Context) error {
	actor, err := s.requireStaff(ctx, false)
	if err != nil {
		return err
	}
	var req reviewSubmissionRequest
	if err := ctx.Bind(&req); err != nil {
		return fail(ctx, http.StatusBadRequest, "BAD_REQUEST", "请求格式错误")
	}
	updated, err := s.learning.ReviewSubmission(ctx, ctx.Vars().Get("id"), actor.ID, req.Status, req.Feedback, req.Score)
	if err != nil {
		return mapLearningError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]any{"submission": toRecordingSubmissionDTO(*updated)})
}

// DeleteRecordingSubmission 教师端删除提交（含已反馈记录），用于清理误交/测试数据。
func (s *Server) DeleteRecordingSubmission(ctx khttp.Context) error {
	actor, err := s.requireStaff(ctx, false)
	if err != nil {
		return err
	}
	id := ctx.Vars().Get("id")
	if err := s.learning.DeleteSubmissionByStaff(ctx, id); err != nil {
		return mapLearningError(ctx, err)
	}
	s.ops.Record(ctx, actor, "recording.submission.delete", "recording_submission", id, "")
	return ctx.JSON(http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) PortalRecordingSubmissions(ctx khttp.Context) error {
	gid, err := s.requireGuardian(ctx)
	if err != nil {
		return err
	}
	page, _ := strconv.Atoi(ctx.Query().Get("page"))
	size, _ := strconv.Atoi(ctx.Query().Get("page_size"))
	items, total, err := s.learning.ListSubmissions(ctx, biz.SubmissionFilter{
		GuardianID: gid, StudentID: ctx.Query().Get("student_id"),
		Status: ctx.Query().Get("status"), Page: page, PageSize: size,
	})
	if err != nil {
		return mapLearningError(ctx, err)
	}
	out := make([]recordingSubmissionDTO, 0, len(items))
	for _, it := range items {
		out = append(out, toRecordingSubmissionDTO(it))
	}
	return ctx.JSON(http.StatusOK, map[string]any{"items": out, "total": total})
}

// PortalDeleteRecordingSubmission 家长撤回自己的待反馈提交；已反馈/已打回会返回 409。
func (s *Server) PortalDeleteRecordingSubmission(ctx khttp.Context) error {
	gid, err := s.requireGuardian(ctx)
	if err != nil {
		return err
	}
	if err := s.learning.DeleteSubmissionByGuardian(ctx, ctx.Vars().Get("id"), gid); err != nil {
		return mapLearningError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]any{"ok": true})
}

type portalSubmissionRequest struct {
	StudentID string   `json:"student_id"`
	Title     string   `json:"title"`
	Note      string   `json:"note"`
	FileIDs   []string `json:"file_ids"`
}

func (s *Server) PortalCreateRecordingSubmission(ctx khttp.Context) error {
	gid, err := s.requireGuardian(ctx)
	if err != nil {
		return err
	}
	var req portalSubmissionRequest
	if err := ctx.Bind(&req); err != nil {
		return fail(ctx, http.StatusBadRequest, "BAD_REQUEST", "请求格式错误")
	}
	if err := s.checkFiles(ctx, gid, "submissions", req.FileIDs, nil); err != nil {
		return err
	}
	created, err := s.learning.CreateSubmission(ctx, req.StudentID, gid, req.Title, req.Note, req.FileIDs)
	if err != nil {
		return mapLearningError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, map[string]any{"submission": toRecordingSubmissionDTO(*created)})
}

func (s *Server) PortalRecordingServices(ctx khttp.Context) error {
	gid, err := s.requireGuardian(ctx)
	if err != nil {
		return err
	}
	studentID := ctx.Query().Get("student_id")
	ok, err := s.learning.GuardianStudentOK(ctx, gid, studentID)
	if err != nil {
		return fail(ctx, http.StatusInternalServerError, "INTERNAL", "读取失败")
	}
	if !ok {
		return fail(ctx, http.StatusNotFound, "NOT_FOUND", "学员不存在")
	}
	items, err := s.learning.ListServices(ctx, studentID)
	if err != nil {
		return mapLearningError(ctx, err)
	}
	now := time.Now().UTC()
	out := make([]recordingServiceDTO, 0, len(items))
	for _, it := range items {
		out = append(out, toRecordingServiceDTO(it, now))
	}
	return ctx.JSON(http.StatusOK, map[string]any{"items": out})
}

// 学情时间线。

func (s *Server) ListObservations(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, false); err != nil {
		return err
	}
	includePrivate := ctx.Query().Get("scope") != "guardian"
	items, err := s.learning.ListObservations(ctx, ctx.Vars().Get("id"), includePrivate)
	if err != nil {
		return mapLearningError(ctx, err)
	}
	out := make([]observationDTO, 0, len(items))
	for _, it := range items {
		out = append(out, toObservationDTO(it))
	}
	return ctx.JSON(http.StatusOK, map[string]any{"items": out})
}

// PortalObservations 家长查看孩子可见的学情记录（课堂表现/作业分析等）。
func (s *Server) PortalObservations(ctx khttp.Context) error {
	gid, err := s.requireGuardian(ctx)
	if err != nil {
		return err
	}
	studentID := ctx.Vars().Get("id")
	ok, err := s.learning.GuardianStudentOK(ctx, gid, studentID)
	if err != nil {
		return fail(ctx, http.StatusInternalServerError, "INTERNAL", "读取失败")
	}
	if !ok {
		return fail(ctx, http.StatusNotFound, "NOT_FOUND", "学员不存在")
	}
	items, err := s.learning.ListObservations(ctx, studentID, false)
	if err != nil {
		return mapLearningError(ctx, err)
	}
	out := make([]observationDTO, 0, len(items))
	for _, it := range items {
		out = append(out, toObservationDTO(it))
	}
	return ctx.JSON(http.StatusOK, map[string]any{"items": out})
}

type createObservationRequest struct {
	ObservedAt        string `json:"observed_at"`
	Category          string `json:"category"`
	Content           string `json:"content"`
	VisibleToGuardian bool   `json:"visible_to_guardian"`
}

func (s *Server) CreateObservation(ctx khttp.Context) error {
	actor, err := s.requireStaff(ctx, false)
	if err != nil {
		return err
	}
	var req createObservationRequest
	if err := ctx.Bind(&req); err != nil {
		return fail(ctx, http.StatusBadRequest, "BAD_REQUEST", "请求格式错误")
	}
	observed, ok := parseDateTimeAny(req.ObservedAt)
	if !ok {
		observed = time.Now().UTC()
	}
	created, err := s.learning.CreateObservation(ctx, ctx.Vars().Get("id"), req.Category, req.Content, observed, req.VisibleToGuardian, actor.ID)
	if err != nil {
		return mapLearningError(ctx, err)
	}
	return ctx.JSON(http.StatusCreated, map[string]any{"observation": toObservationDTO(*created)})
}

type updateObservationRequest struct {
	ObservedAt        *string `json:"observed_at"`
	Category          *string `json:"category"`
	Content           *string `json:"content"`
	VisibleToGuardian *bool   `json:"visible_to_guardian"`
}

func (s *Server) UpdateObservation(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, false); err != nil {
		return err
	}
	var req updateObservationRequest
	if err := ctx.Bind(&req); err != nil {
		return fail(ctx, http.StatusBadRequest, "BAD_REQUEST", "请求格式错误")
	}
	in := biz.UpdateObservationInput{Category: req.Category, Content: req.Content, VisibleToGuardian: req.VisibleToGuardian}
	if req.ObservedAt != nil {
		t, ok := parseDateTimeAny(*req.ObservedAt)
		if !ok {
			return fail(ctx, http.StatusBadRequest, "INVALID_TIME", "时间格式错误")
		}
		in.ObservedAt = &t
	}
	updated, err := s.learning.UpdateObservation(ctx, ctx.Vars().Get("id"), ctx.Vars().Get("oid"), in)
	if err != nil {
		return mapLearningError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]any{"observation": toObservationDTO(*updated)})
}

func (s *Server) DeleteObservation(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, false); err != nil {
		return err
	}
	if err := s.learning.DeleteObservation(ctx, ctx.Vars().Get("id"), ctx.Vars().Get("oid")); err != nil {
		return mapLearningError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) HomeworkSummary(ctx khttp.Context) error {
	if _, err := s.requireStaff(ctx, false); err != nil {
		return err
	}
	sum, err := s.learning.Homework(ctx, ctx.Vars().Get("id"))
	if err != nil {
		return mapLearningError(ctx, err)
	}
	return ctx.JSON(http.StatusOK, homeworkSummaryJSON(sum))
}

func homeworkSummaryJSON(sum *biz.HomeworkSummary) map[string]any {
	recent := make([]map[string]any, 0, len(sum.Recent))
	for _, it := range sum.Recent {
		row := map[string]any{
			"assignment_id": it.AssignmentID, "task_id": it.TaskID, "title": it.Title,
			"type": it.Type, "status": it.Status, "comment": it.Comment, "is_late": it.IsLate,
		}
		if it.DueAt != nil {
			row["due_at"] = fmtUTC(*it.DueAt)
		}
		if it.SubmittedAt != nil {
			row["submitted_at"] = fmtUTC(*it.SubmittedAt)
		}
		if it.ReviewedAt != nil {
			row["reviewed_at"] = fmtUTC(*it.ReviewedAt)
		}
		if it.Score != nil {
			row["score"] = *it.Score
		}
		recent = append(recent, row)
	}
	return map[string]any{
		"total": sum.Total, "submitted": sum.Submitted, "reviewed": sum.Reviewed,
		"pending": sum.Pending, "overdue": sum.Overdue, "recent": recent,
	}
}

func mapLearningError(ctx khttp.Context, err error) error {
	switch {
	case errors.Is(err, biz.ErrInvalidLearning):
		return fail(ctx, http.StatusBadRequest, "INVALID_LEARNING", "参数不合法")
	case errors.Is(err, biz.ErrLearningForbidden):
		return fail(ctx, http.StatusForbidden, "FORBIDDEN", "无权访问该学员")
	case errors.Is(err, biz.ErrRecordingServiceNotFound):
		return fail(ctx, http.StatusNotFound, "RECORDING_SERVICE_NOT_FOUND", "录播服务期不存在")
	case errors.Is(err, biz.ErrRecordingSubmissionNotFound):
		return fail(ctx, http.StatusNotFound, "RECORDING_SUBMISSION_NOT_FOUND", "提交不存在")
	case errors.Is(err, biz.ErrRecordingSubmissionLocked):
		return fail(ctx, http.StatusConflict, "RECORDING_SUBMISSION_LOCKED", "已反馈的提交不能删除，如需删除请联系老师")
	case errors.Is(err, biz.ErrObservationNotFound):
		return fail(ctx, http.StatusNotFound, "OBSERVATION_NOT_FOUND", "学情记录不存在")
	default:
		return fail(ctx, http.StatusInternalServerError, "INTERNAL", "操作失败")
	}
}
