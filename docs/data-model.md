# 数据模型 · HM-Lesson

> 当前迁移 20 组（`backend/migrations/000001`~`000020`），MySQL 5.7.18。本文给出**表清单、关键字段与约束口径**；精确 DDL 以迁移文件为准。
> 约定：ID 为 UUIDv7 `char(36)`；时间 UTC；枚举用 `varchar + CHECK`（MySQL 5.7 不执行 CHECK，校验在 Go 侧）；JSON 列写入用 `string(bytes)`，空数组写 `"[]"`；需要默认时间的表显式写 `NOW(3)`。

## 1. 迁移与方言

- 成对 `NNNN_name.up.sql` / `.down.sql`，启动时 `GET_LOCK('hm_migrate',30)` 后按版本执行。
- 不支持部分唯一索引：预约用生成列 `active_flag` + `UNIQUE(slot_id, active_flag)`；其他互斥在事务内 `SELECT ... FOR UPDATE`。
- 不支持 `RETURNING`/`ON CONFLICT`/`FILTER`/`ILIKE`/`JSONB`/`timestamptz`。
- `TEXT` 不能有默认值；需要默认值用 `VARCHAR`。
- 迁移只前进；破坏性变更需备份与确认。

## 2. 表清单

### 2.1 认证与组织

| 表 | 关键字段 | 说明 |
| --- | --- | --- |
| `staff` | id, phone, name, password_hash, role(owner/assistant), status, hidden | 老师账号；`system` 隐藏 |
| `token_denylist` | token_hash, expires_at | 登出/失效 token 黑名单；无 session 表，JWT 无状态 |
| `audit_logs` | id, actor_id, action, target_type, target_id, before_summary, after_summary, created_at | `after_summary` 为 JSON 列，写合法 JSON |

### 2.2 学员与家长

| 表 | 关键字段 | 说明 |
| --- | --- | --- |
| `students` | id, name, grade, school, group_code, status, tags, next_follow_up_at, note, archived_at | grade `c1/c2/c3/g1/g2/g3/other`；group_code `class_active/one_on_one/intent/visitor` |
| `student_tags` | id, student_id, dimension, value, created_at | UNIQUE(student_id,dimension,value)；course 值 `class/one_on_one/recording` |
| `student_guardians` | id, student_id, guardian_id, is_primary, bound_at | 家长-学员多对多 |
| `guardians` | id, phone, name, password_hash, openid, status, last_login_at | 一个家长可绑多个孩子；`status='pending'` 即绑定申请 |
| `binding_codes` | id, student_id, code, expires_at, used_at, used_by_guardian_id, created_by | 6 位一码一学员，7 天 |
| `follow_ups` | id, student_id, content, next_follow_up_at, created_by | 仅 owner |
| `student_observations` | id, student_id, observed_at, category, content, visible_to_guardian, created_by | 学情时间线 |
| `recording_services` | id, student_id, name, start_at, end_at, note, created_by | 录播服务期，独立于课时 |
| `recording_submissions` | id, student_id, status | 录播练习自主提交，状态为 pending、reviewed、returned，不关联任务或课时扣减 |

### 2.3 任务与作业

| 表 | 关键字段 | 说明 |
| --- | --- | --- |
| `tasks` | id, title, description, type, course_type, status, due_at, file_ids, audience_type, audience, published_at, closed_at, created_by | course_type 仅 `class/one_on_one`；`file_ids` JSON |
| `task_grades` | id, task_id, grade | 发布时按学员年级派生 |
| `task_assignments` | id, task_id, student_id, status, submitted_at, reviewed_at, score, comment, return_reason, review_file_ids | 一人一条 |
| `submissions` | id, assignment_id, version, text_content, file_ids, submitted_by, created_at | 每次重交 version+1 |
| `task_templates` | id, title, description, type, course_type, grades, created_by | 任务模板 |

### 2.4 预约、课时与排课

> ADR-048 已恢复 `slots`/`bookings` 写入。审核通过不自动写入 `course_schedules`。两套记录分别关联消课流水，跨路径消课在锁定学员账户后校验重叠。冲正通过 `lesson_ledger.type=refund`、`ref_type=reversal`、`ref_id=原消课流水 ID` 关联，同事务更新缓存和 `audit_logs`。沿用 20 组迁移，详见 ADR-049。

| 表 | 关键字段 | 说明 |
| --- | --- | --- |
| `slots` | id, staff_id, start_at, end_at, status(open/locked/completed/cancelled), note | 老师开放时段 |
| `bookings` | id, slot_id, student_id, guardian_id, status(pending/approved/rejected/completed/cancelled/no_show), attendance, active_flag, lesson_ledger_id, completed_at | `active_flag` 生成列 + UNIQUE 防重复 |
| `lesson_accounts` | student_id(主键), purchased_hours, used_hours, balance_hours, valid_until, status | 无独立 id |
| `lesson_ledger` | id, student_id, type(purchase/consume/adjust/refund), delta_hours, balance_after, reason, ref_type, ref_id, operator_id | 只追加，余额由流水推导 |
| `course_schedules` | id, student_id, course, teacher_id, schedule_date, start_time, end_time, room, color, attendance, rating, note, photos, homework, extra_attendance, lesson_ledger_id, consumed_at, status | 排课表；点名扣课时幂等 |
| `course_types` | id, name, mode, sort_order, created_by, created_at | 排课课程类型字典；`mode` 为 `one_on_one`/`class`，班课允许同老师同时段同课程同年级多学员；owner 维护，删除后历史排课保留课程名并显示未知 |

