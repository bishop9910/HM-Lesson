package biz

import (
	"context"
	"errors"
	"testing"
)

type followAccessRepo struct {
	CRMRepo
}

func (followAccessRepo) ListFollowUps(context.Context, string, int) ([]FollowUp, error) {
	return []FollowUp{{Content: "follow"}}, nil
}

func TestFollowAccess(t *testing.T) {
	uc := &CRMUsecase{repo: followAccessRepo{}}
	for _, tc := range []struct {
		name    string
		staff   *Staff
		allowed bool
	}{
		{"owner", &Staff{Role: RoleOwner}, true},
		{"assistant", &Staff{Role: RoleAssistant}, false},
		{"system", &Staff{Role: RoleOwner, Hidden: true}, false},
		{"anonymous", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := uc.ListFollowUps(context.Background(), tc.staff, "student", 50)
			if tc.allowed {
				if err != nil || len(rows) != 1 {
					t.Fatalf("owner rows=%d err=%v", len(rows), err)
				}
				return
			}
			if !errors.Is(err, ErrForbidden) || len(rows) != 0 {
				t.Fatal("expected read denial")
			}
			_, err = uc.AddFollowUp(context.Background(), tc.staff, "student", "wechat", "follow", "", "", nil)
			if !errors.Is(err, ErrForbidden) {
				t.Fatal("expected write denial")
			}
		})
	}
}
