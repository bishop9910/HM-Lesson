package biz

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"strings"
	"testing"
	"time"
)

type uploadBytes []byte

func (b uploadBytes) ReadObject(context.Context, string, int64) ([]byte, error) { return b, nil }

func TestUploadPolicy(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	u := NewUploads("cloud://env", strings.Repeat("k", 32), uploadBytes(buf.Bytes()))
	key, err := u.Issue("a", "submissions", "png")
	if err != nil {
		t.Fatal(err)
	}
	id := "cloud://env.bucket/" + key
	for _, tc := range []struct {
		actor, id string
		allowed   bool
	}{
		{"a", id, true}, {"b", id, false}, {"a", id + ".png", false}, {"a", strings.Replace(id, "env.", "other.", 1), false}, {"a", "https://other", false},
	} {
		err := u.Check(context.Background(), tc.actor, "submissions", []string{tc.id})
		if (err == nil) != tc.allowed {
			t.Fatalf("actor %s, allowed %v, error %v", tc.actor, tc.allowed, err)
		}
	}
	if _, err := u.Issue("a", "submissions", "pdf"); err == nil {
		t.Fatal("image endpoint accepted pdf")
	}
	if validContent("jpg", buf.Bytes()) || validContent("png", buf.Bytes()[:30]) || validContent("pdf", []byte("fake")) {
		t.Fatal("invalid content accepted")
	}
}

func TestConsumeHoursLimits(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		status  string
		balance float64
		until   time.Time
		ok      bool
	}{
		{LessonActive, 1, time.Time{}, true}, {LessonActive, 0.5, time.Time{}, false}, {LessonExpired, 4, time.Time{}, false},
		{LessonActive, 1, now.Add(-time.Hour), false}, {LessonActive, 2, now.Add(time.Hour), true},
	} {
		if CanConsumeHours(tc.status, tc.balance, 1, tc.until, now) != tc.ok {
			t.Fatalf("failed %+v", tc)
		}
	}
}

type reversalRepo struct {
	LessonRepo
	entry *LedgerEntry
}

func (r *reversalRepo) ApplyLedger(_ context.Context, e *LedgerEntry) (*LessonAccount, error) {
	r.entry = e
	return &LessonAccount{}, nil
}

func TestReversalPolicy(t *testing.T) {
	repo := &reversalRepo{}
	uc := NewLessonUsecase(repo)
	for _, staff := range []*Staff{nil, {Role: RoleAssistant}} {
		if _, err := uc.Reverse(context.Background(), staff, "s", "l", "reason"); !errors.Is(err, ErrForbidden) {
			t.Fatal(err)
		}
	}
	if _, err := uc.Reverse(context.Background(), &Staff{ID: "sys", Role: RoleOwner, Hidden: true}, "s", "l", "reason"); err != nil {
		t.Fatalf("hidden owner should reverse: %v", err)
	}
	repo.entry = nil
	actor := &Staff{ID: "a", Role: RoleOwner}
	if _, err := uc.Reverse(context.Background(), actor, "s", "l", " "); !errors.Is(err, ErrInvalidLedger) {
		t.Fatal(err)
	}
	if repo.entry != nil {
		t.Fatal("rejected request reached repo")
	}
	if _, err := uc.Reverse(context.Background(), actor, "s", "l", " reason "); err != nil {
		t.Fatal(err)
	}
	if e := repo.entry; e.RefType != "reversal" || e.RefID != "l" || e.OperatorID != "a" || e.Type != LedgerRefund || e.Reason != "reason" {
		t.Fatalf("bad reversal %+v", e)
	}
}
