# HM-Lesson 待办与路线图

> **当前版本：v1.6.7**（1.6 系列第 8 个版本）｜最后更新：2026-12-01
> 代码基线：`main` @ `67f4c4f`；M10（学员标签/录播/周课表/学情）与 P0.6（班级选学员、任务图片、提交 diff、教师排课表）已部署至 v1.5.1，当前代码 v1.6.7 待发布；迁移 18 个已在线上库执行；三条订阅消息模板实测 `sent`。
> 生产数据已于 2026-11-29 清理完毕：只保留 owner、内部 `system`、6 个资料分类、24 条可见性矩阵与迁移记录，其余业务表为空。
> 生产服务：微信云托管 `hm-lesson`（环境 `prod-d8gq8vzftc39caa5b`），MySQL 5.7.18 + COS，`HM_WX_CALL_MODE=cloud`
> 规则：完成一项就勾选；不要在生产库造测试数据；代码/部署/权限约定见 [`AGENTS.md`](AGENTS.md)，上手先读 [`HANDOVER.md`](HANDOVER.md)。

---

## 0. 里程碑状态总览

| 里程碑 | 内容 | 代码 | 生产验证 |
| --- | --- | --- | --- |
| M1 | 骨架、多老师认证、云托管部署 | 完成 | ✅ |
| M2 | CRM、Excel 导入、家长门户 | 完成 | ✅ |
| M3 | 任务/作业/批阅/站内通知 | 完成 | ✅（相机与上传待真机） |
| 订阅消息 | 一次性额度 + 投递 worker + 家长开关 | 完成（`000006`） | ✅ 三模板实测 sent（2026-11-29），待真机点开 |
| M4 | 一对一预约 + 课时台账 | 完成（`000007`/`000008`） | ✅ 线上 19/19 探针 |
| M5-a | 学员删除 + 内部系统账号 | 完成（`000010`） | ✅ |
| M5-b | 学习资料库 | 完成（`000011`） | ✅ 探针覆盖，真机下载待验 |
| M6 | 通知回执 + 催办 + 48h 再推 + 回执 xlsx | 完成（`000012`） | ✅ 线上探针：建→改→发送→回执→导出全链路（测试家长） |
| M7 | 班课（班级/成员/课次与出勤） | 完成（`000012`） | ✅ 线上探针：建班→加成员→记课→详情→归档 |
| M8 | 家长门户五卡 | 完成 | ⏳ 待真机 |
| M9 | 看板四组（60 秒缓存） | 完成 | ✅ 线上 `groups=4`；真机核对数字待做 |

迁移总数 **18**（`000001`~`000018`）。`go build/vet/test`、`gofmt -l .`、`vue-tsc --noEmit` 全绿；`pnpm build:mp-weixin` 需在宿主/CI 复跑（DSH 沙箱 `spawn EPERM`）。

---

## P0：下一次对话优先做

### 1. 发布状态（v1.6.7，待发布）

- [ ] 版本号 1.6.7 待提交，提交后由用户推送并发布；发布后 `/healthz` 应返回 `"version":"1.6.7"`
- [x] 迁移 `000001`~`000018` 已在线上库执行（含 M10、排课表、教师站内通知）
- [x] 线上冒烟：订阅三模板 `sent`、排课日期/冲突/点名、班级选学员、任务图片、学员新建带 `course_tags`
- [ ] 小程序重新构建并上传体验版（含 M10、P0.6、SQL 控制台写确认；构建需在宿主/CI 跑 `pnpm build:mp-weixin`）
- [ ] CI `gofmt` 与 `backend` job 复跑确认全绿

### 2. 订阅消息闭环（链路已通，三模板已实测 sent）

代码已全量落地；缺模板 ID 时整条链路 no-op（只发站内信），不影响发布与批阅。

- [x] 云调用通道打通：`HM_WX_CALL_MODE=cloud`，启动日志出现「使用云调用通道」
- [x] 云调用 URL 白名单：`http://api.weixin.qq.com/cgi-bin/message/subscribe/send`（漏配报 85107 / HTTP 502）
- [x] 三个模板已配并实测 `sent`（2026-11-29）：
  - `task_published` `qV_nVYIcFpaTP71yWyu-6JvxPEhioIGjm2Ma8ULBP7w`（`thing6`→title、`time4`→due_at）
  - `task_reviewed` `sGMo9NYSgjbfDqjELPgm2dflU62XQgR6KW1bJLFwjaw`（`thing1`→title、`number2`→score）
  - `task_returned` `fMq7BQ9v0jezbxs5bGL7FjCVSsEaRPQRCaHw8xqnq38`（`thing2`→student、`thing1`→title、`thing3`→reason）
