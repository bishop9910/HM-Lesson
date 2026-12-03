-- 000019：排课表课程类型（owner 维护；删除后已排课程保留原课程名，前端显示为未知课程）

CREATE TABLE course_types (
  id char(36) NOT NULL,
  name varchar(32) NOT NULL,
  sort_order int NOT NULL DEFAULT 0,
  created_by char(36) NULL,
  created_at datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (id),
  UNIQUE KEY uq_course_types_name (name),
  KEY idx_course_types_sort (sort_order, name),
  CONSTRAINT fk_course_types_creator FOREIGN KEY (created_by) REFERENCES staff (id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 存量排课课程名回填为初始课程类型，避免上线后历史课程全部变成“未知课程”。
INSERT INTO course_types (id, name, sort_order, created_by, created_at)
SELECT UUID(), t.course, 0, NULL, NOW(3)
FROM (
  SELECT DISTINCT course
  FROM course_schedules
  WHERE course IS NOT NULL AND course <> ''
) t;
