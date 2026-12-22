# 后端需求与接口现状

> 仓库 `v1.9.1`，迁移 20 组。下文区分现行规则与已知实现差异。第二阶段范围见[路线图](roadmap.md)，进度见 [TODO](../TODO.md)。
> 约定：所有写接口校验登录态；按学员维度的家长查询必须校验绑定（越权返回 404）；时间统一 UTC 存储，接口返回 RFC3339；ID 为 UUIDv7 字符串。

## 1. 范围

- 单服务 `hm-api`：HTTP/JSON，部署在微信云托管，小程序经 `wx.cloud.callContainer` 访问。
- 一个老师团队：`owner` 与 `assistant`；一个家长可绑定多个孩子；`system` 为隐藏内部账号。
- 不做：即时通讯、直播、支付、短信、视频托管、自动最优排课。

## 2. 角色与权限

| 能力 | owner | assistant | 家长 | system |
| --- | --- | --- | --- | --- |
| 登录/改密 | ✅ | ✅ | ✅ | ✅ |
| 成员管理 | ✅ | ❌ | ❌ | ❌ |
| 学员建档/编辑/归档/删除 | ✅ | 可删除学员档案，收费受限（ADR-046） | ❌ | ❌ |
| 跟进记录 | ✅ | ❌ | ❌ | ❌ |
| 任务/批阅/作业档案 | ✅ | ✅ | 仅自己孩子 | ❌ |
| 排课与预约 | ✅ | ✅ | 自己孩子的周课表只读，可提交预约并撤回待审申请 | ❌ |
| 课时充值/调整/退课 | ✅ | ❌ | 只读 | ❌ |
| 资料管理/可见范围 | ✅ | ✅（可见范围 owner） | 下载可见资料 | ❌ |
| 通知发布/删除 | ✅ | ✅ | 回执 | ❌ |
| 家长账号审批/停用/删除 | ✅ | 只读 | ❌ | ❌ |
| SQL 控制台/审计 | ❌ | ❌ | ❌ | ✅ |

- 家长 token 仅含 `guardian_id`；每次请求实时校验 `student_guardians` 与 `guardians.status='active'`。
- `assistant` 不得访问跟进、收费、课时调整、导出、成员管理、家长账号写操作。

## 3. 认证与账号

- 老师：手机号 + 密码登录；密码 Argon2id；连续失败 5 次锁定 15 分钟。
- 家长：
  - 首次：绑定码 + 手机号 + 自设密码（`POST /api/v1/auth/guardian/login`，body `{phone,code,password}`）。
  - 已登录加绑：`POST /api/v1/portal/binding-codes/preview` 预览学员，`POST /api/v1/portal/binding-codes/redeem` 确认绑定。
  - 绑定码 6 位、7 天有效、一码一学员；重复绑定幂等返回 `already_bound`。
- 绑定审批：`POST /api/v1/auth/bind-request` 提交手机号 → owner 在家长账号页选择学员审批（可设初始密码）→ 建绑定；也支持绑定码直接绑定。
- 学员状态变化联动家长：有在读学员则 `active`，否则 `disabled`；删除学员只停用家长，不物理删除家长。
- 学员/家长删除为硬删除并写审计；学员有课时流水时需 `?force=1` 才连流水删除。 班课可由 owner/assistant 删除，课时账户整户删除仅限 owner（ADR-046）。

## 4. 学员与家长

- 学员字段：姓名、年级（`c1/c2/c3/g1/g2/g3/other`）、学校、主分组（`class_active/one_on_one/intent/visitor`）、课程标签（`student_tags` 的 `course`：`class/one_on_one/recording`）、状态（`active/graduated/lost`）、标签、下次回访、备注。
- 列表筛选：`groups`、`grades`、`courses` 逗号分隔，同字段 OR、跨字段 AND；`q` 模糊姓名；`status`。
- 学员详情聚合：课时余额、最近流水、录播服务期、学情时间线、作业汇总、家长账号。
- 跟进记录：仅 owner 可写；内容、下次回访时间。
- 绑定码：owner 生成，可查看发码记录（谁发给谁、是否使用）。

## 5. 任务与作业