### 2.5 资料与通知

| 表 | 关键字段 | 说明 |
| --- | --- | --- |
| `material_categories` | id, code, name, sort | owner 维护，保留旧编码，自定义编码为去掉连字符的 UUID。系统保留 `uncategorized`，启动时独立补齐。删除分类只更新资料外键，继承的可见分组转入 material_audiences。MySQL 5.7 忽略 000011 的 CHECK，升级到执行 CHECK 的数据库前需调整该约束 |
| `settings.material_categories_initialized` | key_name, value_json | settings 行，与首次补齐默认分类同事务写入，后续不再自动恢复已删除的分类 |
| `materials` | id, category_id, title, description, grade, status(draft/published/archived), file_ids, published_at, created_by | |
| `material_visibility` | category_id, group_code, visible | 分类×分组矩阵（兜底） |
| `material_audiences` | material_id, audience_type(group/course/grade/student), audience_value | 同类型 OR、跨类型 AND |
| `material_download_logs` | id, material_id, guardian_id, student_id, created_at | 下载审计 |
| `notices` | id, title, content, audience_type, audience, status, created_by, published_at | |
| `notice_receipts` | notice_id, guardian_id, status, confirmed_at | 回执 |
| `notifications` | id, guardian_id, student_id, kind, title, body, ref_type, ref_id, read_at | 家长站内通知 |
| `staff_notifications` | id, staff_id, student_id, kind, title, body, ref_type, ref_id, read_at | 教师站内通知 |
| `subscription_grants` | guardian_id, template_key, remaining, last_requested_at | 微信一次性授权额度 |
| `notification_deliveries` | guardian_id, template_key, payload, status, attempts, next_attempt_at, last_error, sent_at | 投递队列 |

### 2.6 班课、导入、系统

| 表 | 关键字段 | 说明 |
| --- | --- | --- |
| `classes` | id, name, subject, start_date, end_date, schedule_note | |
| `class_members` | class_id, student_id | |
| `class_sessions` | id, class_id, session_date, content, attendance | 课次；出勤存在 `attendance` JSON（student_id → status），随课次创建写入 |
| `import_batches` | id, filename, status, total, success, failed, created_by | 可回滚 |
| `files` | id, name, file_id, size, mime, created_by | 上传文件元数据 |
| `download_logs` | id, file_id, actor, created_at | 通用下载审计 |
| `jobs` / `outbox` | id, type, status, payload, run_at/attempts | 异步任务与事件 |
| `settings` | key, value | 系统设置 |
| `token_denylist` | token_hash, expires_at | 登出黑名单 |
| `idempotency_keys` | key, actor, response | 写接口幂等 |
| `schema_migrations` | version, name, applied_at | 不手工修 |

## 3. 关键约束

- `students` 删除会级联：`student_tags`、`student_guardians`、`student_observations`、`recording_services`、`recording_submissions`、`course_schedules`、`task_assignments`、`submissions`、`bookings`；有课时流水需 `?force=1`。
- `task_assignments` 与 `submissions` 级联；删任务级联 assignment/submission/通知。
- `bookings` 的 `active_flag` 为生成列，保证一个时段一条 pending/approved。
- `course_schedules.lesson_ledger_id` 外键 `ON DELETE SET NULL`，用于幂等判定。
- `material_audiences` 不配置时回退 `material_visibility`；配置后按 audience 规则。
- 家长可见资料 = 已发布 + 命中可见性 + 家长/学员均 active。

## 4. JSON 字段

- `tasks.file_ids`、`submissions.file_ids`、`materials.file_ids`：`["cloud://..."]`，空为 `[]`。
- `course_schedules.photos/homework/extra_attendance`：数组 JSON。
- `class_sessions.attendance`：对象 JSON，`{"<student_id>":"present|leave|absent"}`，随课次创建写入。
- `audit_logs.before_summary/after_summary`：对象 JSON，写操作前 `json.Marshal`。
- `notification_deliveries.payload`：模板字段对象。

## 5. 迁移历史要点

- `000007`/`000008`：预约与课时；`000007` 曾因同名表 `CREATE TABLE IF NOT EXISTS` 静默跳过，`000008` 用 `DROP TABLE` 重建，空库复验时注意顺序。
- `000009`：家长账号（密码/状态）。
- `000010`：学员删除与隐藏 `system`。
- `000011`：资料库。
- `000012`：班课/通知/看板复用 `000002` 表。
- `000013`：`student_tags`、`recording_services`、`material_audiences` + 年级映射。
- `000014`：`tasks.course_type` + `task_grades`。
- `000015`：`recording_submissions` + `student_observations`。
- `000016`：`tasks.file_ids`。
- `000017`：`course_schedules`。
- `000018`：`staff_notifications`。
- `000019`：`course_types` + 存量排课课程名回填。
- `000020`：`course_types.mode`（`one_on_one`/`class`），存量含“班”的类型自动标为班课。
