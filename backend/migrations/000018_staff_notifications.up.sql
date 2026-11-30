-- 000018：教师站内通知（与家长 notifications 分表，避免 guardian_id 非空语义被改写）

CREATE TABLE staff_notifications (
  id char(36) NOT NULL,
  staff_id char(36) NOT NULL,
  student_id char(36) NULL,
  kind varchar(32) NOT NULL,
  title varchar(128) NOT NULL,
  body varchar(500) NOT NULL DEFAULT '',
  ref_type varchar(32) NOT NULL,
  ref_id char(36) NOT NULL,
  read_at datetime(3) NULL,
  created_at datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  KEY idx_staff_notifications_staff_read (staff_id, read_at, created_at),
  KEY idx_staff_notifications_ref (ref_type, ref_id),
  CONSTRAINT fk_staff_notifications_staff FOREIGN KEY (staff_id) REFERENCES staff (id) ON DELETE CASCADE,
  CONSTRAINT fk_staff_notifications_student FOREIGN KEY (student_id) REFERENCES students (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
