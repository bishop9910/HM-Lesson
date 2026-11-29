-- 000013 M10-A：学员多标签、录播服务期、资料 audience，并把年级收敛为枚举。
-- MySQL 5.7：CHECK 只解析不执行，枚举校验在 Go 侧再做一遍。

CREATE TABLE student_tags (
  id          char(36)     NOT NULL,
  student_id  char(36)     NOT NULL,
  dimension   varchar(16)  NOT NULL,
  value       varchar(32)  NOT NULL,
  created_at  datetime(3)  NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_student_tags_student_dim_value (student_id, dimension, value),
  KEY idx_student_tags_dim_value (dimension, value),
  CONSTRAINT fk_student_tags_student FOREIGN KEY (student_id) REFERENCES students (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE recording_services (
  id          char(36)     NOT NULL,
  student_id  char(36)     NOT NULL,
  name        varchar(64)  NOT NULL,
  start_at    datetime(3)  NOT NULL,
  end_at      datetime(3)  NOT NULL,
  note        varchar(500) NOT NULL DEFAULT '',
  created_by  char(36)     NOT NULL,
  created_at  datetime(3)  NOT NULL,
  updated_at  datetime(3)  NOT NULL,
  PRIMARY KEY (id),
  KEY idx_recording_services_student (student_id, end_at),
  CONSTRAINT fk_recording_services_student FOREIGN KEY (student_id) REFERENCES students (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE material_audiences (
  id             char(36)     NOT NULL,
  material_id    char(36)     NOT NULL,
  audience_type  varchar(16)  NOT NULL,
  audience_value varchar(64)  NOT NULL,
  created_at     datetime(3)  NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_material_audiences (material_id, audience_type, audience_value),
  KEY idx_material_audiences_lookup (audience_type, audience_value),
  CONSTRAINT fk_material_audiences_material FOREIGN KEY (material_id) REFERENCES materials (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 存量年级映射为枚举；无法识别的落 other（原值不保留，排查看迁移日志）。
UPDATE students SET grade = CASE grade
  WHEN '初一' THEN 'c1' WHEN '初二' THEN 'c2' WHEN '初三' THEN 'c3'
  WHEN '高一' THEN 'g1' WHEN '高二' THEN 'g2' WHEN '高三' THEN 'g3'
  WHEN 'c1' THEN 'c1' WHEN 'c2' THEN 'c2' WHEN 'c3' THEN 'c3'
  WHEN 'g1' THEN 'g1' WHEN 'g2' THEN 'g2' WHEN 'g3' THEN 'g3'
  WHEN 'other' THEN 'other'
  ELSE 'other' END;