- [ ] 真机点开服务通知，确认落地页正确
- [ ] 家长拒绝授权时业务不报错、不重复弹

配置格式（`docs/deploy-wechat-cloudrun.md` §7.1）：

```json
{"task_published":{"id":"qV_nVYIcFpaTP71yWyu-6JvxPEhioIGjm2Ma8ULBP7w","fields":{"thing6":"title","time4":"due_at"}},"task_reviewed":{"id":"sGMo9NYSgjbfDqjELPgm2dflU62XQgR6KW1bJLFwjaw","fields":{"thing1":"title","number2":"score"}},"task_returned":{"id":"fMq7BQ9v0jezbxs5bGL7FjCVSsEaRPQRCaHw8xqnq38","fields":{"thing2":"student","thing1":"title","thing3":"reason"}}}
```

### 3. 上线安全收尾

- [ ] 关闭云托管「公网访问」（当前临时公网 URL 仍开放，仅联调用）
- [ ] 删除环境变量 `HM_BOOTSTRAP_PASSWORD`
- [ ] 轮换 MySQL root 密码；新建只对 `hm_lesson.*` 有权限的应用账号（`HM_DB_DSN` 或 `MYSQL_*` 记得同步改）
- [ ] 备份演练：云托管 MySQL 备份 + COS 版本/生命周期
- [ ] 图片/文件上传补服务端校验：MIME、大小、图片解码、对象键由服务端生成

### 4. 真机验收清单（逐条打勾）

- [ ] M3：相机拍照 → `wx.cloud.uploadFile` → fileID → 提交；教师批改图回看
- [ ] M5-b：上传一份讲义 → 家长端下载并 `wx.openDocument` 打开；无权分组看不到
      （线上已验证分组过滤与下载日志；`wx.cloud.downloadFile` 真机未验）
- [x] M6：发布通知 → 家长在消息中心确认 → 教师看到已确认数（线上探针已覆盖；催办的 UI 点按待真机）
- [ ] M7：建班、加成员、记一次课（出勤三态）
- [ ] M8/M9：门户五卡数字与看板四组数字一致
- [ ] 家长密码登录、绑定码首次设密、初始密码转告、删除保护 409
- [ ] `system` 登录、成员管理看不到它、控制台查询/增删改与操作记录、改密后重启仍生效
- [ ] 新页面输入框与按钮不再裁字/变形（已按 88rpx + view 磁贴修，待前端重新上传）

### 5. 测试数据清理（2026-11-29 已完成）

- [x] 旧任务、测试通知、空班级、课时/排课/资料/导入批次等业务数据全部清空
- [x] 测试学员 `test`、家长账号、绑定码、`student_guardians`、`guardians` 已删除
- [x] `audit_logs` 已清空（仅保留清理动作产生的 1 条记录）
- [x] 保留：owner 与内部 `system`、6 个资料分类、24 条分类×分组可见矩阵、17 条迁移记录

> **不要把任何测试账号或密码写进仓库。** 探针脚本一律从 `HM_PROBE_PHONE`、`HM_PROBE_PASSWORD`、`HM_GUARDIAN_PHONE`、`HM_GUARDIAN_PASSWORD` 读取；缺失时脚本应直接报错退出。上线前请在控制台删除 `HM_BOOTSTRAP_PASSWORD` 与 `HM_SYSTEM_PASSWORD`，并在小程序内改掉 owner 与 `system` 的密码。

---

## P0.5 甲方新需求迭代（2026-11-29，M10）

> **状态：M10 主链路已部署（线上 v1.5.1，当前代码 v1.6.7 待发布）；线上冒烟覆盖健康检查、登录、标签/任务/时段筛选、学情/作业汇总、录播服务 CRUD、资料 audience。`student_name` 列冲突已修复并上线。迁移 `000013`–`000015` 已在线上库执行。** 落地规格见 [`docs/m10-implementation.md`](docs/m10-implementation.md)，需求拆解见 [`docs/requirements-2026-11-29-client-feedback.md`](docs/requirements-2026-11-29-client-feedback.md)。
> **范围边界**：录播只做服务期 + 练习/笔记自主提交与教师反馈，不做视频托管/播放/售课、不接支付；录播不建任务（Q33）。迁移 `000013`–`000015` 与代码同步更新 data-model/HANDOVER。
> **已验证**：`go build ./...`、`go vet ./...`、`go test ./...` 通过；`pnpm exec vue-tsc --noEmit` 通过；`pages.json` 结构校验通过。**仍待**：迁移空库 up/down/up；`pnpm build:mp-weixin` 在 DSH 沙箱报 `spawn EPERM`（非代码问题），需宿主/CI 重跑。

