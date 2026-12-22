# HANDOVER · 接手 HM-Lesson 先看这里

> 交付版本 `2.1.0`，迁移 20 组。M5 规则见 ADR-049，M6 检查项见 [TODO](TODO.md)。甲方负责真机验收。备选 A、B 暂不排期。
> 后端与小程序应配套更新。旧版本直接上传生成的路径无法用于新提交。回退时恢复上一组配套版本，保留课时流水和审计。


## 1. 三十秒了解

- **是什么**：独立物理老师的私域交付系统，一个微信小程序同时承载家长端与教师端；Go 单服务跑在微信云托管。
- **谁在用**：owner（鹤鸣）、assistant（助教，权限受限）、家长（可绑多个孩子）、隐藏 `system`（审计/调试）。
- **核心闭环**：学员/家长绑定 → 任务下发 → 提交/批改/打回 → 教师排课 → 点名扣课时 → 资料/通知 → 看板/档案。
- **录播**：服务期独立登记；练习由学生**自主多次提交**，教师逐次反馈；不建任务、不写课时流水。
- **排课表**：独立周课表；课程类型区分一对一/班课，班课允许同老师同时段同课程多名学员，但**只能同年级**（跨年级 409 `SCHEDULE_GRADE_MISMATCH`）；点名“已到”扣 1 课时（幂等、余额不足不扣）；其他冲突 409。

## 2. 仓库与生产事实

| 项 | 值 |
| --- | --- |
| 仓库 | `D:\codes\HM-Lesson`，GitHub `bishop9910/hm-lesson`，分支 `main` |
| 后端 | `backend/`，Go 1.25 + Kratos v3，入口 `backend/cmd/hm/main.go` |
| 数据库 | MySQL 5.7.18（云托管），`utf8mb4_unicode_ci` |
| 存储 | 生产 COS/fileID；本地 MinIO |
| 小程序 | `frontend/apps/mp`，构建产物 `dist/build/mp-weixin`，AppID `wxc675e12f2b7cef7a` |
| 线上域名 | 临时公网 `https://hm-lesson-353410-10-1540142477.sh.run.tcloudbase.com`（仅联调，上线关闭） |
| 历史快照 | 2026-12-03 已清空业务数据；仅 owner、`system`、6 资料分类、24 可见性矩阵、18 条迁移记录 |

## 3. 本地启动与验证

```powershell
cd backend
$env:GOCACHE='D:\codes\HM-Lesson\.gocache'   # 沙箱下默认缓存可能不可写
go build ./...
go vet ./...
go test ./...
gofmt -l .                                    # 必须无输出，CI 有门禁

cd ..\frontend\apps\mp
pnpm exec vue-tsc --noEmit
pnpm build:mp-weixin
```

- `pnpm build:mp-weixin` 在受限沙箱会 `spawn EPERM`；需要 `danger-full-access` 或宿主/CI 执行。
- 构建完成后用微信开发者工具打开 `dist/build/mp-weixin`。
- 冒烟脚本在 `scripts/dev/`，账号从 `HM_PROBE_*` 环境变量读取，不写入仓库。

## 4. 代码地图

### 4.1 后端分层

```text
cmd/hm/main.go          # 路由注册、依赖组装、内嵌 worker
internal/service/*.go   # 参数解析、鉴权上下文、DTO、错误映射
internal/biz/*.go       # 用例、状态机、校验、领域错误、Repo 接口
internal/data/*.go      # GORM/SQL、事务、外部客户端
internal/server/        # Kratos HTTP 中间件/错误编码
migrations/             # embed 的版本化 SQL
pkg/                    # authz、wx、notify、storage、xlsx、idgen
```

路由按模块分组注册在 `main.go`：
- 认证/成员/家长审批/门户/导入
- 学员（含跟进、绑定码、家长账号、录播服务、学情、作业汇总/档案）
- 任务/模板/批阅/作业档案、录播提交
- 排课表（教师端 CRUD、课程类型 `course_types`、课程/分组筛选）与家长只读课表 `GET /portal/schedules`
- 家长自助预约（`GET /portal/slots`、`GET /portal/bookings`、`POST /portal/bookings`、`POST /portal/bookings/{id}/cancel`，Q40=A/ADR-048）、教师预约审核、课时
- 资料分类/资料/audience/下载。资料库「管理分类」仅 owner 可见。首次启动新版在 settings 写入 material_categories_initialized 并补齐 6 个默认分类及系统分类「未分类」，后续重启不再恢复已删除的默认项。删除普通分类会在事务内将资料迁移到「未分类」，草稿支持 PATCH 编辑和补附件。先发后端，再更新小程序。回退旧后端会恢复已删默认项，保留自定义分类。
- 通知/回执/导出、班课、看板、系统维护

### 4.2 小程序页面

