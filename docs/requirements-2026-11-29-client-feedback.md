# 甲方需求整理（2026-11-29）

> 来源：委托方 2026-11-29 口头反馈，原文见本次对话；本文件把口语需求拆成可验收条目。**写作时基线为 v1.3.6；截至 2026-11-29 已全部实现并部署 v1.6.7（迁移 `000013`–`000017`）**，下文「现状」保留为当时的差距记录。
> 状态：**已确认、已实现并部署 v1.6.7（2026-11-29，Q29–Q38 全 A）**。表结构、字段与交互按本文件建议方案落地，最终以 [`open-questions.md`](open-questions.md) 与 [`decisions.md`](decisions.md) ADR-033～ADR-036 为准。
> 约束：录播课体系原属「明确不做」范围，已由 Q29 确认立项（只做服务期 + 自主提交 + 反馈，不接支付、不托管视频），范围变更记录见 ADR-033。

---

## 0. 一句话结论

甲方本轮 8 条反馈可以归为四件事：

1. **列表与档案要能筛**：任务、学员、资料都从「单一分组/单一状态」升级为「时间 + 年级 + 课程类型 + 标签」的组合筛选；
2. **预约要能看周表**：从「按时段平铺」升级为「一周时间表」，并显示每个时段的学员与状态；
3. **课时台账要容得下录播**：录播课按服务期（如 3 个月）消耗，不是按课时；
4. **新增录播课闭环与学情汇总**：学生自主上传练习/笔记 → 老师反馈；学生档案增加学情时间线与作业汇总。

其中第 3、4 项涉及新业务对象与新产品规则，**不是纯 UI 改造**。

---

## 1. 需求逐条拆解

### R1 任务「全部」列表：要时间范围 + 年级 + 课程类型筛选

**甲方原话要点**：任务越积越多，「全部」一栏信息繁杂；必须有时间段选择器（从哪到哪）；还要按年级、按种类（班课作业 / 1 对 1 作业）区分，现在全混在一起。

**现状**（v1.3.6）

- 前端 `frontend/apps/mp/src/pkg-teacher/pages/tasks/index.vue:90-99` 只拼 `page`、`status`、`q` 三个参数；页面只有「全部/草稿/进行中/已结束」四个状态胶囊。
- 后端 `backend/internal/service/task.go:112-125` 的 `ListTasks` 只接受 `status`、`q`、`page`；`taskDTO`（`task.go:15-30`）没有年级、课程类型字段。
- `tasks` 表只有作业**形态** `type`（`homework/correction/trial/checkin`），没有「班课 / 1 对 1 / 录播」的课程类型维度；也没有年级字段。
- 任务发布时才选择学员（`task.publish` 传 `student_ids`），学员的年级/分组没有反写到任务上。

**差距**：缺 4 个筛选维度（时间范围、年级、课程类型）与对应的查询参数、索引、空态文案；缺任务列表卡片上的类型/年级标识。

**建议方案**

- 任务增加显式 `course_type`：`class`（班课）/ `one_on_one`（一对一）；录播是否建任务见 Q33。
- 年级**不固化在任务上**，发布时把所选学员的年级去重写入 `task_grades(task_id, grade)`，列表按 `EXISTS` 过滤；学员年级后续变化不回写历史任务（历史任务保留发布时口径）。
- `GET /api/v1/tasks` 增加 `from`、`to`、`course_type`、`grade`（可多值逗号分隔）参数；`created_at` 或 `due_at` 作为时间范围字段需确认（建议按 `due_at`，无截止时间则按 `created_at`）。
- 前端在状态胶囊下增加一行「时间范围 + 课程类型 + 年级」筛选条，默认近 90 天，命中数实时显示。

**验收**

- 选「2026-11-01 ~ 2026-11-30 + 班课 + 高二」只返回同时满足三条的任务；
- 清空筛选恢复全量；筛选后分页总数正确；
- 旧任务（无 `course_type`）在「全部」可见，但选具体课程类型时不出现。

**依赖**：Q32（任务分类口径）、Q31（年级枚举）。

---

### R2 可预约时段：要一周课表，且能看到谁约了

**甲方原话要点**：现在能单独开放时段很好，但没有「一周总时间安排」；希望一页时间表看到本周全部时段，以及已预约 / 未预约 / 已结束 / 已消课状态；时段被约后，点击或下方小字显示学员姓名和基本信息。

**现状**

