package biz

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeScheduleRepo struct {
	items        map[string]*Schedule
	courseTypes  map[string]*CourseType
	conflict     bool
	createdBatch [][]*Schedule
	updated      UpdateScheduleInput
	consumed     int
	studentGrade string
	listItems    []Schedule
}

func newFakeScheduleRepo() *fakeScheduleRepo {
	return &fakeScheduleRepo{items: map[string]*Schedule{}, courseTypes: map[string]*CourseType{}}
}

func (f *fakeScheduleRepo) List(context.Context, ScheduleFilter) ([]Schedule, error) {
	return f.listItems, nil
}

func (f *fakeScheduleRepo) Get(_ context.Context, id string) (*Schedule, error) {
	it, ok := f.items[id]
	if !ok {
		return nil, ErrScheduleNotFound
	}
	copy := *it
	return &copy, nil
}

func (f *fakeScheduleRepo) CreateMany(_ context.Context, items []*Schedule) error {
	f.createdBatch = append(f.createdBatch, items)
	for _, it := range items {
		copy := *it
		f.items[it.ID] = &copy
	}
	return nil
}

func (f *fakeScheduleRepo) Update(_ context.Context, id string, in UpdateScheduleInput) error {
	f.updated = in
	return nil
}

func (f *fakeScheduleRepo) Delete(context.Context, string) error { return nil }

func (f *fakeScheduleRepo) ListTeachers(context.Context) ([]ScheduleTeacher, error) {
	return nil, nil
}

func (f *fakeScheduleRepo) StudentGrade(context.Context, string) (string, error) {
	return f.studentGrade, nil
}

func (f *fakeScheduleRepo) HasConflict(context.Context, string, string, string, string, string, string, string, bool) (bool, error) {
	return f.conflict, nil
}

func (f *fakeScheduleRepo) ConsumeLesson(context.Context, string, string) (*ScheduleConsume, error) {
	f.consumed++
	return &ScheduleConsume{Consumed: true}, nil
}

func (f *fakeScheduleRepo) ListCourseTypes(context.Context) ([]CourseType, error) {
	out := make([]CourseType, 0, len(f.courseTypes))
	for _, it := range f.courseTypes {
		out = append(out, *it)
	}
	return out, nil
}

func (f *fakeScheduleRepo) GetCourseType(_ context.Context, id string) (*CourseType, error) {
	it, ok := f.courseTypes[id]
	if !ok {
		return nil, ErrCourseTypeNotFound
	}
	copy := *it
	return &copy, nil
}

func (f *fakeScheduleRepo) CourseTypeByName(_ context.Context, name string) (*CourseType, error) {
	for _, it := range f.courseTypes {
		if it.Name == name {
			copy := *it
			return &copy, nil
		}
	}
	return nil, ErrCourseTypeNotFound
}

func (f *fakeScheduleRepo) CreateCourseType(_ context.Context, item *CourseType) error {
	for _, existing := range f.courseTypes {
		if existing.Name == item.Name {
			return ErrCourseTypeExists
		}
	}
	copy := *item
	f.courseTypes[item.ID] = &copy
	return nil
}

func (f *fakeScheduleRepo) DeleteCourseType(_ context.Context, id string) error {
	if _, ok := f.courseTypes[id]; !ok {
		return ErrCourseTypeNotFound
	}
	delete(f.courseTypes, id)
	return nil
}