**主包（家长端）**
`pages/home`（落地）、`pages/loading`（全局过渡）、`pages/bind`、`pages/guardian-login`、`pages/portal/index`（多孩子）、`portal/student`、`portal/add-student`、`portal/tasks/*`、`portal/archive`、`portal/booking`、`portal/password`、`portal/materials`、`portal/recording`（自主提交）、`portal/notices`。

**分包 `pkg-teacher`**
`login`、`workbench`、`staff`、`students`、`student`（档案/学情/家长账号）、`guardians`、`import`、`tasks`、`task`（批阅/diff/档案）、`reviews`、`archive`（作业档案）、`slots`、`bookings`、`lessons`（课时/录播服务）、`materials`、`recording`（反馈队列）、`schedule/index+detail`、`classes`、`notices`、`messages`、`board`、`password`、`system`。

### 4.3 关键复用

- `utils/request.ts`：`wx.cloud.callContainer` 封装、token、`ApiError`。
- `utils/student-filter.ts`：9 处学员选择的统一分组/年级选项与过滤。
- `utils/text-diff.ts`：两次提交的文字 diff。
- `utils/portal-student.ts`：家长多孩子选择与持久化（`hm_portal_student_id`）。
- `config/page-loading.ts`：默认直达，`PAGE_LOADING_ENABLED=true` 可恢复旧版 500ms 加载页。

## 5. 数据模型要点

- `students`：`grade` 枚举 `c1/c2/c3/g1/g2/g3/other`；`group_code` 主分组 `class_active/one_on_one/intent/visitor`；`course_tags` 存在 `student_tags`（dimension=`course`，value `class/one_on_one/recording`）。
- `student_tags`：同维度 OR、跨维度 AND；`(student_id,dimension,value)` 唯一。
- `task_assignments`：一人一条；`submissions` 多版本，`version` 递增；`tasks.file_ids` JSON；`task_grades` 发布时派生。
- 课时：`lesson_accounts` 主键是 `student_id`（无 `id` 列）；`lesson_ledger` 只追加，余额只能由流水推导。
- `course_schedules`：独立排课表；`lesson_ledger_id` 保证点名只扣一次；`extra_attendance/homework/photos` 为 JSON。
- `course_types`：owner 维护的课程类型字典；`course_schedules.course` 存名称而非外键，删除类型只影响展示（前端显示未知课程，可重选）。
- 资料可见：`material_visibility`（分类×分组矩阵）+ `material_audiences`（group/course/grade/student）；有 audience 时同类型 OR、跨类型 AND，否则回退矩阵。
- 通知：家长 `notifications` + 投递 `notification_deliveries` + 授权 `subscription_grants`；教师独立 `staff_notifications`。
- 录播：`recording_services`（学员级服务期）与 `recording_submissions`（自主提交，status pending/reviewed/returned）。

完整列定义见 [`docs/data-model.md`](docs/data-model.md)。

## 6. 关键坑（都踩过）

1. **`CREATE TABLE IF NOT EXISTS` 静默跳过**：`000007` 与 `000002` 同名表，导致字段没加；`000008` 改为 `DROP TABLE` 重建。新迁移先确认表是否已存在。
2. **MySQL JSON 列**：Go 传参必须是 `string(jsonBytes)`；空列表写 `"[]"` 而不是 `NULL`；`created_at NOT NULL` 的表插入时必须显式写 `NOW(3)`（`student_tags` 曾因此 500）。
3. **GORM 列名映射**：`OpenID` → `open_id` 与列 `openid` 不符，必须 `gorm:"column:openid"`；`Date` 对 `schedule_date` 同理。
4. **MySQL 同值更新 `RowsAffected=0`**：不能据此判断不存在，需再 `SELECT COUNT(*)`（点名曾误报 404）。
5. **冲突判定**：`start < 新结束 AND end > 新开始`；参数顺序错会永远不冲突。
6. **DSN 必须 `time_zone='+00:00'`**：否则时间偏移。
7. **SQL 控制台**：`DELETE` 必须带 WHERE，批量清理写 `WHERE 1=1`；仅允许单条、无 DDL、写操作审计为合法 JSON（`json.Marshal`）。
8. **gofmt**：CI 有 `test -z "$(gofmt -l .)"` 门禁；沙箱下 `gofmt -w` 可能无法建临时文件，用 `danger-full-access`。
9. **小程序构建**：Vite 需要 Node 子进程管道，受限沙箱 `spawn EPERM`；SCSS 使用 `$hm-*` 的页面必须首行 `@import "@/styles/tokens.scss";`，否则 CI 构建失败（`vue-tsc` 查不出来）。
10. **加载页拦截**：`utils/page-loading.ts` 改写 `navigateTo/redirectTo/reLaunch`；目标页跳转要带 `hm_skip_loading=1`，否则死循环。
11. **家长绑定**：`bind-request` 已 active 时不会自动加绑；加绑走绑定码（一码一学员），家长端“添加学员”输入码。
12. **录播回退**：曾把录播练习并入任务（ADR-040），后按用户要求回退为自主提交（ADR-043）；不要再给 `tasks.course_type` 加 `recording`。