### A. 标签与课时台账（M10-A）— 后端/页面已完成，待迁移验证

- [x] 迁移 `000013`：`student_tags`、`recording_services`、`material_audiences` + 年级归一
- [x] `GET /api/v1/students` 支持 `groups/grades/courses`（逗号多值；同字段 OR、跨字段 AND）；未加通用 `tags`/`match` 参数
- [x] 学员页：分组 chips + 年级多选 + 课程标签多选；列表卡片显示标签（未做抽屉式筛选）
- [x] 学员档案：`course_tags` 读写、空值按 group_code 推断；年级枚举与中文别名归一（旧数据迁移）；新增/编辑表单均已支持年级与课程标签
- [x] 课时台账「录播服务」分区：服务名、起止、剩余天数、≤7 天标红、登记/删除
- [x] 录播服务 CRUD：`GET/POST /api/v1/students/{id}/recording-services`、`PATCH/DELETE .../{sid}`、`GET /api/v1/recording-services` 总览
- [x] 资料可见性：`material_audiences` CRUD + 门户 OR 命中 + 无配置回退分类矩阵

### B. 任务筛选 + 周课表（M10-B）— 已完成

- [x] 迁移 `000014`：`tasks.course_type`、`task_grades`；发布时按受众学员年级写入
- [x] `GET /api/v1/tasks` 支持 `from/to/course_type/grade`；时间 `COALESCE(due_at, created_at)`
- [x] 任务列表筛选条：课程类型 + 年级 + 起止日期 + 重置；卡片显示课程类型/年级；新建选课程类型
- [x] `slotDTO` 补 `student_id/grade/guardian_name/attendance/consumed_at`
- [x] 周课表：上周/本周/下周切换、7 天分组、状态色、点击详情抽屉、按周拉取

### C. 录播闭环 + 学情汇总（M10-C）— 主链路已完成，通知/自动事件未做

- [x] 迁移 `000015`：`recording_submissions`、`student_observations`
- [x] 家长端「录播提交」页：选学员 → 标题/说明 → 最多 9 图 → 提交；列表显示待反馈/已反馈/反馈内容与分数
- [x] 教师端「录播反馈」队列：查看附件 → 评语/评分/通过/打回
- [x] 学员详情新增「学习档案」区：学情 / 作业汇总 / 录播服务三 Tab（未把整页改成档案/课时/预约大 Tab）
- [x] 作业汇总实时聚合：应交/已交/已批/逾期 + 近 20 条（标题、截止、状态、分数、是否逾期）
- [x] 学情时间线：手写记录 + 逐条家长可见开关（自动事件合并未做）
- [x] 录播提交独立计数，不进任务统计
- [ ] 通知：录播提交通知老师、反馈通知家长（依赖 `notifications` 教师维度，与 P1 AF-07 合并）
- [ ] 门户首页「录播待反馈」计数
- [ ] 迁移 `000013`–`000015` 在 MySQL 5.7 空库 up/down/up 验证
- [ ] `pnpm build:mp-weixin` 在宿主或 CI 重跑（当前沙箱 `spawn EPERM`）
- [ ] 真机走查：标签筛选、任务日期筛选、周课表、录播提交/反馈、学情时间线

---

## P0.6 2026-11-29 追加需求（已实现、已提交、已上线）

> 状态：代码已完成，线上部署至 v1.5.1（v1.6.7 待发布）；`go build/vet/test`、`vue-tsc` 通过；截至 P0.6 迁移总数 17（新增 `000016_task_files`、`000017_course_schedules`）；提交 `b1743af`，线上修复 `76f2b79`、`7cc11c0`。