- 前端 `frontend/apps/mp/src/pkg-teacher/pages/slots/index.vue` 是「开放表单 + 平铺列表」，`load()` 不传 `from/to`，一次拉全部；没有周切换、没有网格。
- 后端 `GET /api/v1/slots` 已支持 `from`/`to`（`backend/internal/service/booking.go:97-123`）。
- `slotDTO`（`booking.go:15-26`）**已经返回** `booking_id`、`student_name`、`booking_status`；但只有姓名，没有年级、家长、出勤、消课状态。
- 时段状态 `slots.status`：`open/locked/completed/cancelled`；预约状态 `bookings.status`：`pending/approved/cancelled/completed/no_show`。

**差距**：前端没有周视图；时段详情缺学员基本信息；「已消课」目前要联查 `bookings.lesson_ledger_id` / `attendance` 才能判断，DTO 未暴露。

**建议方案**

- 新增「周课表」视图（可放在 `slots/index.vue` 顶部切换「列表 / 周表」）：
  - 顶部上一周 / 本周 / 下一周切换，显示 `11-24 ~ 11-30`；
  - 7 列（或手机端 7 行按天分组）网格，每格显示时间 + 状态点 + 学员姓名；
  - 状态色：可预约（绿）、待审核（黄）、已预约（青）、已完成/已消课（灰蓝）、未到课（红）、已取消（灰）。
- 点击格子弹出底部抽屉：时间、备注、学员姓名/年级、家长姓名、预约状态、出勤、是否已消课；未预约格子提供「取消时段」。
- 后端 `slotDTO` 增加 `student_id`、`student_grade`、`guardian_name`、`attendance`、`consumed`（由 `bookings` 联查），或新增 `GET /api/v1/slots/{id}` 详情接口。
- 周表数据一次只拉一周（`from`/`to`），避免全量。

**验收**

- 切到任意一周能看到该周所有时段，空格子可点开开放新时段（预填日期）；
- 已预约时段显示学员姓名；点开显示年级与家长；
- 已消课/未到课状态与预约审核页一致；
- 跨周切换不重复、不丢时段（含跨零点边界）。

**依赖**：Q36（周表交互深度）。

---

### R3 课时台账：增加「录播课服务」栏（按服务期，不按课时）

**甲方原话要点**：学生不只有按课时消费的；录播课是按**时长**消耗，买一期服务期只有三个月；希望在课时台账里再加一栏「录播课服务」，显示剩余时长、从什么时候到什么时候。

**现状**

- `lesson_accounts` 只有 `purchased_hours/used_hours/balance_hours/valid_until/status`；`lessonAccountDTO`（`backend/internal/service/lesson.go:14-24`）同样只有课时。
- 前端 `frontend/apps/mp/src/pkg-teacher/pages/lessons/index.vue` 只展示课时余额、已购、已用、有效期；充值/调整都按小时。
- `lesson_ledger` 只追加，按 `delta_hours` 记账，没有「天/服务期」概念。

**差距**：数据模型没有「服务期」对象；页面没有录播服务区；没有到期提醒。

**建议方案**

- 新增 `recording_services`（建议名）：
  - `id`、`student_id`、`name`（如「高一物理秋季录播」）、`start_at`、`end_at`、`status`（`active/expired/refunded`）、`note`、`created_by`、`created_at`、`updated_at`；
  - 剩余天数 = `end_at - today`，由服务端计算返回 `remaining_days`，不存冗余字段；
  - 一个学员可有多期，列表按 `end_at` 升序。
- 课时台账页改为两个分区：「按课时（现有）」+「录播服务」，后者卡片显示课程名、`2026-09-01 ~ 2026-12-01`、剩余 12 天、状态；剩余 ≤7 天标红。
- 新增接口：`GET/POST/PATCH /api/v1/students/{id}/recording-services`（owner/assistant 权限沿用课时台账：assistant 不可改，见 AGENTS §7）。
- 是否与「充值/退费」打通见 Q37；一期建议只做登记与展示，不接支付。

**验收**

- 给学员登记一期 3 个月录播服务后，课时台账出现该条目与剩余天数；
- 到期后状态自动显示「已到期」（按日期计算，不靠定时任务）；
- 同一学员多期服务按结束时间排序；
- 删除/退费有审计记录（至少 `audit_logs` 或备注）。

**依赖**：Q37（录播服务计费模型）。

---

### R4 学员档案分组：加「录播课」，并改为多标签组合筛选

