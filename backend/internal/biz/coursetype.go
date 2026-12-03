package biz

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	// ErrCourseTypeNotFound 课程类型不存在。
	ErrCourseTypeNotFound = errors.New("course type not found")
	// ErrCourseTypeExists 课程类型名称重复。
	ErrCourseTypeExists = errors.New("course type exists")
	// ErrInvalidCourseType 课程类型参数不合法。
	ErrInvalidCourseType = errors.New("课程类型不合法")
)

// CourseType 是排课表可选的课程类型，由 owner 维护。
type CourseType struct {
	ID        string
	Name      string
	SortOrder int
	CreatedBy string
	CreatedAt time.Time
}

// CourseTypes 返回全部课程类型（按排序、名称）。
func (uc *ScheduleUsecase) CourseTypes(ctx context.Context) ([]CourseType, error) {
	return uc.repo.ListCourseTypes(ctx)
}

// CreateCourseType 新增课程类型（仅 service 层 owner 可调用）。
func (uc *ScheduleUsecase) CreateCourseType(ctx context.Context, actor, name string) (*CourseType, error) {
	v := strings.TrimSpace(name)
	if v == "" || len([]rune(v)) > 32 {
		return nil, ErrInvalidCourseType
	}
	item := &CourseType{ID: NewID(), Name: v, CreatedBy: actor}
	if err := uc.repo.CreateCourseType(ctx, item); err != nil {
		return nil, err
	}
	got, err := uc.repo.GetCourseType(ctx, item.ID)
	if err != nil {
		return nil, err
	}
	return got, nil
}

// DeleteCourseType 删除课程类型；已排课程保留原课程名，前端显示为未知课程。
func (uc *ScheduleUsecase) DeleteCourseType(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return ErrInvalidCourseType
	}
	return uc.repo.DeleteCourseType(ctx, id)
}