- [x] 新建班级时可勾选学员：创建班级后自动 `POST /classes/{id}/members`
- [x] 任务发布图片：迁移 `000016_task_files`（`tasks.file_ids`）、教师新建任务最多 9 图、教师任务详情与家长任务详情展示要求图
- [x] 提交作业 diff：家长任务详情「对比最近两次」行级对比文字 + 两次图片并排（`src/utils/text-diff.ts`）
- [x] 教师排课表接后端：迁移 `000017_course_schedules`；`GET/POST /api/v1/schedules`、`GET /schedules/teachers`、`GET/PATCH/DELETE /schedules/{id}`；周视图按范围拉取、按老师筛选，详情页点名（含补记）、作业状态、课堂表现、课堂照片、保存/删除全部落库；前端不再使用本地存储
- [x] 排课表增强：点名“已到”同事务扣 1 课时（`lesson_ledger_id` 幂等，余额不足/过期只标出勤）、同老师/同学员时间冲突 409、连续 1/2/4/8 周重复、照片 cloud fileID 校验（≤6、去重）
- [ ] 排课表遗留：点名改成请假/缺席不自动退课时（需手工 adjust）、跨天/跨周批量冲突提示优化
- [ ] 任务图片与 diff 真机验收；迁移 `000016`、`000017` 空库 up/down 验证
- [x] 提交并发布（`b1743af`、`76f2b79`、`7cc11c0`）

---

## P0.7 2026-11-30 甲方第二轮反馈（代码已改，未提交、未发布）

> 状态：后端 + 小程序代码已改，`go build/vet/test`、`vue-tsc` 通过；未 commit、未发布。根因与细节见 HANDOVER §0.7。

### 已修复（待提交 + 真机验证）

| # | 端口 | 问题 | 涉及页面/文件 | 状态 |
| --- | --- | --- | --- | --- |
| 1 | 后端 | 学员解除归档回「在读」后家长仍停用 | `data/crm.go syncGuardianStatus` | 已改 |
| 2 | 后端 | 家长端学员详情 1054（`expires_at`/`kind`/`note`） | `data/crm.go PortalStudent` | 已改 |
| 3 | 后端 | 批改未打分时 `number2` 空导致 47003 | `data/task.go`、`biz/subscribe.go` | 已改 |
| 4 | 前端 | 预约审核看不到「通过/驳回」，红点挂在「可预约时段」 | `pkg-teacher/pages/slots/index.vue`、`workbench/index.vue` | 已改 |
| 5 | 前端 | 登记服务期填一项就退出（点空白误关 sheet） | `pkg-teacher/pages/lessons/index.vue` | 已改 |
| 6 | 前端 | 老师看不到两次作业对比入口 | `pkg-teacher/pages/task/index.vue` + `utils/text-diff.ts` | 已改 |
| 7 | 前端 | 布置作业图片入口只有小字可点，不醒目 | `pkg-teacher/pages/tasks/index.vue` | 已改 |
| 8 | 前端 | 录播服务剩余天数来源无说明 | `pkg-teacher/pages/lessons/index.vue` 文案 | 已改 |

### 前端专项（本轮新记录，未修，纳入工作 0）

- [x] **F1 家长门户快捷入口文字被截断**：`pages/portal/index.vue` 四个按钮并排，显示成「学习资 / 录播提 / 消息中 / 作业档」；改为 2×2 网格，保证 4 个字完整
- [x] **F2 时段详情年级显示原始枚举**：`pkg-teacher/pages/slots/index.vue` 显示 `g3`，已映射为「高三」
- [x] **F3 作业汇总口径待核对**：确认 `submitted` 只统计 `status='submitted'`（待批），「已交」文案已改为「待批」
- [ ] **F4 待审核预约徽标与列表一致性**：工作台角标、时段页角标、预约审核列表三处数字同源，避免出现「角标 1 但列表空」
- [ ] **F5 真机验收**：任务图片入口、两次提交对比、时段审核按钮、服务期弹层、多孩子切换（P0.7-b）

> 以上 F1/F2 直接进工作 0 一起改；F3/F4 先核对接口口径，确认是文案问题还是计数问题。

### P0.7-b 家长绑定多个学员（2026-11-30，前端已完成待提交）

> 甲方明确：一个家长本来就可以绑定多个学员（双胞胎/二胎），不能按“一个家长一个学员”设计。
> **本轮只记录，不动代码**；前端后续同样要改。

确定规则（2026-11-30 补充）：
- 老师发邀请码给家长，家长凭码绑定 = 老师知情，**不走待审批**。
- 家长在绑定页挑选/确认要绑的学员。
- 老师事后在「学员详情 → 家长账号」查看绑定情况并进行审核（可解除/停用）。
- 无邀请码的手机号自助申请，仍走「老师待审批」。
- Excel 导入带家长手机号仍自动绑定（老师本人操作，视为已授权）。

现状缺口：
- `POST /auth/bind-request` 只按手机号查家长：已 `active` 直接返回 `active`，老师侧看不到“加绑第二个学员”的申请。
- 家长端 `pages/bind/index.vue` 只有首次申请，没有“已登录后再绑一个学员”的入口；绑定码登录页也无法加绑。
- 老师端学员详情只有「家长绑定码」，没有已绑定家长列表，无法事后审核/解除。
- 邀请码当前是**按学员生成**（`POST /students/{id}/binding-codes`），家长没有“挑选学员”的步骤。