**甲方原话要点**：现在只有班课在读、1 对 1 在读、待转化、咨询访客；要再加录播课。年级分布和学习状态分布怎么处理？按「班课」筛选时高二高三混在一起；希望做成多个标签栏（班课/录播/待转化/流失 + 初三/高一/高二/高三），可多选组合，统一选一类人。

**现状**

- `students.group_code` 是**单选**枚举：`class_active/one_on_one/intent/visitor`（`backend/migrations/000001_init.up.sql:42`）。
- `students.tags` 是 JSON 列（`000001_init.up.sql:31`），但列表接口完全没用它；`ListStudents` 只支持 `group`、`status`、`q`（`backend/internal/service/crm.go:153-164`，`data/crm.go:59-83`）。
- `students.grade` 是 `varchar(16)` 自由文本，没有枚举/校验；前端建档是普通输入框（`students/index.vue:338`，placeholder「年级，如 高一」）。
- 前端学员页只有一行分组胶囊（`students/index.vue:280-284`），无年级筛选、无多选。
- 家长门户资料可见性也直接依赖 `students.group_code`（`backend/internal/data/crm.go:748-757`、`material.go:390-391`），改分组模型会连带影响资料。

**差距**：数据模型是「一人一个分组」，甲方要的是「一人多个标签 + 多维组合筛选」；年级没有标准化。

**建议方案（推荐 A：保留主分组 + 增加标签体系）**

- `students.group_code` 保留为「主分组」，只用于兼容旧数据和默认归属，不再作为唯一筛选依据；
- 新增 `student_tags(student_id, tag_type, tag_value, created_at)`，`tag_type` 取值：
  - `course`：`class` / `one_on_one` / `recording`（录播）；
  - `grade`：`g1`…`g3`、`h1`…`h3`、`primary1`… 或统一 `grade` 枚举（Q31）；
  - `status`：`active` / `graduated` / `lost`（可与 `students.status` 同步，避免双写歧义）；
  - `custom`：老师自定义标签。
- 一个学员可同时有 `class` + `one_on_one` + `recording`，解决「既上班课又买录播」的真实情况；
- `GET /api/v1/students` 增加 `tags`（多值，逗号分隔）、`grade`（多值）、`match=and|or`；默认同一维度内 OR、不同维度间 AND（与甲方「多选组合」一致）；
- 前端学员页改为「搜索 + 多维筛选抽屉（课程类型 / 年级 / 状态 / 自定义标签，均可多选）+ 已选标签条」；
- 档案页展示标签组，可增删；新建学员时课程类型可多选；
- 资料可见性改为消费标签（见 R8），不再只看 `group_code`。

**验收**

- 一个学员同时勾选「班课 + 录播 + 高二」后，按「班课」或「录播」都能筛到；按「班课 + 高二」组合也能筛到；
- 按「班课 + 高二 + 高三」返回并集；再加「流失」则取交集；
- 旧数据迁移后每个学员至少有一个主分组标签，筛选结果与迁移前一致；
- 家长端资料可见性随标签变化，不再出现「1 对 1 学员只能看 1 对 1 资料」。

**依赖**：Q30（标签模型）、Q31（年级口径）。

---

### R5 任务分类：草稿/进行中/已结束之外，再按年级与课程类型分

**甲方原话要点**：任务界面分了草稿/进行中/已结束，但年级混乱、种类混乱：是录播课作业、班课作业还是 1 对 1 作业？全部混在一起。

**现状**：与 R1 同源；`tasks` 没有 `grade`、没有课程类型；`type` 是作业形态，不是课程类型。

**建议方案**：与 R1 合并实现，不单独做第二套筛选。额外补两点：

- 任务卡片显示 `班课 / 1对1` 徽标与年级范围（如「高二、高三」）；
- 新建任务时选择「课程类型」（班课/1对1）；年级由所选学员自动汇总，不允许手填以避免与学员档案不一致。

**注意**：甲方在同一段里说「录播课作业」，在 R7 又说「录播课没有作业，是时刻反馈」。这是**互相矛盾**的，必须先确认（Q33），否则任务类型会做错。

**验收**：同 R1；任务详情页也能看到课程类型与年级范围。

---

### R6 学生档案：增加「学情问题」与「作业汇总」

