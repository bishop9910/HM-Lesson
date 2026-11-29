-- 000014 down：删除年级范围表与任务课程类型列。
DROP TABLE IF EXISTS task_grades;
ALTER TABLE tasks DROP KEY idx_tasks_course_type, DROP COLUMN course_type;