目标流程（待实现）：
- [x] 家长端：已登录后新增「添加学员」；输入邀请码 → 展示该码对应学员卡片（姓名/年级/学校）让家长确认 → 绑定；已绑定则提示并直接切换
- [x] 家长端：门户首页/学员切换支持多个孩子；绑定成功提示“已绑定，可在首页切换学员”
- [x] 后端：邀请码绑定支持已登录家长加绑，重复绑定幂等；`student_guardians` 允许多行
- [x] 老师端：学员详情新增「家长账号」区，列出绑定家长（手机号/状态/绑定时间），可解除绑定或停用（2026-11-30 已实现，待提交）
- [x] 后台：老师发码记录保留（谁、何时、给哪个学员），便于事后核对
- [x] 方案 A 已确认（2026-11-30）：邀请码仍**按学员生成**；家长输码后展示该学员卡片（姓名/年级/学校）确认绑定；双胞胎各发一个码分别加绑；**不做**“通用码 + 从全库挑学员”

### P0.7-c 通知与录播练习（2026-11-30 记录，未开工）

> 甲方反馈：老师布置的录播练习学生收不到通知、老师批阅录播练习学生也收不到通知；小程序没有红点；资料下发、老师发通知建议也加微信通知；另外老师应该能布置录播练习。

现状（已核对）
- **录播练习不能布置**：`tasks.course_type` 只有 `class/one_on_one`（ADR-035 明确排除 recording）；`recording_submissions` 只能家长在 `pages/portal/recording.vue` 自主提交，没有教师下发、截止时间、assignment 状态。
- **通知只有家长维度**：`notifications.guardian_id NOT NULL`，无法给老师发；只有 `task_published/task_reviewed/task_returned` 三个模板；资料下发、通知发布没有投递。
- **红点缺失**：教师工作台只有预约角标；家长门户/消息中心没有未读角标；录播反馈页无「待反馈」计数。

待做（按优先级）
- [x] N1 **教师布置录播练习**（工作 4 已完成）：`tasks.course_type` 支持 `recording`；教师端新建任务可选「录播练习」并自动筛选/勾选 `course_tags` 含 recording 的学员；家长「我的任务」显示「录播练习」标识；复用 `task_assignments/submissions` 与现有批阅
- [x] N2 录播练习发布 → 家长订阅消息：直接复用现有 `task_published` 模板与 ID（`qV_nVYIcFpaTP71yWyu-6JvxPEhioIGjm2Ma8ULBP7w`，`thing6` 练习名、`time4` 截止），发布走同一投递
- [x] N3 录播练习/作业反馈 → **仅站内**：不再申请 `recording_reviewed`，反馈/打回写通知，家长门户弹窗 + 消息中心未读；复用现有 `task_reviewed`/`task_returned` 仅在已授权时使用
- [x] N4 家长提交录播练习 → 教师站内红点：`staff_notifications`（`000018`）+ 工作台/消息页未读
- [x] N5 资料下发 → **仅站内**：放弃新模板 `material_published`，发布时写家长 `notifications`，门户弹窗 + 消息中心
- [x] N6 老师发通知 → **仅站内**：放弃新模板 `notice_published`，通知发布/回执继续走站内消息与红点
- [x] N7 红点：家长端消息中心红点已随未读通知显示（2026-11-30）；教师站内通知表 `staff_notifications`（`000018`）已建，学员提交作业/提交预约申请会写一条给任务创建人或时段老师；教师端「消息中心」页与工作台未读角标已完成
- [x] N8 ~~新模板申请说明 + `HM_WX_SUBSCRIBE_TEMPLATES` 扩展~~ **已砍（2026-12-01，用户明确）**：三个新模板（录播反馈/资料下发/老师通知）未审核通过，不再申请；所有提醒只做小程序内站内通知 + 红点 + 弹窗，不依赖微信订阅消息。

### 通知策略变更（2026-12-01，用户确认）

