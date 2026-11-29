-- 000016：任务支持发布图片（老师布置作业时可附要求照片）。
-- MySQL 5.7：JSON 列允许 NULL，不能设默认值；写入统一通过服务端序列化。
ALTER TABLE tasks ADD COLUMN file_ids JSON NULL AFTER description;
