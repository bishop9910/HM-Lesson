-- 000014 M10-B：任务课程类型与年级范围。
-- course_type 可空：历史任务为空，筛选“全部”时包含空值。

ALTER TABLE tasks
  ADD COLUMN course_type varchar(16) NULL AFTER type,
  ADD KEY idx_tasks_course_type (course_type);

CREATE TABLE task_grades (
  id         char(36)    NOT NULL,
  task_id    char(36)    NOT NULL,
  grade      varchar(8)  NOT NULL,
  created_at datetime(3) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_task_grades_task_grade (task_id, grade),
  KEY idx_task_grades_grade (grade),
  CONSTRAINT fk_task_grades_task FOREIGN KEY (task_id) REFERENCES tasks (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