- **砍掉** `recording_reviewed`、`material_published`、`notice_published` 三个待申请模板，`HM_WX_SUBSCRIBE_TEMPLATES` 不再扩展。
- 站内提醒为唯一交付口径：家长 `notifications`（门户弹窗 + 消息中心未读）、教师 `staff_notifications`（工作台/消息页未读）。
- 已有 `task_published`/`task_reviewed`/`task_returned` 的投递代码保留；模板未配置/未通过时自动 no-op，不影响站内提醒。
- 原「微信模板申请（条目：类型）」表作废，保留作历史记录：
- [x] N9 **教师删除权**：通知（含已有回执，级联删 `notice_receipts`）、任务（含已发布/已结束，级联删 `task_assignments`/`submissions`/相关通知）、单份作业提交都可被老师删除；二次确认 + 审计，家长端同步消失（提交 `feat(teacher): 通知/任务/提交删除权`）
- [x] ~~N10 录播提交流重构~~ **已废止（2026-12-01，ADR-043 回退）**：甲方明确录播学生不由老师布置作业，改为学生自主多次提交、老师逐次反馈。以下为历史记录：
  - [x] ~~后端：`tasks.course_type` 允许 `recording`；发布按 `course_tags` 含 recording 下发（也允许老师手动选）；提交/批阅复用 `task_assignments`/`submissions`（`file_ids` 已支持图片）。~~
  - [x] ~~教师端：「录播练习」页改为读取 `GET /reviews` 中 `course_type=recording` 的待批阅队列，进入任务详情批阅；工作台入口文案同步。~~
  - [x] ~~家长端：「录播提交」改为「录播练习」任务列表 + 任务详情提交，不再直接 POST `/portal/recording-submissions`。~~
  - [x] ~~旧链路降级：删除写路由，保留两个 GET 只读。~~
  - [x] ~~文档：ADR-040「录播练习纳入任务体系」，修订 ADR-033/Q33。~~
  - 回退见工作 7-C 与 ADR-043。

微信模板申请（条目：类型）
| 用途 | 公共模板库搜索词 | 类型 | 关键词 |
| --- | --- | --- | --- |
| 录播练习发布 | 复用现有「作业发布通知」 | 一次性订阅 | `thing6` 练习名称、`time4` 截止时间 |
| 录播练习反馈 | 练习反馈通知 / 作业批改完成通知 | 一次性订阅 | `thing` 学员姓名、`thing` 练习名称、`thing` 反馈内容 |
| 资料下发 | 资料更新通知 | 一次性订阅 | `thing` 资料名称、`time` 更新时间 |
| 老师通知 | 通知提醒 / 班级通知 | 一次性订阅 | `thing` 通知标题、`time` 发布时间、`thing` 通知内容 |

> 以上为历史申请表，**2026-12-01 已作废**：三个新模板未审核通过，不再申请；提醒只做小程序内站内通知。

### 实施计划（6 次工作 / 6 次提交）

> 前端开工前必须加载 skill：`frontend-design`（视觉方向）+ `ui-ux-pro-max`（设计规范/评审）；并遵守 AGENTS §9（设计令牌、三态、loading、主包/分包体积）。

- **工作 0 · 收尾**：提交 P0.7 八项修复 + 前端 F1（门户按钮截断）、F2（年级枚举映射）、F3（文案改「待批」）+ TODO/HANDOVER
  - commit `fix(p0.7): 家长联动、预约审核、门户入口与教师 diff`
- **工作 1 · 后端（已完成，待提交）**：邀请码加绑（已登录家长）、重复绑定幂等、学员家长列表/解除/停用、发码记录查询；`crm_binding_test.go` 覆盖校验/幂等/解绑
  - commit `feat(binding): 邀请码加绑与学员家长账号管理`
- **工作 2 · 家长端（已完成，待提交）**：新增 `pages/portal/add-student`（输码预览学员卡→确认加绑）、`utils/portal-student.ts`（选中态持久化/解析/年级分组文案）；门户「我的孩子」切换 + 各页 `student_id` 按孩子过滤；`vue-tsc` 通过
  - 资料页暂未按孩子过滤（`/portal/materials` 仍返回家长维度并集），后续单独处理
  - commit `feat(portal): 家长添加学员与多孩子切换`
- **工作 3 · 教师端**：学员详情「家长账号」列表（手机号/状态/绑定时间）、解除/停用二次确认
  - commit `feat(teacher): 学员详情家长账号审核`
- **工作 4 · 录播练习（已完成）**：后端 `tasks.course_type=recording` + 按课程标签选择学员；教师端新建任务增加「录播练习」；家长任务列表/详情显示；发布通知复用 `task_published`
  - commit `feat(recording): 教师布置录播练习`
