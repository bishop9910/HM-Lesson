-- 000017: 教师排课表（按具体日期的一节课，不是循环模板）。
-- 一节课=某学员某天某时段的课程记录，点名/作业/课堂表现/照片都记在这一行上。
-- 点名“已到”时扣 1 课时并写 lesson_ledger；lesson_ledger_id 保证同一节课只扣一次。

CREATE TABLE course_schedules (
  id char(36) NOT NULL,
  student_id char(36) NOT NULL,
  course varchar(64) NOT NULL,
  teacher_id char(36) NULL,
  schedule_date date NOT NULL,
  start_time time NOT NULL,
  end_time time NOT NULL,
  room varchar(64) NOT NULL DEFAULT '',
  color varchar(16) NOT NULL DEFAULT 'teal',
  attendance varchar(16) NOT NULL DEFAULT 'pending',
  rating varchar(16) NOT NULL DEFAULT '',
  note varchar(1000) NOT NULL DEFAULT '',
  photos json NULL,
  homework json NULL,
  extra_attendance json NULL,
  lesson_ledger_id char(36) NULL,
  consumed_at datetime(3) NULL,
  status varchar(16) NOT NULL DEFAULT 'active',
  created_by char(36) NULL,
  created_at datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  updated_at datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_schedules_date (schedule_date, start_time),
  KEY idx_schedules_student (student_id, schedule_date),
  KEY idx_schedules_teacher (teacher_id, schedule_date),
  KEY idx_schedules_ledger (lesson_ledger_id),
  CONSTRAINT fk_schedules_student FOREIGN KEY (student_id) REFERENCES students (id),
  CONSTRAINT fk_schedules_teacher FOREIGN KEY (teacher_id) REFERENCES staff (id),
  CONSTRAINT fk_schedules_created_by FOREIGN KEY (created_by) REFERENCES staff (id),
  CONSTRAINT fk_schedules_ledger FOREIGN KEY (lesson_ledger_id) REFERENCES lesson_ledger (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
