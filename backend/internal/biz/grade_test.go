package biz

import "testing"

func TestNormalizeGrade(t *testing.T) {
	cases := map[string]string{
		"":      "",
		"高一":    "g1",
		"高二":    "g2",
		"高三":    "g3",
		"初一":    "c1",
		"初二":    "c2",
		"初三":    "c3",
		"七年级":   "c1",
		"十年级":   "g1",
		"十二年级":  "g3",
		"g2":    "g2",
		"c3":    "c3",
		"other": "other",
		"大学":    "other",
	}
	for raw, want := range cases {
		if got := NormalizeGrade(raw); got != want {
			t.Fatalf("NormalizeGrade(%q)=%q, want %q", raw, got, want)
		}
	}
}

func TestIsValidGradeCodeAndLabel(t *testing.T) {
	for _, g := range []string{"c1", "c2", "c3", "g1", "g2", "g3", "other"} {
		if !IsValidGradeCode(g) {
			t.Fatalf("expected valid grade %q", g)
		}
		if GradeLabel(g) == "" {
			t.Fatalf("missing label for %q", g)
		}
	}
	if IsValidGradeCode("高一") || IsValidGradeCode("") {
		t.Fatal("中文或空串不应通过枚举校验")
	}
}

func TestNormalizeCourses(t *testing.T) {
	got, err := normalizeCourses([]string{"class", "class", "recording"}, "one_on_one")
	if err != nil {
		t.Fatalf("normalizeCourses: %v", err)
	}
	if len(got) != 2 || got[0] != "class" || got[1] != "recording" {
		t.Fatalf("unexpected courses: %#v", got)
	}
	inferred, err := normalizeCourses(nil, "class_active")
	if err != nil {
		t.Fatalf("infer by group: %v", err)
	}
	if len(inferred) != 1 || inferred[0] != CourseClass {
		t.Fatalf("unexpected inferred: %#v", inferred)
	}
	if _, err := normalizeCourses([]string{"bogus"}, ""); err == nil {
		t.Fatal("非法课程类型应报错")
	}
	if _, err := normalizeCourses(nil, "intent"); err != nil {
		t.Fatalf("无课程标签应允许: %v", err)
	}
}

func TestIsValidCourse(t *testing.T) {
	for _, c := range []string{CourseClass, CourseOneOnOne, CourseRecording} {
		if !IsValidCourse(c) {
			t.Fatalf("expected valid course %q", c)
		}
	}
	if IsValidCourse("live") {
		t.Fatal("未知课程类型不应通过")
	}
}