**甲方原话要点**：学生基本信息有了，但具体情况没有：是否有作业逾期、往期上传作业有没有分类汇总、每次评价/状态/问题有没有总结；希望按「某年某月某时孩子出现什么情况、有什么问题」形成学情时间线，并归纳成「学情问题」「作业汇总」等分类。

**现状**

- 跟进记录只有 `follow_ups`（`student_id`、`note`、`next_follow_up_at`、`created_by`），是 CRM 跟进，不是学情；
- 作业数据分散在 `tasks` / `task_assignments` / `submissions`，学员详情页没有聚合视图；
- `backend/internal/service/crm.go` 的 `PortalStudent` / 教师端学员详情只返回基础档案 + 最近作业，没有「逾期统计 / 历史作业分类 / 评价时间线」；
- 没有「评价」对象，批阅评语在 `submissions.comment` / `task_assignments.comment` 上。

**差距**：缺一个「学情」聚合层：既有自动汇总（作业/逾期/批阅），也有老师手写的时间线。

**建议方案**

- 新增 `student_observations`（学情记录）：
  - `id`、`student_id`、`category`（`study` 学情 / `homework` 作业 / `communication` 沟通 / `evaluation` 评价 / `other`）、`content`、`occurred_at`、`created_by`、`related_type`、`related_id`、`visible_to_guardian`、`created_at`；
  - 老师可在学员详情「+ 新增学情」；支持关联某次作业/预约；
- 学员详情页改为 Tab：「档案」「学情时间线」「作业汇总」「课时/服务」「预约」；
- 「作业汇总」由查询实时聚合，不新建汇总表：
  - 应交/已交/待批/逾期数量；
  - 近 20 次作业列表（标题、截止、状态、分数、评语）；
  - 按任务形态（常规/订正/试听/打卡）分组计数；
- 时间线合并两类来源：手写 `student_observations` + 自动事件（作业逾期、被打回、批阅完成），自动事件在查询时派生，避免双写；
- 家长端是否展示学情时间线见 Q34；建议默认仅老师可见，单条可勾选「家长可见」。

**验收**

- 学员详情能看到「应交 12 / 已交 10 / 待批 1 / 逾期 1」且与任务列表一致；
- 新增一条学情后立即出现在时间线，时间倒序；
- 自动事件（如 11-20 作业逾期）无需手工录入即可出现；
- 家长端不可见内部学情（除非勾选可见）。

**依赖**：Q34（学情范围与家长可见性）。

---

### R7 新增「录播课体系」：自主上传 + 老师反馈

**甲方原话要点**：录播课体系区别于班课和 1 对 1：学生根据自主情况听课、做练习，然后把做过的练习和课堂笔记痕迹上传；这不是任务，家长端/学生端要有独立的「录播提交」窗口自主上传，老师查看上传情况并给反馈。

**现状**

- 家长端只有「任务提交」（`portal/tasks` → `POST /api/v1/portal/tasks/{id}/submit`），提交对象必须是 `task_assignments`；
- 没有「非任务」的上传入口；
- 资料库只有老师上传、家长下载（`portal/materials.vue`），不能反向提交；
- 没有录播课程/服务对象（见 R3）。

**差距**：缺独立提交对象、缺老师反馈队列、缺家长端入口、缺文件存储校验与状态机。

**建议方案**

- 新增 `recording_submissions`：
  - `id`、`student_id`、`guardian_id`、`title`、`note`、`file_ids`（JSON）、`submitted_at`、`status`（`pending` / `reviewed` / `returned`）、`feedback`、`feedback_by`、`feedback_at`、`score`（可选）、`created_at`；
  - 家长端「录播提交」页：选学员 → 填标题/说明 → 上传图片/文件（复用 `wx.cloud.uploadFile`）→ 提交；列表显示「待反馈/已反馈」；
  - 教师端「录播反馈」页：待反馈队列 → 查看附件 → 写评语/打回 → 家长可见；
  - 提醒：复用站内信/订阅消息，新增事件类型（提交→通知老师、反馈→通知家长），需扩展 `notifications` 的教师维度（TODO P1 AF-07 同源问题）。
- 归属：录播提交**不进入任务统计**，独立计数，避免污染作业应交/已交口径。

**验收**

- 家长能上传 1~N 张图/文件并提交，提交后老师端出现待反馈；
- 老师反馈后家长端状态变为「已反馈」并看到评语；
- 未绑定/越权学员不可提交（404）；
- 文件类型/大小校验与作业提交一致；
- 录播提交不计入任务「已交/待批」。