状态机：
```text
task: draft → published → closed
assignment: pending → submitted → reviewed | returned
submission: 每次重交 version+1，历史保留
```

- 任务字段：标题、说明、类型（`homework/correction/trial/checkin`）、课程类型（`class/one_on_one`，**不含 recording**）、年级派生、截止时间、要求图片（≤9，`file_ids`）、发布范围、状态。
- 发布：按显式 `student_ids` 一人一条 assignment，最多 500 人；同时按学员年级写 `task_grades`。
- 提交：文字 + 图片（≤9）；逾期仍可提交并标 `is_late`；提交即写教师站内通知。
- 批阅：分数 0–100 可空、评语、批改图；打回必须填原因；重交保留历史。
- 删除：
  - 任务任意状态可删，级联 assignment/submission/通知。
  - 单份提交可删（`DELETE /assignments/{id}/submissions`），清空该 assignment 的提交并回到 `pending`。
- 作业档案：按任务看全班，或按学员看全部历史；支持两次提交文字 diff 与图片并排。

## 6. 上课与课时

> ADR-048（Q40=A）已取代 ADR-044。家长自助预约和教师直接排课并存。家长周课表 `GET /api/v1/portal/schedules?student_id=&from=&to=` 仍为只读，按绑定范围校验。

- 排课：老师选学员/课程/日期/起止时间/教室直接建课；支持 `repeat_weeks`（1–8），整批冲突则全部拒绝（409）。
- 点名：`pending/present/leave/absent`；`present` 扣 1 课时，幂等；余额不足/已过期只标记已到、不扣，返回 `consume_note`；改回请假不自动退课时。
- 课时账户：`lesson_accounts` 主键 `student_id`；余额只能由 `lesson_ledger` 推导；充值/调整/退课写流水。
- 录播服务期：独立表 `recording_services`，学员级手工登记，剩余天数按 UTC 到期日计算，≤7 天前端标红。
- 预约：老师开放时段，家长为已绑定且课时有效的学员申请，提交即锁时段。待审可撤回，撤回或驳回释放时段。审核通过不自动写入排课表，完成扣课，缺席不扣。

## 7. 排课表

- 独立 `course_schedules`：学员、课程、老师、日期、起止、教室、颜色、点名、评分、备注、照片、作业、补记。
- 课程类型独立 `course_types`：owner 可新增/删除，创建时选授课形式 `mode`（`one_on_one`/`class`）；删除只删字典行，历史排课保留课程名，前端显示「未知课程」并可重选。`GET/POST /course-types`、`DELETE /course-types/{id}`。
- 排课冲突：同一学员永远冲突；同一老师默认冲突，但同一时段、同一课程名的班课可排多名学员（按课程类型的 `mode` 判定）。 班课要求同年级，跨年级返回 409 `SCHEDULE_GRADE_MISMATCH`，课程类型未知按一对一处理。
- 周视图按 `from/to` 拉取，可按老师、课程类型（`course`）、学员分组（`group`）筛选；`GET /schedules/teachers` 返回可选老师。
- 新建支持 `repeat_weeks`（1–8），整批冲突则全部拒绝（409 `SCHEDULE_CONFLICT`）。
- 点名状态：`pending/present/leave/absent`；`present` 触发扣课时；改回请假不自动退课时。

## 8. 资料

- 资料分类由 owner 维护。教师可 GET `/material-categories`，仅 owner 可 POST 新增、PATCH `/{id}` 修改名称和默认可见分组、DELETE `/{id}` 删除。名称去首尾空格后 1～64 字，同名冲突返回 409。新分类不要求填写编码，默认不勾选任何分组。
- 删除普通分类时，事务内将全部资料移到系统分类「未分类」，保留状态、附件、下载记录和独立可见范围。原先依赖分类矩阵的资料将原可见分组存为独立范围。系统分类无默认可见分组，禁止改名、改矩阵和删除。
- 教师可通过 PATCH `/materials/{id}` 继续编辑草稿，支持标题、说明、分类、初高中年级和 0～9 个附件。发布及已发布状态必须至少有一个附件。
- 首次升级或空库初始化补齐原 6 个分类和缺失的默认矩阵，后续重启尊重 owner 的增删。资料含标题、说明、年级、附件（≤9）、状态（草稿/已发布/已归档）。
- 可见性两层：
  - `material_visibility`：分类 × 主分组矩阵（兜底）。
  - `material_audiences`：group/course/grade/student；配置后同类型 OR、跨类型 AND。
