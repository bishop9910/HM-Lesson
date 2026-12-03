-- 000020：课程类型增加班课/一对一模式，支持同一时段一位老师给一个班上课

ALTER TABLE course_types
  ADD COLUMN mode varchar(16) NOT NULL DEFAULT 'one_on_one' AFTER name;

-- 存量类型按名称推断：带“班”的按班课处理，其余保持一对一。
UPDATE course_types SET mode = 'class' WHERE name LIKE '%班%';