**依赖**：Q29（已确认立项 A）、Q33（已确认：录播不建任务）、Q38（已确认：提交与反馈形态 A）。

---

### R8 资料可见性：从「单一分组」改为标签化多维可见

**甲方原话要点**：学生类型只有「1 对 1 在读」，点开可看资料就只有 1 对 1 的针对性资料；太单一，涉及标签性问题。

**现状**

- `material_visibility(category_id, group_code, visible)` 是「6 分类 × 4 分组」矩阵（`backend/migrations/000011_materials.up.sql:24-27`）；
- 家长门户三重过滤：`published` + `visible=1` + 学员 `group_code` 匹配 + 家长/学员 `active`（`backend/internal/data/material.go:390-391`、`crm.go:748-757`）；
- 因此一个学员只有一个 `group_code`，只能命中一组资料。

**差距**：可见性维度只有「分组」，没有「课程类型标签 / 年级 / 单个学员」；与 R4 的标签体系不匹配。

**建议方案（推荐 A）**

- 保留「分类 × 分组」作为默认矩阵（兼容旧资料），新增 `material_audiences(material_id, audience_type, audience_value)`：
  - `audience_type`：`group` / `course` / `grade` / `student`；
  - 语义：同一资料的多条 audience 之间 **OR**；资料未配置 audience 时回退到分类矩阵；
- 家长可见 = 资料已发布 且（命中任一 audience 或回退矩阵命中）；
- 教师端资料编辑增加「可见范围」：课程类型多选、年级多选、指定学员；
- 资料列表显示可见范围摘要（如「班课 · 高一/高二」）。

**验收**

- 同时有班课 + 录播标签的学员能看到两类资料；
- 只配「高二」的资料，高一学员看不到；
- 指定学员资料只有该学员家长可见；
- 旧资料不改配置时行为与现在一致。

**依赖**：Q35（资料可见性模型）。

---

## 2. 现状能力矩阵

| 能力 | 后端 | 前端 | 结论 |
| --- | --- | --- | --- |
| 任务按状态/关键词筛 | ✅ | ✅ | 已有 |
| 任务按时间/年级/课程类型筛 | ❌ | ❌ | R1/R5 新增 |
| 时段按 from/to 查 | ✅ | ❌（未传） | R2 只需前端 + DTO 补字段 |
| 时段显示预约学员姓名 | ✅ `slotDTO.student_name` | ✅ 小字 | 已有，缺年级/家长/消课 |
| 周课表视图 | ❌（无聚合接口） | ❌ | R2 新增前端，后端可复用 slots |
| 课时台账（按小时） | ✅ | ✅ | 已有 |
| 录播服务期 | ❌ | ❌ | R3 新增 |
| 学员单选分组 | ✅ | ✅ | 已有 |
| 学员多标签/年级组合筛选 | ❌ | ❌ | R4 新增 |
| 学情时间线/作业汇总 | ❌ | ❌ | R6 新增 |
| 录播自主提交 + 反馈 | ❌ | ❌ | R7 新增 |
| 资料按分组可见 | ✅ | ✅ | 已有 |
| 资料按标签/年级/学员可见 | ❌ | ❌ | R8 新增 |

---

## 3. 建议交付批次（M10 候选）

> 批次按「先解锁筛选与展示，再做闭环」排；每批都应该独立可上线、可回滚。最终排期以 Q29 答复为准。

### M10-A 标签与台账（低风险，先做）

- 迁移：`student_tags`、`recording_services`（建议 `000013`）；
- 后端：学员标签 CRUD、多标签筛选、录播服务 CRUD、`lesson-accounts` 返回服务期；
- 前端：学员页多维筛选、档案标签编辑、课时台账「录播服务」分区；
- 交付后甲方能先看到「录播课」标签与剩余天数。

### M10-B 任务筛选 + 周课表（中风险）

- 迁移：`tasks.course_type`、`task_grades`（建议 `000014`）；
- 后端：任务筛选参数与索引、`slotDTO` 补学员/出勤/消课字段；
- 前端：任务筛选条、周课表视图 + 时段详情抽屉；
- 交付后解决「任务混杂」与「预约看不清」。

### M10-C 录播闭环 + 学情汇总（高风险，依赖 Q29/Q33/Q34/Q38）

