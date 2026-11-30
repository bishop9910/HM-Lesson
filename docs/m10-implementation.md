# M10 落地规格 · 标签 / 录播 / 周课表 / 学情

> 状态：**已实现，当前版本 v1.6.6（待发布；线上仍为 v1.5.1）**；迁移 `000013`–`000018` 已在线上库执行，线上冒烟通过。仍待：空库 down/up 验证、`mp-weixin` 构建与真机验收。
> 实现进度见 `TODO.md` P0.5 与 `HANDOVER.md` §0.4；`go build`/`go vet`/`go test ./...`/`vue-tsc` 已通过，迁移尚未在 MySQL 5.7 空库 up/down，`pnpm build:mp-weixin` 因沙箱 `spawn EPERM` 未完成。
> 上游：[requirements-2026-11-29-client-feedback.md](requirements-2026-11-29-client-feedback.md)（R1–R8）、[decisions.md](decisions.md) ADR-033～036。
> 本文是代码实现的**唯一口径**；与旧文档冲突时以本文 + ADR 为准，并在同一提交更新旧文档。

## 1. 批次

| 批次 | 内容 | 迁移 |
| --- | --- | --- |
| M10-A | 学员标签/年级、录播服务期、资料 audience | `000013` |
| M10-B | 任务 course_type/年级、任务筛选、周课表卡片 | `000014` |
| M10-C | 录播自主提交/教师反馈、学情时间线、作业汇总 | `000015` |

## 2. 表结构（MySQL 5.7.18）

### 000013_m10_labels_services

