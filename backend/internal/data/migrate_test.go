package data

import "testing"

func TestLoadMigrations(t *testing.T) {
	all, err := loadMigrations()
	if err != nil {
		t.Fatalf("loadMigrations: %v", err)
	}
	if len(all) != 20 {
		t.Fatalf("want 20 migrations, got %d", len(all))
	}
	if all[0].version != 1 || all[0].name != "init" {
		t.Fatalf("unexpected first migration: %+v", all[0])
	}
	if all[1].version != 2 || all[1].name != "teaching" {
		t.Fatalf("unexpected second migration: %+v", all[1])
	}
	if all[2].version != 3 || all[2].name != "import_batch" {
		t.Fatalf("unexpected third migration: %+v", all[2])
	}
	if all[5].version != 6 || all[5].name != "subscription_messages" {
		t.Fatalf("unexpected sixth migration: %+v", all[5])
	}
	if all[6].version != 7 || all[6].name != "booking_lesson" {
		t.Fatalf("unexpected seventh migration: %+v", all[6])
	}
	if all[7].version != 8 || all[7].name != "fix_booking_lesson_tables" {
		t.Fatalf("unexpected eighth migration: %+v", all[7])
	}
	if all[8].version != 9 || all[8].name != "guardian_passwords" {
		t.Fatalf("unexpected ninth migration: %+v", all[8])
	}
	if all[9].version != 10 || all[9].name != "system_account" {
		t.Fatalf("unexpected tenth migration: %+v", all[9])
	}
	if all[10].version != 11 || all[10].name != "materials" {
		t.Fatalf("unexpected eleventh migration: %+v", all[10])
	}
	if all[11].version != 12 || all[11].name != "notices_delivery" {
		t.Fatalf("unexpected twelfth migration: %+v", all[11])
	}
	if all[12].version != 13 || all[12].name != "m10_labels_services" {
		t.Fatalf("unexpected thirteenth migration: %+v", all[12])
	}
	if all[13].version != 14 || all[13].name != "m10_task_filter" {
		t.Fatalf("unexpected fourteenth migration: %+v", all[13])
	}
	if all[14].version != 15 || all[14].name != "m10_recording_learning" {
		t.Fatalf("unexpected fifteenth migration: %+v", all[14])
	}
	if all[15].version != 16 || all[15].name != "task_files" {
		t.Fatalf("unexpected sixteenth migration: %+v", all[15])
	}
	if all[16].version != 17 || all[16].name != "course_schedules" {
		t.Fatalf("unexpected seventeenth migration: %+v", all[16])
	}
	if all[17].version != 18 || all[17].name != "staff_notifications" {
		t.Fatalf("unexpected eighteenth migration: %+v", all[17])
	}
	if all[18].version != 19 || all[18].name != "course_types" {
		t.Fatalf("unexpected nineteenth migration: %+v", all[18])
	}
	if all[19].version != 20 || all[19].name != "course_type_mode" {
		t.Fatalf("unexpected twentieth migration: %+v", all[19])
	}
	for _, m := range all {
		if len(m.up) == 0 || len(m.down) == 0 {
			t.Fatalf("migration %d missing up/down", m.version)
		}
	}
}

func TestSplitSQL(t *testing.T) {
	in := "-- comment\nCREATE TABLE a (id int);\n\nCREATE TABLE b (\n  id int\n);\n"
	got := splitSQL(in)
	if len(got) != 2 {
		t.Fatalf("want 2 statements, got %d: %#v", len(got), got)
	}
	if got[0] != "CREATE TABLE a (id int);" {
		t.Fatalf("unexpected first statement: %q", got[0])
	}
}