func TestCreateScheduleRepeatsWeekly(t *testing.T) {
	repo := newFakeScheduleRepo()
	uc := NewScheduleUsecase(repo)

	items, err := uc.Create(context.Background(), "staff-1", CreateScheduleInput{
		StudentID: "stu-1", Course: "数学", Date: "2026-12-07",
		StartTime: "19:00", EndTime: "20:30", RepeatWeeks: 3,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("want 3 items, got %d", len(items))
	}
	want := []string{"2026-12-07", "2026-12-14", "2026-12-21"}
	for i, item := range items {
		if item.Date != want[i] {
			t.Fatalf("item %d date = %s, want %s", i, item.Date, want[i])
		}
	}
	if len(repo.createdBatch) != 1 || len(repo.createdBatch[0]) != 3 {
		t.Fatalf("CreateMany calls = %d", len(repo.createdBatch))
	}
}

func TestCreateScheduleConflict(t *testing.T) {
	repo := newFakeScheduleRepo()
	repo.conflict = true
	uc := NewScheduleUsecase(repo)

	_, err := uc.Create(context.Background(), "staff-1", CreateScheduleInput{
		StudentID: "stu-1", Course: "数学", Date: "2026-12-07",
		StartTime: "19:00", EndTime: "20:30",
	})
	if !errors.Is(err, ErrScheduleConflict) {
		t.Fatalf("want ErrScheduleConflict, got %v", err)
	}
	if len(repo.createdBatch) != 0 {
		t.Fatal("must not create when conflict")
	}
}

func TestCreateClassScheduleRejectsDifferentGrade(t *testing.T) {
	repo := newFakeScheduleRepo()
	repo.courseTypes["ct-1"] = &CourseType{ID: "ct-1", Name: "物理班课", Mode: CourseModeClass}
	repo.studentGrade = "g1"
	repo.listItems = []Schedule{
		{ID: "old", StudentID: "stu-old", Course: "物理班课", TeacherID: "t1", Date: "2026-12-07", StartTime: "19:00", EndTime: "20:30", Grade: "g3"},
	}
	uc := NewScheduleUsecase(repo)

	_, err := uc.Create(context.Background(), "staff-1", CreateScheduleInput{
		StudentID: "stu-new", Course: "物理班课", TeacherID: "t1", Date: "2026-12-07",
		StartTime: "19:00", EndTime: "20:30",
	})
	if !errors.Is(err, ErrScheduleGradeMismatch) {
		t.Fatalf("want ErrScheduleGradeMismatch, got %v", err)
	}
	if len(repo.createdBatch) != 0 {
		t.Fatal("must not create mixed-grade class")
	}

	repo.studentGrade = "g3"
	if _, err := uc.Create(context.Background(), "staff-1", CreateScheduleInput{
		StudentID: "stu-new", Course: "物理班课", TeacherID: "t1", Date: "2026-12-07",
		StartTime: "19:00", EndTime: "20:30",
	}); err != nil {
		t.Fatalf("same grade should pass, got %v", err)
	}
}

func TestCreateScheduleRepeatRange(t *testing.T) {
	uc := NewScheduleUsecase(newFakeScheduleRepo())
	_, err := uc.Create(context.Background(), "staff-1", CreateScheduleInput{
		StudentID: "stu-1", Course: "数学", Date: "2026-12-07",
		StartTime: "19:00", EndTime: "20:30", RepeatWeeks: 9,
	})
	if !errors.Is(err, ErrInvalidSchedule) {
		t.Fatalf("want ErrInvalidSchedule, got %v", err)
	}
}

func TestUpdateSchedulePhotos(t *testing.T) {
	repo := newFakeScheduleRepo()
	repo.items["s1"] = &Schedule{
		ID: "s1", StudentID: "stu-1", Date: "2026-12-07",
		StartTime: "19:00", EndTime: "20:30", Attendance: ScheduleAttendancePending,
	}
	uc := NewScheduleUsecase(repo)

	bad := []string{"local/tmp.png"}
	if _, err := uc.Update(context.Background(), "staff-1", "s1", UpdateScheduleInput{Photos: &bad}); !errors.Is(err, ErrInvalidSchedule) {
		t.Fatalf("want ErrInvalidSchedule for local path, got %v", err)
	}

	dup := []string{"cloud://env/a.png", "cloud://env/a.png", "https://cdn/b.png"}
	if _, err := uc.Update(context.Background(), "staff-1", "s1", UpdateScheduleInput{Photos: &dup}); err != nil {
		t.Fatalf("valid photos: %v", err)
	}
	if got := len(*repo.updated.Photos); got != 2 {
		t.Fatalf("dedup photos = %d, want 2", got)
	}
}

func TestUpdateSchedulePresentConsumesOnce(t *testing.T) {
	repo := newFakeScheduleRepo()
	repo.items["s1"] = &Schedule{
		ID: "s1", StudentID: "stu-1", Date: "2026-12-07",
		StartTime: "19:00", EndTime: "20:30", Attendance: ScheduleAttendancePending,
	}
	uc := NewScheduleUsecase(repo)
	present := AttendancePresent

	if _, err := uc.Update(context.Background(), "staff-1", "s1", UpdateScheduleInput{Attendance: &present}); err != nil {
		t.Fatalf("mark present: %v", err)
	}
	if repo.consumed != 1 {
		t.Fatalf("consume calls = %d, want 1", repo.consumed)
	}
	// 非“已到”更新不应再次扣课时。
	note := "ok"
	if _, err := uc.Update(context.Background(), "staff-1", "s1", UpdateScheduleInput{Note: &note}); err != nil {
		t.Fatalf("update note: %v", err)
	}
	if repo.consumed != 1 {
		t.Fatalf("consume calls after note = %d, want 1", repo.consumed)
	}
}

func TestUpdateScheduleTimeConflict(t *testing.T) {
	repo := newFakeScheduleRepo()
	repo.items["s1"] = &Schedule{
		ID: "s1", StudentID: "stu-1", Date: "2026-12-07",
		StartTime: "19:00", EndTime: "20:30", Attendance: ScheduleAttendancePending,
	}
	uc := NewScheduleUsecase(repo)
	repo.conflict = true
	start := "21:00"
	end := "22:00"
	_, err := uc.Update(context.Background(), "staff-1", "s1", UpdateScheduleInput{StartTime: &start, EndTime: &end})
	if !errors.Is(err, ErrScheduleConflict) {
		t.Fatalf("want ErrScheduleConflict, got %v", err)
	}
}

func TestValidateSchedulePhotosLimit(t *testing.T) {
	photos := make([]string, 7)
	for i := range photos {
		photos[i] = "cloud://env/" + time.Duration(i).String() + ".png"
	}
	if _, err := validateSchedulePhotos(photos); !errors.Is(err, ErrInvalidSchedule) {
		t.Fatalf("want ErrInvalidSchedule, got %v", err)
	}
}

func TestCourseTypeCreateAndDelete(t *testing.T) {
	repo := newFakeScheduleRepo()
	uc := NewScheduleUsecase(repo)
	created, err := uc.CreateCourseType(context.Background(), "staff-1", " 数学一对一 ", "")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Name != "数学一对一" {
		t.Fatalf("unexpected name: %q", created.Name)
	}
	if created.Mode != CourseModeOneOnOne {
		t.Fatalf("unexpected mode: %q", created.Mode)
	}
	if _, err := uc.CreateCourseType(context.Background(), "staff-1", "数学一对一", ""); !errors.Is(err, ErrCourseTypeExists) {
		t.Fatalf("want ErrCourseTypeExists, got %v", err)
	}
	if _, err := uc.CreateCourseType(context.Background(), "staff-1", "  ", ""); !errors.Is(err, ErrInvalidCourseType) {
		t.Fatalf("want ErrInvalidCourseType, got %v", err)
	}
	if _, err := uc.CreateCourseType(context.Background(), "staff-1", "物理班", CourseModeClass); err != nil {
		t.Fatalf("create class: %v", err)
	}
	if _, err := uc.CreateCourseType(context.Background(), "staff-1", "坏模式", "group"); !errors.Is(err, ErrInvalidCourseType) {
		t.Fatalf("want ErrInvalidCourseType for bad mode, got %v", err)
	}
	if err := uc.DeleteCourseType(context.Background(), created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := uc.DeleteCourseType(context.Background(), created.ID); !errors.Is(err, ErrCourseTypeNotFound) {
		t.Fatalf("want ErrCourseTypeNotFound, got %v", err)
	}
}
