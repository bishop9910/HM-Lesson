-- 000015 M10-C：录播自主提交与学情时间线。
-- file_ids 写库必须 string(json)，空数组写 "[]"；录播提交不进入任务统计。

CREATE TABLE recording_submissions (
  id          char(36)      NOT NULL,
  student_id  char(36)      NOT NULL,
  guardian_id char(36)      NOT NULL,
  title       varchar(120)  NOT NULL,
  note        varchar(1000) NOT NULL DEFAULT '',
  file_ids    json          NOT NULL,
  status      varchar(16)   NOT NULL DEFAULT 'pending',
  feedback    varchar(1000) NOT NULL DEFAULT '',
  score       int           NULL,
  reviewed_by char(36)      NULL,
  reviewed_at datetime(3)   NULL,
  created_at  datetime(3)   NOT NULL,
  updated_at  datetime(3)   NOT NULL,
  PRIMARY KEY (id),
  KEY idx_recording_submissions_student (student_id, created_at),
  KEY idx_recording_submissions_status (status, created_at),
  CONSTRAINT fk_recording_submissions_student FOREIGN KEY (student_id) REFERENCES students (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE student_observations (
  id                  char(36)      NOT NULL,
  student_id          char(36)      NOT NULL,
  observed_at         datetime(3)   NOT NULL,
  category            varchar(16)   NOT NULL,
  content             varchar(2000) NOT NULL,
  visible_to_guardian tinyint(1)    NOT NULL DEFAULT 0,
  created_by          char(36)      NOT NULL,
  created_at          datetime(3)   NOT NULL,
  updated_at          datetime(3)   NOT NULL,
  PRIMARY KEY (id),
  KEY idx_student_observations_student (student_id, observed_at),
  CONSTRAINT fk_student_observations_student FOREIGN KEY (student_id) REFERENCES students (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