- **工作 5 · 通知、红点与录播重构**：`notifications` 加教师维度、资料/通知/录播反馈新模板、家长/教师红点；模板申请文档；教师删除通知/任务/单份提交（含已回执、已批阅）；**N10 录播提交流重构**——老师发录播练习任务、学生任务下提交，复用 `tasks/task_assignments/submissions`，旧 `recording_submissions` 自主上传链路停写并下线
  - [x] N10 前端两页已切任务体系、旧写路由已移除（2026-11-30，未提交）
  - [x] 教师删除权 N9（通知/任务/单份提交，后端 + 小程序，2026-11-30）
  - [ ] 通知教师维度与新模板、红点
  - commit `feat(notify): 录播/资料/通知微信提醒与红点`
  - commit `refactor(recording): 录播练习改为教师任务下发`

- **工作 6 · 班课选人分类 + 教师作业档案（2026-12-01 已实现并提交，待推送/发布）**
  - **6-A 班课选学生分类**：新建班课 / 班级详情「加成员」的选人弹层增加筛选条——分组（班课/一对一/录播/待转化/访客）、年级、课程标签、关键词搜索；支持「全选当前筛选结果」、已选人数常驻、按班级现有成员去重。复用 `GET /students` 的 `groups/grades/courses/q` 参数，纯前端为主；验收：学员较多时能按「高三 + 班课」快速筛出并一次全选。
    - commit `feat(classes): 班课选学员支持分组/年级/课程筛选`
  - **6-B 教师端作业档案**（两个视角，同一份数据）：
    1. **按任务看全班**：任务 → 学员 × 作业矩阵，列出每人提交状态、分数、提交时间、是否逾期；可按分数/提交时间排序，点某个学员进入其作业档案。入口：任务详情「作业档案」+ 工作台磁贴。
    2. **按学员看历史**：某学员全部作业时间线（任务名、课程类型、分数、状态、截止/提交时间），可勾选任意 2–N 次作业对比——分数差、提交文字 diff（复用 `src/utils/text-diff.ts`）、提交图片并排；后续可加趋势。入口：学员详情「作业档案」Tab 或独立页。
    - 后端接口（实际实现）：`GET /api/v1/students/{id}/homework-archive` → `{items:[assignmentDTO]}`，指向单个档案页；全班视角复用既有 `GET /api/v1/tasks/{id}`，未新增 gradebook 接口。
      - 多次对比直接用现有 assignment 的 `history`（已含各版本 text/图片），不新增表；无迁移。
    - 页面（实际实现）：`pkg-teacher/pages/archive/index.vue`（「按任务 / 按学员」双 Tab、排序、勾选 2 次对比）；工作台「作业档案」磁贴 + 任务详情「作业档案 ›」入口。
    - 不做（本期）：排名、成绩分布图、导出；需要时另开。
    - commit `feat(teacher): 教师作业档案与多次作业对比`（待提交）

### 工作 7 · 2026-12-01 甲方第四轮反馈（已记录，未开工）

> 先用微信开发者工具复测前端，再按下面修；资料可见范围规则变更需同步 ADR-036。

- **7-A 资料库**
  - [x] 资料编辑/草稿筛选的年级补 `初一/初二/初三`（`gradeNames/gradeValues` 已补 c1–c3）。
  - [x] 可见范围改为「同维度 OR、跨维度 AND」：选「高三 + 一对一」时只发同时满足的学员；`portalMaterialSelect` 已按 audience_type 分组比对，提示文案已同步；需重新发布后端并在 ADR-036 补记。
  - [x] 资料归档后家长门户「可看资料」计数未清零：`/portal/home` 计数已改为复用 `portalMaterialSelect`（audience 同维度 OR/跨维度 AND + 矩阵回退），与列表口径一致。
- **7-B 教师作业档案**
  - [x] 档案页新增「查看」详情：版本切换、文字、图片、分数/状态；任务模式点行打开详情，学员模式行尾「查看」。
- **7-C 录播课回退（已实现，ADR-043）**
  - [x] 录播课不由老师布置作业；学生自主提交、可多次，老师逐次反馈。
  - [x] 任务体系移除 `course_type=recording`：创建校验改用 `IsValidTaskCourse`，教师端新建/筛选/自动选人/家长任务标识已移除。
  - [x] 恢复 `recording_submissions` 自主提交链路（家长上传 + 教师反馈队列），重新开放四条写路由；旧任务式录播入口已下线。
  - [x] ADR-043 记录回退，废止 ADR-040 的任务下发口径；ADR-033/ADR-042 的“站内通知”边界不变。
- 验收：微信开发者工具打开 `dist/build/mp-weixin` 逐页走查；资料矩阵/归档计数/档案详情/录播提交各一条真机用例。