## 7. 第一阶段已完成里程碑

| 里程碑 | 内容 |
| --- | --- |
| M1–M2 | 骨架、多老师、云托管、CRM/Excel 导入、家长绑定 |
| M3 | 任务/作业/批阅/打回/图片/档案 |
| M4 | 一对一预约、课时台账、消课幂等 |
| M5 | 家长账号、学员删除、资料库 |
| M6–M9 | 通知回执/导出、班课、门户、看板 |
| M10 | 学员标签/年级、录播服务期、资料 audience、任务筛选、周课表、学情、录播提交 |
| P0.6 | 班课选学员、任务图片、提交 diff、教师排课表 CRUD |
| P0.7 | 家长联动、预约审核、教师作业档案、多孩子绑定、教师家长账号、删除权、站内通知、录播回退、资料修正 |
| 体验 | 全局加载页（500ms）、9 处学员筛选、作业档案详情 |
| P0.8 | 教师直接排课、家长只读周课表、停用家长自助预约（ADR-044，1.9.0） |
| P0.9 | 学情/课堂表现家长可见、课时记录显性化；恢复家长自助预约（Q40=A，ADR-048）；课堂表现家长站内通知；家长端/教师端信息架构首轮调整 |

第一阶段最后两次首页调整为教师工作台经营看板（`d6e6d99`）和家长门户任务优先（`e5e4f14`）。Q40=A 已恢复家长自助预约，审核后不自动排课。第二阶段 M2～M4 已调整两端主要入口，见[设计记录](docs/ui-m2.md)。

### 第二阶段 M2～M4 交接

- 共用 `HmRow`、`HmTabs` 与 `styles/workspace.scss`。家长四区、教师五区各自切换，不跨包引用教师代码。
- 家长首页通过 `utils/agenda.ts` 合并未来 14 天的排课与已通过预约，仅用于展示，不合并记录或扣课。学员详情出勤范围为近 30 天排课。
- 教师菜单在 `pkg-teacher/menu.ts`，连续批阅队列只暂存 ID，返回由列表刷新。跟进限非隐藏负责人。回退 UI 时保留服务端权限校验。
- 甲方负责全部真机验收。开发侧未验证的登录态交互、数据库联调与本地验证结果见[测试报告](docs/test-report.md)。

### 第二阶段 M1 回归入口（前四项已改，待联调）

| 现象或风险 | 从哪里核对 |
| --- | --- |
| 当前孩子卡片显示合计值，打回未计入待交 | `backend/internal/data/crm.go` 的门户聚合与 `pages/portal/index.vue`、`tasks/index.vue` |
| 点「稍后」全部已读，消息与回执入口混用 | 门户 `loadNotifications`、`notices.vue`，区分 `/portal/notifications` 与 `/portal/notices` |
| 录播页面已注册，缺家长入口与服务期展示 | `pages.json`、`pages/portal/recording.vue`、`student.vue` 和 `/portal/recording-services` |
| 我的预约按家长查询，审核结果提醒待补 | `pages/portal/booking.vue` 及 `backend/internal/data/booking.go` |
| 两条消课路径能否互相防重待验证 | 对照 `CompleteBooking` 和 `ConsumeLesson`，禁止在生产用真实学员试扣 |


## 8. 部署与排错

详见 [`docs/deploy-wechat-cloudrun.md`](docs/deploy-wechat-cloudrun.md)。

- 健康检查：`/healthz`（不查库）、`/readyz`（查库）。
- 订阅消息：`HM_WX_CALL_MODE=cloud`；云调用需勾 `subscribeMessage.send` 并配置 URL 白名单，否则 502 + `85107`。
- `43101`：用户在微信侧没有该模板的一次性授权，站内 `subscription_grants` 不能替代。
- 关闭公网访问后，小程序 `callContainer` 仍可用；不要依赖公网域名上线。
- 生产改表必须先迁移、备份；禁止直接 DDL。

## 9. 交接检查清单

- [ ] 读 `TODO.md`，M5 核对 L5～L7 中的预约、排课及课时规则，M6 核对上线事项与适用 ADR。
- [ ] 跑第 3 节全部校验命令。
- [ ] 发布时比对迁移清单（当前 20 组）与线上 `schema_migrations`，单独核对 `/healthz` 版本。
- [ ] 确认没有未提交改动（`git status`）。
- [ ] 不要执行 `git push`；推送由用户本人完成。
- [ ] 改产品规则先改 `docs/backend-requirements.md`/`data-model.md`，改架构写 ADR。
