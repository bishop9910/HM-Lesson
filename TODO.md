# HM-Lesson 待办与路线图

> **当前版本：v1.5.1**（1.5 系列第 2 个版本）｜最后更新：2026-11-29
> 代码基线：`main` @ `7cc11c0`；M10（学员标签/录播/周课表/学情）与 P0.6（班级选学员、任务图片、提交 diff、教师排课表）均已部署，迁移 17 个已在线上库执行；三条订阅消息模板实测 `sent`。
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

迁移总数 **17**（`000001`~`000017`）。`go build/vet/test`、`gofmt -l .`、`vue-tsc --noEmit` 全绿；`pnpm build:mp-weixin` 需在宿主/CI 复跑（DSH 沙箱 `spawn EPERM`）。

---

## P0：下一次对话优先做

### 1. 发布状态（v1.5.1）

- [x] 代码已推送，云托管已发布，`/healthz` 返回 `"version":"1.5.1"`
- [x] 迁移 `000001`~`000017` 已在线上库执行（含 M10 与排课表）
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

> **状态：M10 主链路已部署 v1.5.1；线上冒烟覆盖健康检查、登录、标签/任务/时段筛选、学情/作业汇总、录播服务 CRUD、资料 audience。`student_name` 列冲突已修复并上线。迁移 `000013`–`000015` 已在线上库执行。** 落地规格见 [`docs/m10-implementation.md`](docs/m10-implementation.md)，需求拆解见 [`docs/requirements-2026-11-29-client-feedback.md`](docs/requirements-2026-11-29-client-feedback.md)。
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

> 状态：代码已完成并部署 v1.5.1；`go build/vet/test`、`vue-tsc` 通过；迁移总数 17（新增 `000016_task_files`、`000017_course_schedules`）；提交 `b1743af`，线上修复 `76f2b79`、`7cc11c0`。

- [x] 新建班级时可勾选学员：创建班级后自动 `POST /classes/{id}/members`
- [x] 任务发布图片：迁移 `000016_task_files`（`tasks.file_ids`）、教师新建任务最多 9 图、教师任务详情与家长任务详情展示要求图
- [x] 提交作业 diff：家长任务详情「对比最近两次」行级对比文字 + 两次图片并排（`src/utils/text-diff.ts`）
- [x] 教师排课表接后端：迁移 `000017_course_schedules`；`GET/POST /api/v1/schedules`、`GET /schedules/teachers`、`GET/PATCH/DELETE /schedules/{id}`；周视图按范围拉取、按老师筛选，详情页点名（含补记）、作业状态、课堂表现、课堂照片、保存/删除全部落库；前端不再使用本地存储
- [x] 排课表增强：点名“已到”同事务扣 1 课时（`lesson_ledger_id` 幂等，余额不足/过期只标出勤）、同老师/同学员时间冲突 409、连续 1/2/4/8 周重复、照片 cloud fileID 校验（≤6、去重）
- [ ] 排课表遗留：点名改成请假/缺席不自动退课时（需手工 adjust）、跨天/跨周批量冲突提示优化
- [ ] 任务图片与 diff 真机验收；迁移 `000016`、`000017` 空库 up/down 验证
- [x] 提交并发布（`b1743af`、`76f2b79`、`7cc11c0`）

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