每次提交前：`go build ./...`、`go vet ./...`、`go test ./...`、`gofmt -l .`、`vue-tsc --noEmit`；只本地 commit，不 push。

---

## P1：功能补完（按价值排序）

### 自动化通知（AF-07 ~ AF-12）

> 当前 `notifications.guardian_id NOT NULL`，只能通知家长。要通知老师需先给 `notifications` 加教师维度（新迁移），再做：

- [ ] AF-07 家长提交预约 → 通知老师
- [ ] AF-08/AF-09 审核通过/驳回 → 通知家长
- [ ] AF-10 课前 24h 提醒（需定时任务 + 订阅消息模板）
- [ ] AF-11 课后未补录次日 09:00 提醒老师
- [ ] AF-12 余额 ≤2 提醒老师（目前只在工作台/看板显示数字）

### 导出（其余三类）

- [ ] 客户名单、作业提交名单、课时流水导出 xlsx —— 按 §3.9 应走异步 `jobs` + COS，请求内只返回 fileID（回执导出已在请求内完成，≤2000 行）

### 资料与班课的二期项

- [ ] 单份资料在分类矩阵之上的额外分组覆盖
- [ ] 班课计费/课包（当前班课不扣课时，只有出勤与内容记录）
- [ ] 资料与通知/消息中心联动（发资料时推送）

### 门户与导师端补完

- [ ] 家长端课时流水明细页（目前只有余额与近期流水）
- [ ] 预约历史列表（家长端目前是「我的预约」当前视图）

---

## P2：系统能力补课

- [ ] WebSocket：`wx.cloud.connectContainer` + 首帧 token 认证
- [ ] Outbox / jobs：定时触发 + 行锁；不依赖请求返回后的 goroutine（当前订阅/通知再推是进程内 worker，MVP `min=max=1` 下可用）
- [ ] `audit_logs` 业务写入扩展到登录/权限/导出/审批（当前只覆盖删除类）
- [ ] 登录限流（IP + 账号；无 Redis 用 MySQL 计数表）
- [ ] proto 真正生成并用于 HTTP 层（当前是手写 JSON handler；`buf lint` 尚未本地跑）
- [ ] MySQL 集成测试 / E2E（testcontainers 或 Debian 环境）
- [ ] CI：`buf lint`、`govulncheck`、构建产物、部署步骤

---

## P3：小修与体验

- [ ] 输入框/弹层在真机上的键盘遮挡复验
- [ ] 家长端任务深链、空态、错误态统一
- [ ] 教师端任务模板管理完整（PATCH 已做，列表/删除可用性复验）
- [ ] 老页面 `pages/index/index.vue` 已不注册，确认没有遗留 `reLaunch` 指向
- [ ] 看板「转化率」口径：需要分组变更历史表才能精确，当前用近似口径（已在代码注释与文档标注）

---

## 已知缺陷 / 风险

| 编号 | 内容 | 状态 |
| --- | --- | --- |
| D-13 | 家长登录曾返回教师字段 `note/tags/next_follow_up_at` | 代码已修，随最新 commit 复验生产响应 |
| D-07 | 任务模板 PATCH 曾返回零值元数据 | 代码已修，未复测 |
| D-12 | 拍照/批改图仅 API 层验证 | 待真机 |
| — | 云托管公网访问仍开启 | 待关闭 |
| — | MySQL root 仍在使用（密码曾在对话中出现） | 待改密 + 换应用账号 |
| — | 图片/文件只存 fileID，无 MIME/大小/解码校验 | 待补 |
| — | 看板转化率为近似口径（无分组历史） | 已知限制，已文档化 |
| — | 订阅消息真机落地页未验收（三模板已 sent） | 待真机点开确认 |
| — | 甲方 2026-11-29 提出 8 条新需求（录播体系/标签筛选/周课表/学情） | M10 主链路已实现，待迁移空库验证与通知；见 P0.5 |
| — | WebSocket、Outbox 调度、登录限流、审计全量写入未实现 | 见 P2 |

---

## 明确不做（范围外）

即时通讯/聊天/客服会话/群聊/私信、付费课程/在线支付、短信兜底、自动最优排课、视频托管/播放/售课。

> **2026-11-29 变更（已确认）**：甲方提出「录播课体系」（服务期 + 自主提交练习/笔记 + 老师反馈），Q29 已确认立项（ADR-033）；不做视频托管/播放/在线售课，只做学习服务期与练习反馈工具。

产品定位是**工具类**（作业收集与家校协作），不是教育培训/招生平台；名称、简介、页面文案不要出现培训/招生/售课。