- 家长只能看到已发布、且命中可见性的资料；下载写日志。
- 家长侧资料列表目前是**其所有孩子可见资料的并集**（按孩子过滤在 TODO）。

## 9. 通知

- 家长站内通知：任务发布/批阅/打回、通知回执、学情记录（`kind=observation`，仅 `visible_to_guardian`）、课堂表现（`kind=classroom`）等；列表可标记已读。
- 教师站内通知：`staff_notifications`，覆盖学员提交作业、预约申请；工作台/消息页红点。
- 微信订阅消息：仅 `task_published`、`task_reviewed`、`task_returned` 三条；`HM_WX_SUBSCRIBE_TEMPLATES` 配置，云调用需 URL 白名单。
- 通知发布：owner/assistant 可发全班/分组/指定学员；家长回执；催办；回执导出 xlsx；已发通知可删（级联回执）。

## 10. 班课、看板、导入、系统

- 班课：班级、成员、课次、出勤；新建/加成员支持分组、年级、课程、关键词筛选。
- 看板：学员结构、交付、待办、课时预警；60 秒进程内缓存。
- 导入：Excel 学员批量导入，支持家长手机号自动建号绑定；导入批次可回滚。
- 系统：审计、权限视图与 SQL 控制台均需 `system` 身份，允许单条 SELECT/INSERT/UPDATE/DELETE，禁 DDL/多语句/`schema_migrations`/`mysql`，UPDATE/DELETE 必须 WHERE，写操作审计。

## 11. 接口清单（按模块）

> 均为 `/api/v1` 前缀；下表只列主要路径，字段以代码为准。

**认证/门户**
`POST /auth/login`、`POST /auth/guardian/login`、`POST /auth/logout`、`POST /auth/password`、`GET /auth/me`、`POST /auth/bind-request`
`GET /portal/home`、`GET /portal/subscriptions`、`GET /portal/students/{id}`、`POST /portal/binding-codes/preview`、`POST /portal/binding-codes/redeem`
`GET /portal/notifications`、`POST /portal/notifications/{id}/read`、`POST /portal/notifications/read-all`、`GET /portal/students/{id}/observations`
`GET /portal/tasks`、`GET /portal/tasks/{id}`、`POST /portal/tasks/{assignmentId}/submit`、`GET /portal/archive`
`GET /portal/materials`、`POST /portal/materials/{id}/download`、`GET /portal/notices`、`POST /portal/notices/{id}/confirm`
`GET /portal/recording-services`、`GET/POST /portal/recording-submissions`、`DELETE /portal/recording-submissions/{id}`

**学员/家长**
`GET/POST /students`、`GET/PATCH/DELETE /students/{id}`、`POST /students/batch-delete`
`GET/POST /students/{id}/follow-ups`、`GET/POST /students/{id}/binding-codes`
`GET /students/{id}/guardians`、`PATCH/DELETE /students/{id}/guardians/{guardianId}`
`GET/POST /students/{id}/recording-services`、`PATCH/DELETE .../{sid}`
`GET/POST /students/{id}/observations`、`PATCH/DELETE .../{oid}`
`GET /students/{id}/homework-summary`、`GET /students/{id}/homework-archive`
`GET /guardians`、`POST /guardians/{id}/approve`、`PATCH /guardians/{id}`、`DELETE /guardians/{id}`

**任务/批阅**
`GET/POST /tasks`、`GET/PATCH/DELETE /tasks/{id}`、`POST /tasks/{id}/publish`、`POST /tasks/{id}/close`
`POST /assignments/{id}/review`、`DELETE /assignments/{id}/submissions`
`GET /reviews`、`GET/POST /task-templates`、`PATCH/DELETE /task-templates/{id}`