- 迁移：`recording_submissions`、`student_observations`、`material_audiences`（建议 `000015`）；
- 后端：录播提交/反馈、学情时间线、作业汇总聚合、资料 audience 判定；
- 前端：家长端「录播提交」、教师端「录播反馈」、学员详情 Tab、资料可见范围编辑；
- 通知：提交/反馈站内信 + 订阅消息（依赖 `notifications` 教师维度）。

---

## 4. 数据模型变更草案（仅提案，未落库）

```text
student_tags
  id, student_id, tag_type, tag_value, created_at
  UNIQUE(student_id, tag_type, tag_value)
  KEY idx_student_tags_type_value(tag_type, tag_value)

recording_services
  id, student_id, name, start_at, end_at, status, note, created_by, created_at, updated_at
  KEY idx_recording_services_student(student_id, end_at)

tasks 追加
  course_type varchar(16) NULL   -- class / one_on_one（recording 待 Q33）

task_grades
  task_id, grade
  PRIMARY KEY(task_id, grade)

recording_submissions
  id, student_id, guardian_id, title, note, file_ids json, submitted_at,
  status, feedback, feedback_by, feedback_at, score, created_at
  KEY idx_recording_submissions_student(student_id, submitted_at)
  KEY idx_recording_submissions_status(status, submitted_at)

student_observations
  id, student_id, category, content, occurred_at, created_by,
  related_type, related_id, visible_to_guardian, created_at
  KEY idx_student_observations_student(student_id, occurred_at)

material_audiences
  id, material_id, audience_type, audience_value
  UNIQUE(material_id, audience_type, audience_value)
```

注意 MySQL 5.7：JSON 列写入必须 `string(payload)`；`CHECK` 只解析不执行，枚举校验必须在 Go 侧再做；不能用部分唯一索引，`student_tags` 用普通唯一键即可。

---

## 5. 风险与影响面

1. **范围风险（最高）**：录播课、学情分析在 README §13 / TODO「明确不做」里；立项前必须改文档 + 写 ADR，否则违反 AGENTS.md §11。
2. **类目风险**：个人主体 + 工具类目（Q19）下，出现「录播课程/售卖/服务期」文案可能被审核认为教育培训；建议界面用「学习服务期/自主练习反馈」，不出现售课、报班、价格。
3. **模型风险**：`group_code` 被资料可见性、门户、通知、看板多处引用；改成多标签必须一次性梳理所有引用（`grep group_code`），并保留回退语义。
4. **任务口径风险**：录播提交若混入 `task_assignments`，会污染「应交/已交/逾期」统计；必须独立表、独立计数。
5. **性能风险**：任务按年级筛选若用 JSON 或 `LIKE` 会全表扫；用 `task_grades` 关联表 + 索引。
6. **前端体积**：新增 4~6 个页面/组件，教师分包当前体积需在实现前核对（主包 ≤1.5MB，分包 ≤4MB）。

---

## 6. 待定夺问题索引

| 编号 | 问题 | 影响 |
| --- | --- | --- |
| Q29 | 录播课体系是否立项，放一期还是二期 | ✅ 已确认 A：立项，分阶段 M10-A/M10-C |
| Q30 | 学员课程类型：单选主分组 vs 多标签 | R4/R5/R8 的表结构 |
| Q31 | 年级是否统一枚举并迁移存量 | R1/R4 的筛选口径 |
| Q32 | 任务课程类型是显式字段还是从学员派生 | R1/R5 |
| Q33 | 录播课到底有没有「作业任务」 | 任务类型与录播提交是否二选一 |
| Q34 | 学情汇总范围与家长是否可见 | R6 的表与页面 |
| Q35 | 资料可见性：矩阵扩展 vs 逐份 audience | R8 |
| Q36 | 周课表交互深度：只读 / 可点开 / 可拖拽 | R2 工作量 |
| Q37 | 录播服务期是否建课程商品表、是否接支付 | R3 模型 |
| Q38 | 录播提交的反馈形态（评语/评分/打回） | R7 状态机 |

---

## 7. 下一步

1. 迁移 000013–000015 在 MySQL 5.7 空库执行 up/down/up；
2. 在宿主/CI 跑 `pnpm build:mp-weixin`（当前 DSH 沙箱报 `spawn EPERM`，非代码问题）；
3. 真机走查 M10 页面（标签筛选、周课表、录播提交/反馈、学情）；
4. 录播通知（教师维度）与门户「录播待反馈」计数；
5. 按反馈继续补资料「指定学员」UI 与学员详情页整页 Tab 化。