```sql
CREATE TABLE student_tags (
  id          char(36)     NOT NULL,
  student_id  char(36)     NOT NULL,
  dimension   varchar(16)  NOT NULL,  -- course / grade / status / custom
  value       varchar(32)  NOT NULL,
  created_at  datetime(3)  NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_student_tags_student_dim_value (student_id, dimension, value),
  KEY idx_student_tags_dim_value (dimension, value),
  CONSTRAINT fk_student_tags_student FOREIGN KEY (student_id) REFERENCES students (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

- `dimension=course` 的 `value ∈ {class, one_on_one, recording}`；`dimension=grade` 的 `value` 为年级枚举；`status` 可选（active/graduated/lost 镜像），`custom` 自由。
- **group_code 仍是主分组**（单选 4 值），标签只做补充筛选，不替换 group_code。

```sql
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
```

- `end_at >= start_at` 由 Go 校验（MySQL 5.7 CHECK 不生效）。
- 剩余天数 = `ceil((end_at - now)/1d)`，服务端算；`status` 由时间派生：`active`（未到期）、`expiring`（≤7 天）、`expired`，不落库。

```sql
CREATE TABLE material_audiences (
  id             char(36)     NOT NULL,
  material_id    char(36)     NOT NULL,
  audience_type  varchar(16)  NOT NULL,  -- group / course / grade / student
  audience_value varchar(64)  NOT NULL,
  created_at     datetime(3)  NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_material_audiences (material_id, audience_type, audience_value),
  KEY idx_material_audiences_lookup (audience_type, audience_value),
  CONSTRAINT fk_material_audiences_material FOREIGN KEY (material_id) REFERENCES materials (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

- 一份资料**配了 audience** → 按 audience OR 命中（学员的 group_code / 课程标签 / 年级 / student_id 任一匹配即可）。
- **未配 audience** → 回退现有 `material_visibility(category_id, group_code)` 矩阵。

### 年级迁移（000013 内，单向）

枚举：`c1 初一 / c2 初二 / c3 初三 / g1 高一 / g2 高二 / g3 高三 / other 其他`。

```sql
UPDATE students SET grade = CASE grade
  WHEN '初一' THEN 'c1' WHEN '初二' THEN 'c2' WHEN '初三' THEN 'c3'
  WHEN '高一' THEN 'g1' WHEN '高二' THEN 'g2' WHEN '高三' THEN 'g3'
  WHEN 'c1' THEN 'c1' WHEN 'c2' THEN 'c2' WHEN 'c3' THEN 'c3'
  WHEN 'g1' THEN 'g1' WHEN 'g2' THEN 'g2' WHEN 'g3' THEN 'g3'
  WHEN 'other' THEN 'other'
  ELSE 'other' END;
```

无法识别的原值不保留（原值只用于排查日志）；`down` 只回滚表，不回滚年级（数据不可逆，迁移注释说明）。

### 000014_m10_task_filter

```sql
ALTER TABLE tasks
  ADD COLUMN course_type varchar(16) NULL AFTER type,
  ADD KEY idx_tasks_course_type (course_type);

CREATE TABLE task_grades (
  id         char(36)    NOT NULL,
  task_id    char(36)    NOT NULL,
  grade      varchar(8)  NOT NULL,
  created_at datetime(3) NOT NULL,
  PRIMARY KEY (id),
  UNIQUE KEY uq_task_grades (task_id, grade),
  KEY idx_task_grades_grade (grade),
  CONSTRAINT fk_task_grades_task FOREIGN KEY (task_id) REFERENCES tasks (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

- `course_type ∈ {class, one_on_one}`，可空（历史任务为空，筛选时「全部」包含空）。
- 年级范围：创建/发布时按 `student_ids` 的年级**派生写入** `task_grades`；也接受显式 `grade[]` 覆盖。录播不建任务（Q33）。
- `GET /api/v1/tasks` 新增：`from`、`to`（RFC3339，按 `COALESCE(due_at, created_at)`）、`course_type`、`grade`（可重复/逗号分隔）。语义：同字段多值 OR，跨字段 AND。

### 000015_m10_recording_learning

```sql
CREATE TABLE recording_submissions (
  id          char(36)      NOT NULL,
  student_id  char(36)      NOT NULL,
  guardian_id char(36)      NOT NULL,
  title       varchar(120)  NOT NULL,
  note        varchar(1000) NOT NULL DEFAULT '',
  file_ids    json          NOT NULL,
  status      varchar(16)   NOT NULL DEFAULT 'pending',  -- pending / reviewed / returned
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
  id                 char(36)      NOT NULL,
  student_id         char(36)      NOT NULL,
  observed_at        datetime(3)   NOT NULL,
  category           varchar(16)   NOT NULL,  -- study / homework / communication / other
  content            varchar(2000) NOT NULL,
  visible_to_guardian tinyint(1)   NOT NULL DEFAULT 0,
  created_by         char(36)      NOT NULL,
  created_at         datetime(3)   NOT NULL,
  updated_at         datetime(3)   NOT NULL,
  PRIMARY KEY (id),
  KEY idx_student_observations_student (student_id, observed_at),
  CONSTRAINT fk_student_observations_student FOREIGN KEY (student_id) REFERENCES students (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
```

- `file_ids` 写库必须 `string(json)`；空数组写 `[]`（HANDOVER 坑）。
- 录播提交**不进**任务统计、不写 `task_assignments`、不写 `lesson_ledger`。
- 作业汇总不建表：实时按 `task_assignments + submissions` 聚合（应交 / 已交 / 待批 / 逾期 / 最近 20 条）。

## 3. 接口

### M10-A

| 方法 | 路径 | 权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/v1/students` | staff | 新增 `groups`（逗号）、`grades`（逗号）、`tags`（`dimension:value` 逗号，如 `course:recording,grade:g1`）；与旧 `group` 并存 |
| POST/PATCH | `/api/v1/students`、`/students/{id}` | owner（现状） | body 新增 `course_tags []string`、`tags` 剩余为 custom 标签；服务端写 `student_tags` |
| GET | `/api/v1/students/{id}` | staff | 返回 `course_tags`、`tags`、`grade` |
| GET | `/api/v1/recording-services?student_id=` | staff | 服务期列表，返回派生 `status`、`remaining_days` |
| POST/PATCH/DELETE | `/api/v1/recording-services…` | owner | 建/改/删服务期；删除物理删（服务期不是流水） |
| GET/PUT | `/api/v1/materials/{id}/audiences` | staff | 读/整体替换 audience（PUT body `{audiences:[{type,value}]}`） |

### M10-B

| 方法 | 路径 | 权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/v1/tasks` | staff | 新增 `from/to/course_type/grade`，`taskDTO` 加 `course_type`、`grades []string` |
| POST | `/api/v1/tasks` | staff | body 加 `course_type`、`grades []string`（可选，发布时派生） |
| GET | `/api/v1/slots?from=&to=` | staff | `slotDTO` 加 `student_id/grade/guardian_name/attendance/consumed_at`（已有 `student_name/booking_status`） |

`GET /api/v1/slots` 的 `from/to` 默认本周一 00:00 ~ 下周一 00:00（上海时区换算 UTC 后查询）；前端按 7 天分组渲染。

### M10-C

| 方法 | 路径 | 权限 | 说明 |
| --- | --- | --- | --- |
| GET | `/api/v1/recording-submissions?status=&student_id=` | staff | 教师反馈队列 |
| POST | `/api/v1/recording-submissions/{id}/review` | staff | `{status, feedback, score}`；reviewed/returned 二选一 |
| DELETE | `/api/v1/recording-submissions/{id}` | staff | 删除提交（含已反馈记录），用于清理误交/测试数据 |
| GET | `/api/v1/portal/recording-submissions` | guardian | 只看自己孩子的提交 |
| POST | `/api/v1/portal/recording-submissions` | guardian | `{student_id,title,note,file_ids}`，必须校验 guardian→student |
| DELETE | `/api/v1/portal/recording-submissions/{id}` | guardian | 只能删自己的待反馈提交；已反馈返回 409 |
| GET | `/api/v1/students/{id}/observations` | staff | 学情时间线 |
| POST/PATCH/DELETE | `/api/v1/students/{id}/observations…` | owner | 写学情；`visible_to_guardian` 控制家长可见 |
| GET | `/api/v1/portal/students/{id}/observations` | guardian | 只返回 `visible_to_guardian=1` |
| GET | `/api/v1/students/{id}/homework-summary` | staff | 作业汇总实时聚合 |
| GET | `/api/v1/portal/students/{id}/homework-summary` | guardian | 家长版汇总（不含教师备注） |

## 4. 筛选口径（统一）

- 列表请求：同字段多值 = OR；不同字段 = AND。
- 学员：`groups` OR × `grades` OR × `tags` OR × `status` × `q`。`group`（旧单值）与 `groups` 同时传时以 `groups` 为准。
- 任务：`course_type` OR × `grade`（task_grades 命中）OR × `status` × 时间范围 × `q`。历史 `course_type IS NULL` 只在未传 `course_type` 时出现。
- 资料：有 audience 按 OR；无 audience 回退矩阵。

## 5. 页面

| 页面 | 改动 |
| --- | --- |
| `pkg-teacher/pages/tasks/index.vue` | 顶部筛选条：课程类型、年级、起止日期 + 重置；卡片显示课程类型 + 年级；新建任务选课程类型 |
| `pkg-teacher/pages/slots/index.vue` | 默认周视图（7 天分组列表，每天内时段卡片），卡片显示学员名 + 状态色；点击出抽屉（学员、年级、家长、状态、消课时间、备注）；保留「开放时段」「按周生成」 |
| `pkg-teacher/pages/lessons/index.vue` | 顶部切「按课时 / 录播服务」；录播区卡片显示服务名、学员、起止、剩余天数（≤7 红）；owner 可登记/删除服务期 |
| `pkg-teacher/pages/students/index.vue` | 分组胶囊保留；新增年级多选、课程标签（班课/1对1/录播）多选筛选；列表卡片显示标签；新增学员可选年级与课程标签 |
| `pkg-teacher/pages/student/index.vue` | 新增「学习档案」区，三 Tab：学情时间线（新增、家长可见开关）、作业汇总四数 + 最近列表、录播服务期 |
| `pkg-teacher/pages/materials/index.vue` | 每份资料「可见范围」按钮：多选 group/course/grade；空=回退矩阵（未做学员级选择 UI） |
| `pkg-teacher/pages/recording/index.vue`（新） | 录播反馈队列：待反馈/已反馈/全部；详情看附件、写评语/评分、通过/打回 |
| `pages/portal/recording.vue`（新） | 家长/学生自主提交录播练习：标题、说明、最多 9 图、历史与反馈 |
| `pages/portal/index.vue` | 「录播提交」入口（待反馈计数暂未加，见 TODO P0.5 遗留） |

## 6. 不做

视频上传/转码/播放/防盗链、在线售课/支付/退款、自动排课、拖拽改时段、录播作业任务（Q33=A）、学情自动 AI 分析。

## 7. 验证

- 已通过（2026-11-29）：`go build ./...`、`go vet ./...`、`go test ./...`（含 `TestLoadMigrations` 15 条断言与 `grade_test.go`）、`pnpm exec vue-tsc --noEmit`、`pages.json` JSON 校验。
- 待做：迁移在空库 up/down/up（MySQL 5.7 方言；本机无 Docker 时在 Debian/CI 执行）。
- 权限：家长越权访问他人 student 的录播提交/学情 → 404。
- 前端 `pnpm -C frontend/apps/mp exec vue-tsc --noEmit` 已过；`build:mp-weixin` 在 DSH 沙箱报 `spawn EPERM`，需宿主/CI 重跑。
