package service

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	khttp "github.com/go-kratos/kratos/v3/transport/http"

	"github.com/bishop9910/hm-lesson/backend/internal/biz"
	"github.com/bishop9910/hm-lesson/backend/pkg/token"
)

type portalCRM struct {
	biz.CRMRepo
}

func (portalCRM) PortalStudent(_ context.Context, gid, id string) (*biz.PortalStudent, error) {
	if gid != "guardian-a" || id != "child" {
		return nil, biz.ErrStudentNotFound
	}
	return &biz.PortalStudent{Student: biz.Student{ID: id}, BalanceHours: 3, PendingTasks: 2, UpcomingBookings: 1}, nil
}

func (portalCRM) Notifications(_ context.Context, gid, category string, all bool, offset, limit int) ([]biz.Notification, int, error) {
	if gid != "guardian-a" || limit != 20 {
		return nil, 0, biz.ErrGuardianNotFound
	}
	if !all {
		return []biz.Notification{}, 0, nil
	}
	if offset != 20 || category != "task" {
		return nil, 0, biz.ErrGuardianNotFound
	}
	at := time.Now()
	return []biz.Notification{{ID: "message", StudentID: "child", AssignmentID: "assignment", ReadAt: &at}}, 21, nil
}

func (portalCRM) MarkNotificationRead(_ context.Context, gid, id string) error {
	if gid != "guardian-a" || id != "message" {
		return biz.ErrGuardianNotFound
	}
	return nil
}

type portalBookingRepo struct{ biz.BookingRepo }

func (portalBookingRepo) PortalBookings(_ context.Context, gid, id string) ([]biz.Booking, error) {
	if gid != "guardian-a" || (id != "" && id != "child") {
		return nil, biz.ErrForbidden
	}
	return []biz.Booking{{ID: "booking", StudentID: id}}, nil
}

func TestPortalScope(t *testing.T) {
	issuer, err := token.NewIssuer(strings.Repeat("t", 32), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	raw, _, err := issuer.Issue("guardian-a", "guardian", "test", "jti")
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{tokens: issuer, crm: biz.NewCRMUsecase(portalCRM{}, nil), bookings: biz.NewBookingUsecase(portalBookingRepo{}, 1)}
	server := khttp.NewServer()
	router := server.Route("/portal")
	router.GET("/students/{id}", s.PortalStudent)
	router.GET("/bookings", s.PortalBookings)
	router.GET("/notifications", s.PortalNotifications)
	router.POST("/notifications/{id}/read", s.ReadNotification)
	for _, tc := range []struct {
		method, path string
		code         int
		fields       []string
	}{
		{"GET", "/students/child", 200, []string{`"balance_hours":3`, `"pending_tasks":2`, `"upcoming_bookings":1`}},
		{"GET", "/students/other", 404, nil},
		{"GET", "/bookings", 200, []string{`"id":"booking"`}},
		{"GET", "/bookings?student_id=child", 200, []string{`"student_id":"child"`}},
		{"GET", "/bookings?student_id=other", 404, nil},
		{"GET", "/notifications", 200, []string{`"total":0`}},
		{"GET", "/notifications?scope=all&page=2&category=task", 200, []string{`"total":21`, `"assignment_id":"assignment"`, `"read_at"`}},
		{"POST", "/notifications/message/read", 200, nil},
		{"POST", "/notifications/other/read", 404, nil},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/portal"+tc.path, nil)
			req.Header.Set("Authorization", "Bearer "+raw)
			w := httptest.NewRecorder()
			server.ServeHTTP(w, req)
			if w.Code != tc.code {
				t.Fatalf("status %d, want %d: %s", w.Code, tc.code, w.Body)
			}
			if tc.code == 200 && !json.Valid(w.Body.Bytes()) {
				t.Fatalf("invalid response: %s", w.Body)
			}
			for _, field := range tc.fields {
				if !strings.Contains(w.Body.String(), field) {
					t.Errorf("missing %s in %s", field, w.Body)
				}
			}
		})
	}
}
