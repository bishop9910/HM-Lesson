package biz

import (
	"context"
	"errors"
	"testing"
)

// stubBindingCRM 覆盖邀请码加绑相关方法；其余接口由嵌入的 nil 占位。
type stubBindingCRM struct {
	CRMRepo
	previewCode    string
	previewGuard   string
	redeemCode     string
	redeemGuard    string
	unbindCalled   bool
	statusValue    string
	bindingListFor string
}

func (s *stubBindingCRM) PreviewBindingCode(_ context.Context, guardianID, code string) (*BindingPreview, error) {
	s.previewGuard, s.previewCode = guardianID, code
	return &BindingPreview{Student: Student{ID: "s-1", Name: "张子昂"}, AlreadyBound: false}, nil
}

func (s *stubBindingCRM) RedeemBindingCodeForGuardian(_ context.Context, guardianID, code string) (*BindingPreview, error) {
	s.redeemGuard, s.redeemCode = guardianID, code
	return &BindingPreview{Student: Student{ID: "s-1", Name: "张子昂"}, AlreadyBound: true}, nil
}

func (s *stubBindingCRM) ListStudentGuardians(_ context.Context, studentID string) ([]StudentGuardian, error) {
	s.bindingListFor = studentID
	return []StudentGuardian{{GuardianID: "g-1", Phone: "13800000000", Status: "active"}}, nil
}

func (s *stubBindingCRM) UnbindStudentGuardian(_ context.Context, studentID, guardianID, actorID string) error {
	s.unbindCalled = true
	return nil
}

func (s *stubBindingCRM) SetStudentGuardianStatus(_ context.Context, studentID, guardianID, status, actorID string) error {
	s.statusValue = status
	return nil
}

func (s *stubBindingCRM) ListBindingCodes(_ context.Context, studentID string) ([]BindingCodeRecord, error) {
	return []BindingCodeRecord{{Code: "123456", StudentID: studentID}}, nil
}

func TestPreviewBindingCodeValidatesInput(t *testing.T) {
	repo := &stubBindingCRM{}
	uc := NewCRMUsecase(repo, fakeHasher{})

	if _, err := uc.PreviewBindingCode(context.Background(), "", "123456"); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("empty guardian err = %v, want ErrInvalidCode", err)
	}
	if _, err := uc.PreviewBindingCode(context.Background(), "g-1", "12345"); !errors.Is(err, ErrInvalidCode) {
		t.Fatalf("short code err = %v, want ErrInvalidCode", err)
	}
	if repo.previewCode != "" {
		t.Fatalf("repo should not be called on invalid input")
	}

	preview, err := uc.PreviewBindingCode(context.Background(), "g-1", "123456")
	if err != nil {
		t.Fatalf("PreviewBindingCode: %v", err)
	}
	if preview.Student.ID != "s-1" || repo.previewGuard != "g-1" {
		t.Fatalf("preview = %+v, repo guard = %q", preview, repo.previewGuard)
	}
}

func TestRedeemBindingCodeForGuardianIdempotent(t *testing.T) {
	repo := &stubBindingCRM{}
	uc := NewCRMUsecase(repo, fakeHasher{})

	preview, err := uc.RedeemBindingCodeForGuardian(context.Background(), "g-1", "123456")
	if err != nil {
		t.Fatalf("RedeemBindingCodeForGuardian: %v", err)
	}
	if !preview.AlreadyBound {
		t.Fatalf("AlreadyBound = false, want true for repeat binding")
	}
	if repo.redeemGuard != "g-1" || repo.redeemCode != "123456" {
		t.Fatalf("repo args = %q/%q", repo.redeemGuard, repo.redeemCode)
	}
}

func TestStudentGuardianStatusValidation(t *testing.T) {
	repo := &stubBindingCRM{}
	uc := NewCRMUsecase(repo, fakeHasher{})
	actor := &Staff{ID: "staff-1"}

	if err := uc.SetStudentGuardianStatus(context.Background(), actor, "s-1", "g-1", "pending"); !errors.Is(err, ErrInvalidStudent) {
		t.Fatalf("invalid status err = %v, want ErrInvalidStudent", err)
	}
	if err := uc.SetStudentGuardianStatus(context.Background(), actor, "s-1", "g-1", "disabled"); err != nil {
		t.Fatalf("SetStudentGuardianStatus: %v", err)
	}
	if repo.statusValue != "disabled" {
		t.Fatalf("status = %q, want disabled", repo.statusValue)
	}
	if err := uc.SetStudentGuardianStatus(context.Background(), actor, "", "g-1", "active"); !errors.Is(err, ErrBindingNotFound) {
		t.Fatalf("empty student err = %v, want ErrBindingNotFound", err)
	}
}

func TestUnbindAndListBindingCodes(t *testing.T) {
	repo := &stubBindingCRM{}
	uc := NewCRMUsecase(repo, fakeHasher{})
	actor := &Staff{ID: "staff-1"}

	if err := uc.UnbindStudentGuardian(context.Background(), actor, "s-1", "g-1"); err != nil {
		t.Fatalf("UnbindStudentGuardian: %v", err)
	}
	if !repo.unbindCalled {
		t.Fatalf("repo UnbindStudentGuardian not called")
	}
	if err := uc.UnbindStudentGuardian(context.Background(), actor, "", "g-1"); !errors.Is(err, ErrBindingNotFound) {
		t.Fatalf("empty ids err = %v, want ErrBindingNotFound", err)
	}

	items, err := uc.ListBindingCodes(context.Background(), "s-1")
	if err != nil || len(items) != 1 {
		t.Fatalf("ListBindingCodes = %v, %v", items, err)
	}
	if _, err := uc.ListBindingCodes(context.Background(), ""); !errors.Is(err, ErrStudentNotFound) {
		t.Fatalf("empty student err = %v, want ErrStudentNotFound", err)
	}
}