**排课 / 课时 / 预约**
`GET /portal/schedules?student_id=&from=&to=`（家长只读）
`GET/POST /schedules`、`GET /schedules/teachers`、`GET/PATCH/DELETE /schedules/{id}`
`GET/POST /course-types`、`DELETE /course-types/{id}`（owner 增删）
`GET /lesson-accounts`、`GET /lesson-accounts/{studentID}`、`POST /lesson-accounts/{studentID}/purchase`、`POST /lesson-accounts/{studentID}/adjust`
`GET/POST /slots`、`POST /slots/batch`、`PATCH/DELETE /slots/{id}`、`GET /bookings`、`POST /bookings/{id}/approve|reject|complete|no-show`、`GET /calendar/bookings`、`GET /portal/slots`、`GET /portal/bookings`、`POST /portal/bookings`、`POST /portal/bookings/{id}/cancel`、`DELETE /lesson-accounts/{studentID}`

**资料/通知/班课/看板**
`GET/POST /materials`、`GET/PATCH/DELETE /materials/{id}`、`POST /materials/{id}/publish`、`POST /materials/{id}/archive`、`GET/PUT /materials/{id}/audiences`
`GET/POST /notices`、`GET/PATCH/DELETE /notices/{id}`、`POST /notices/{id}/send`、`POST /notices/{id}/remind`、`GET /notices/{id}/receipts`、`GET /notices/{id}/receipts.xlsx`
`GET/POST /classes`、`GET/PATCH/DELETE /classes/{id}`、`POST /classes/{id}/archive`、`POST /classes/{id}/members`、`DELETE /classes/{id}/members/{studentID}`、`POST /classes/{id}/sessions`、`DELETE /classes/{id}/sessions/{sessionID}`（出勤随课次创建写入 `class_sessions.attendance`，无单独修改接口）
`GET /dashboard/summary`
`GET /system/audit`、`GET /system/permissions`、`POST /system/query`
`GET /staff/notifications`、`GET /staff/notifications/unread-count`、`POST /staff/notifications/{id}/read`、`POST /staff/notifications/read-all`

## 12. 错误与校验

- 业务错误返回 `{code, reason, message}`；reason 稳定，前端按 reason 映射。
- 校验在 Go 侧完成（MySQL 5.7 不执行 CHECK）：枚举、长度、数量、时间先后、状态机、权限。
- 越权统一 404；余额不足/已过期在预约/消课场景返回 422；排课时间冲突返回 409。

## 13. 第二阶段 M1 接口与验收规则

- `GET /portal/students/{id}` 增加当前孩子的 `pending_tasks`、`upcoming_bookings`，余额、最近消课与学员同范围。仅已发布任务的待交、打回计入待交，逾期仍可交，已关闭不能再提交。旧版 `/portal/home` 保留家庭汇总，回执与站内消息按家长统计。
- `GET /portal/bookings?student_id=...` 只返回该家长为指定孩子提交的预约，省略参数兼容旧客户端。解绑或无权限返回 404。审核通过或驳回时仅向申请家长写一条站内消息，与状态更新同事务，不增加订阅模板。
- `GET /portal/notifications` 默认只读未读消息，`scope=all` 含历史，支持 `page` 分页（每页 20 条）和 `category` 分类（task、observation、schedule、booking、notice）。只展示当前有效绑定内的消息和本人账号级消息。点击单条标记已读，重复操作幂等。关闭弹窗不改变任何消息或回执。

- L5 保留两套记录。待审或已通过的预约与排课之间，同一学员或同一老师的时段重叠即拦截，首尾相接允许。历史重叠同一学员只扣一次，已完成预约不自动转排课。
- L6 仅非隐藏负责人可填写原因冲正，每笔消课最多一次，追加返还流水与审计，原流水保留，改点名不自动退。
- L7 调课、取消通知绑定家长。余额降至 2 及以下、有效期剩余 7 天内各提醒一次，恢复后可再次触发。只发站内消息，催交仍属备选 A。
- 备选 A 涉及的通知回执导出当前由 owner 同步请求，超过 2000 行会截断。甲方选定后补齐小程序入口与完整性校验，大批量导出按异步任务与对象存储方案处理。
