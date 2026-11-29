# 测试报告 · HM-Lesson

> 状态：**M1 骨架 + 多老师认证 + 云托管首次部署 + M2 CRM/Excel 导入 + M3 任务主链路**（2026-11-24）。backend 已完成 Kratos v3 接入、多老师认证/成员管理、版本化迁移、真实汇总、绑定申请、M2 学员/跟进/绑定审批/绑定码/guardian 登录/家长门户/家长端学员详情/Excel 导入，以及 M3 任务/提交/批阅/打回/模板/家长任务与档案接口；前端完成教师学员/跟进/审批/导入/任务/批阅页与家长登录/门户/任务/档案页；**云托管已连接 MySQL 5.7.18 实测迁移、健康检查、owner 登录、dashboard、学员档案编辑、家长端学员详情与 Excel 全链路**。M3 已部署：模板 CRUD、任务/待批阅只读接口与错误路径已在公网实测；2026-11-24 用用户创建的 test 学员实测绑定码、家长门户、任务发布，家长任务列表暴露 D-09（`student_guardians` 无 status 列，已修复待部署）。M3 全链路（提交→打回→重交→批阅）待部署后继续。没有真实执行过的测试不得写“通过”。
> 维护：每完成一个里程碑追加一轮记录；没有真实执行过的测试不得写“通过”。

## 1. 环境

| 项 | 值 |
| --- | --- |
| 开发机 | Windows，Go 1.25.7，Node 22，pnpm 12 |
| 集成环境 | Debian/CI（Docker 在 Debian/CI；本机不装 Docker） |
| 数据库 | **MySQL 5.7.18**：本地 Docker 容器 / 生产云托管（Q22 已确认） |
| 对象存储 | 生产：云托管 COS（fileID）；本地 dev：MinIO 容器 |
| 部署目标 | 微信云托管（上海，单服务 `hm-api`，`min=max=1`） |

## 2. 自动化测试记录

| 日期 | 范围 | 命令 | 结果 | 备注 |
| --- | --- | --- | --- | --- |
| 2026-11-22 | backend 编译 | `go build ./...` | **通过** | GOCACHE 指向临时目录，退出码 0 |
| 2026-11-22 | backend 静态检查 | `go vet ./...` | **通过** | 退出码 0 |
| 2026-11-22 | backend 单元测试 | `go test ./... -count=1` | **通过** | `internal/conf` 2 个表驱动用例；其余包无测试 |
| 2026-11-22 | backend 健康检查 | 启动后 `curl /healthz`、`/readyz` | **通过** | 默认本地端口 `:8000`，返回 `{"status":"ok","version":"0.1.0-dev"}` / `{"status":"ready"}` |
| 2026-11-22 | 前端类型检查 | `node_modules/.bin/vue-tsc --noEmit -p tsconfig.json` | **通过** | 依赖由用户安装；修复 `request.ts` 的 PATCH/data 类型错误后退出码 0 |
| 2026-11-22 | 小程序构建 | `node_modules/.bin/uni build -p mp-weixin` | **通过** | 产物 `frontend/apps/mp/dist/build/mp-weixin`，154,394 字节；有 Sass `@import` 弃用告警，不影响构建 |
| 2026-11-23 | backend 编译/静态检查 | `go build ./...`、`go vet ./...` | **通过** | 新增 GORM/Argon2/JWT 依赖后退出码 0 |
| 2026-11-23 | 多老师认证单测 | `go test ./... -count=1` | **通过** | `pkg/password`、`pkg/token`、`internal/biz`（Login/CreateStaff/ListStaff/UpdateStaff/Bootstrap/randomID）与 `internal/conf` 全部通过 |
| 2026-11-23 | 前端类型检查 | `node_modules/.bin/vue-tsc --noEmit -p tsconfig.json` | **通过** | 新增教师登录/成员管理页后退出码 0 |
| 2026-11-23 | 小程序构建 | `node_modules/.bin/uni build -p mp-weixin` | **通过** | 新增 login/staff 分包页后构建成功；仅 Sass `@import`/legacy 告警 |
| 2026-11-24 | 迁移执行器单测 | `go test ./... -count=1` | **通过** | `TestLoadMigrations` 覆盖 4 个版本（init/teaching/import_batch/task_templates）、up/down 成对；`TestSplitSQL` 通过；biz/conf/password/token 同时通过；未连 MySQL |
| 2026-11-24 | MySQL 5.7.18 兼容调整 | `gofmt -l`、`go build/vet/test`、Linux amd64 交叉构建 | **通过** | 代码/单元与构建通过；真实 5.7.18 上迁移已在云托管首次启动验证 |
| 2026-11-24 | 云托管部署 | GitHub 仓库绑定 → 构建镜像 → 启动 `hm-lesson-003` | **通过** | 运行镜像 Debian 12；服务 `hm-lesson`，环境 `prod-d8gq8vzftc39caa5b` |
| 2026-11-24 | 云托管健康检查 | `GET /healthz`、`GET /readyz` | **通过** | 返回 `{"status":"ok","version":"0.1.0"}`、`{"status":"ready"}` |
| 2026-11-24 | 云托管登录 | `POST /api/v1/auth/login` | **通过** | 返回 `staff.role=owner`、`staff.status=active`、JWT；`expires_at=2026-11-24T11:37:24Z`（2h） |
| 2026-11-24 | 临时公网 URL 复测 | `GET /healthz`、`/readyz`、`POST /auth/login` | **通过** | `hm-lesson-353410-10-1540142477.sh.run.tcloudbase.com`：200/200/200；owner 登录成功 |
| 2026-11-24 | 公网 401 守卫 | 无 token 访问 students/guardians/imports | **通过** | 均返回 401 `UNAUTHORIZED`；带 token 后 staff 列表正常 |
| 2026-11-24 | 公网 Excel 导入全链路 | template → preview → commit → students → rollback | **通过** | 模板 8,552 字符 base64；1 行预览 `to_create=1`；提交 `created_rows=1`；学员列表可查；回滚后列表为空 |
| 2026-11-24 | 公网 dashboard | `GET /api/v1/dashboard/summary` | **失败** | 500 `读取汇总失败`；根因 SQL 查了 `submissions.status`（该表无 status，应为 `task_assignments.status='submitted'`）；已在本机修复，待推送部署复测 |
| 2026-11-24 | 公网 dashboard（部署后复测） | `GET /api/v1/dashboard/summary` | **通过** | 2026-11-24 19:55 实测 200，返回 `students_total=0/submissions_pending=0/bookings_pending=0/low_balance_students=0/staff_total=1`；说明 `d1d8fbc` 已真正部署 |
| 2026-11-24 | 公网家长端学员详情 | `GET /api/v1/portal/students/{id}`（guardian token） | **通过** | 200，返回剩余课时/作业/流水；用另一学员 id 返回 404 `STUDENT_NOT_FOUND`，绑定校验生效 |
| 2026-11-24 | 公网学员档案编辑 | `PATCH /api/v1/students/{id}` | **通过** | 200，年级/学校/分组/标签/回访/备注全部更新成功，再次 GET 一致 |
| 2026-11-24 | 家长端隐私字段 | 检查 `/portal/home` 与 `/portal/students/{id}` 响应 | **已修复（待部署）** | 原响应复用了教师 DTO，包含 `note`/`tags`/`next_follow_up_at`；已改为 `portalStudentDTO`，只返回 id/姓名/年级/学校/分组/状态 |
| 2026-11-24 | 首页/工作台接入真实汇总 | `GET /api/v1/dashboard/summary` | **通过（构建）** | 后端查询 `students/submissions/bookings/lesson_accounts/staff` 真实计数；前端 `vue-tsc` 与 `uni build` 通过；云托管接口待下次部署后验证 |
| 2026-11-24 | 家长绑定申请落库 | `POST /api/v1/auth/bind-request` | **通过（单测）** | `internal/biz` 覆盖手机号校验、空仓库；真实云托管待部署后验证 |
| 2026-11-24 | M2 CRM 后端 | `gofmt -l`、`go build ./...`、`go vet ./...`、`go test ./... -count=1` | **通过** | 新增 `internal/biz/crm.go`、`internal/data/crm.go`、`internal/service/crm.go`；编译/静态检查/既有测试通过；CRM 尚无专门单测 |
| 2026-11-24 | M2 CRM 前端 | `vue-tsc --noEmit`、`uni build -p mp-weixin` | **通过（构建）** | 新增学员列表/详情、绑定审批、家长登录/门户页；产物 201,973 字节；仅 Sass `@import`/legacy 告警 |
| 2026-11-24 | Excel 导入后端 | `go build/vet/test` | **通过** | `pkg/xlsximport` 解析/模板单测通过；`internal/data` 迁移数 3；导入接口未连 MySQL 实测 |
| 2026-11-24 | Excel 导入前端 | `vue-tsc --noEmit`、`uni build -p mp-weixin` | **通过（构建）** | 新增 `pkg-teacher/pages/import/index.vue`；模板下载/选择文件/预览/提交/回滚；仅 Sass 告警 |
| 2026-11-24 | M2 学员档案编辑 | `go build/vet/test`、`vue-tsc`、`uni build` | **通过（构建）** | 学员详情增加年级/学校/分组/标签/下次回访/备注编辑；后端复用 PATCH；未连 MySQL 实测 |
| 2026-11-24 | M2 家长端学员详情 | `go build/vet/test`、`vue-tsc`、`uni build` | **通过（构建）** | 新增 `GET /api/v1/portal/students/{id}` 与 `pages/portal/student.vue`：剩余课时、作业状态、课时流水；未连 MySQL 实测 |
| 2026-11-24 | M3 任务后端 | `gofmt -l`、`go build ./...`、`go vet ./...`、`go test ./... -count=1` | **通过** | 新增 `internal/biz/task.go`、`internal/data/task.go`、`internal/service/task.go` 与任务 biz 表驱动测试；任务接口未连 MySQL 实测 |
| 2026-11-24 | M3 云端接口（只读/模板） | 临时公网 URL：`/task-templates` CRUD、`/tasks`、`/reviews`、错误参数 | **通过（部分）** | 模板创建/列表/修改/删除并清理干净；`/tasks`、`/reviews` 200 空列表；非法截止 400、发布不存在任务 404、批阅不存在作业 404；`000004` 迁移已在线；未创建学员/任务，避免生产测试数据 |
| 2026-11-24 | 错误响应单次写出 | 本地无 DB 启动 + `curl /api/v1/tasks` | **通过** | 503 只返回一份 JSON，响应头 `X-Hm-Handled: 1`；修复前公网无 token 请求出现 401+500 两段 JSON |
| 2026-11-24 | M3 云端全链路 | 教师建任务→发布→家长提交→批阅→重交 | **通过（生产）** | 见下方“生产 M3 全链路”行；已用生产学员/家长跑通，无内置测试数据 |
| 2026-11-24 | M3 任务模板迁移 | `go test ./internal/data -count=1` | **通过** | 新增 `000004_task_templates.up/down.sql`；`TestLoadMigrations` 期望 4 个版本 |
| 2026-11-24 | M3 前端 | `vue-tsc --noEmit`、`uni build -p mp-weixin` | **通过（构建）** | 新增教师任务/详情/待批阅、家长任务/详情/档案、模板选择；产物 261,425 字节 / 81 文件；仅 Sass 告警 |
| 2026-11-24 | 教师工作台 UI 重做 | `vue-tsc --noEmit`、`uni build -p mp-weixin` | **通过（构建）** | 工作台改为 2 列按钮组（主操作通栏 + 4 个快捷入口 + 退出），统计改 2×2 卡片；产物 264,431 字节 / 81 文件 |
| 2026-11-24 | 首页/工作台视觉重做 | `vue-tsc --noEmit`、`uni build -p mp-weixin` | **通过（构建）** | 首页/工作台统一纸张台账主题；首页按钮两列铺满再换行；工作台无 `gap` 两列布局；入口改为 `pages/home/index` 以避开旧 WXML/JS 缓存；编译后 app.json 首屏为新路径，WXML 无原始值；产物 268,563 字节 / 81 文件 |
| 2026-11-24 | 弹层表单挤压修复 | `vue-tsc --noEmit`、`uni build -p mp-weixin` | **通过（构建）** | 学员/任务/批阅四个底部弹层改为纸面主题、`max-height:88vh` + 滚动、输入框固定 88rpx 行高、字段间距统一；`$hm-bg/$hm-surface/$hm-text/$hm-border` 全站切换为纸面令牌；产物 271,395 字节 / 81 文件；未做真机视觉验收 |
| 2026-11-24 | 长按批量与任务删除 | `go build/vet/test`、`vue-tsc --noEmit`、`uni build -p mp-weixin` | **通过（构建+单测）** | `DELETE /api/v1/tasks/{id}` 允许草稿与已结束任务，进行中拒绝；已结束任务事务级联删除 submissions → task_assignments → tasks；学员批量结课归档、任务批量删除/结束、成员批量启停；`TestDeleteDraftOrClosed` 覆盖草稿/已结束可删、进行中拒绝；产物 281,680 字节 / 81 文件 |
| 2026-11-24 | 生产逾期提交 | 教师留的逾期任务 `01a20df3-ea8c-7b17-998a-1c629e1e24f0`：家长提交 → 教师批阅 → 关闭 | **通过** | 截止 `2026-11-24T14:27:00Z` 已过，家长提交 200，`is_late=true`；教师评分 80 后 assignment `reviewed`；关闭后统计 `assigned=1/submitted=1/reviewed=1/overdue=0/rate=1`，提交记录保留 `is_late=true` |
| 2026-11-24 | 生产家长绑定码 + 门户 | 生成 6 位码 → 家长手机号+码登录 → `/portal/home` → `/portal/students/{id}` | **通过** | 家长 `130****0000` 原为 active 未关联学员；绑定码 `02****` 兑换后自动建立 `student_guardians`，门户返回学员 test、余额 0、作业/流水空；详情不含 `note/tags`（D-05 已上线） |
| 2026-11-24 | 生产 M3 发布 + 家长任务 | 教师建任务 → 发布 → `GET /portal/tasks` | **失败→已修复** | 发布返回 `assigned:1`；修复前家长任务列表 500；D-09 修复部署后复测 200，见下一行 |
| 2026-11-24 | 生产 M3 全链路 | `/portal/tasks` → 提交 v1 → 打回 → 重交 v2 → 评分批阅 → 档案 | **通过** | 提交 v1 200 `is_late=false`；打回 200，家长看到 `returned` + 理由；重交 v2 200；评分 88 后 assignment `reviewed`、history=2；`/portal/archive` 200；任务统计 `submitted=1/reviewed=1/pending_review=0/rate=1`；仅文字提交，图片 fileID 未实测 |
| 2026-11-24 | 任务详情红色块修复 | `vue-tsc --noEmit`、`uni build -p mp-weixin` | **通过（构建）** | `.stat.danger` 被全局 `.danger` 按钮样式命中；改为 `button.danger` / `.danger-btn`，逾期统计只保留红色数字；未真机复验 |
| 2026-11-24 | 家长站内通知 | 生产：发布→通知→批阅→通知→read-all | **通过（生产）** | `000005` 在线；发布写入 `task_published`，批阅写入 `task_reviewed`（评分 91）；`read-all` 后未读清零；删除任务后通知一并清理；未做小程序弹窗真机点按验证 |
| 2026-11-24 | 拍照/批改图 | 生产 API：提交 `file_ids`、批阅 `review_file_ids`、详情回读 | **部分通过（API）** | 提交返回 2 个 fileID；批阅返回 2 个 `review_file_ids`，任务详情原样回读；真实相机拍摄与 `wx.cloud.uploadFile` 仍需真机验证 |
| — | proto lint/生成 | `buf lint`、`make api` | 未执行 | 需要下载 buf 远程插件/依赖，未获授权 |
| — | 版本化迁移（本地） | 启动 `data.Migrate`（MySQL） | 未执行 | 本机无 Docker/MySQL；云托管启动已验证 |
| 2026-11-29 | 生产数据清理 | system SQL 控制台按外键顺序 `DELETE ... WHERE 1=1` | **通过** | 保留 owner/`system`/6 个资料分类/24 条可见性矩阵/17 条迁移；业务表清零；`audit_logs` 仅余 1 条清理记录 |

## 3. 手工验收（TC-01 ~ TC-17）

| 编号 | 场景 | 结果 | 证据/备注 |
| --- | --- | --- | --- |
| TC-01 | 家长绑定与审批后可见 | 部分通过 | 绑定码路径已生产验证（02**** → 门户可见 test）；审批路径待 D-10 部署后验证 |
| TC-02 | 家长只能看到本人学员 | 通过（生产） | `/portal/students/{id}` 用他人学员 id 返回 404 `STUDENT_NOT_FOUND` |
| TC-03 | 任务下发按人生成提交记录 | 通过（生产） | 发布 `assigned:1`，生成 1 条 pending assignment |
| TC-04 | 作业提交（文字+多图） | 部分通过 | 生产 API 接受 2 个 fileID 并原样回读；真实拍照/上传未在真机验证 |
| TC-05 | 打回→重交→再批阅 | 通过（生产） | v1 提交→打回（理由）→v2 重交→评分 88，history=2，家长档案可见 |
| TC-06 | 逾期提交仍可交并标记 | 通过（生产） | 逾期任务 `01a20df3...` 提交 200，`is_late=true`；教师评分 80，统计 `overdue=0`（关闭后） |
| TC-07 | 家长只看到可预约时段 | 未执行 | |
| TC-08 | 并发预约同一时段只有一条成功 | 未执行 | 高危 |
| TC-09 | 驳回释放时段并通知 | 未执行 | |
| TC-10 | 改期=取消后重提 | 未执行 | |
| TC-11 | 标记完成才写课时流水 | 未执行 | 高危 |
| TC-12 | 余额 ≤0 禁止预约 | 未执行 | |
| TC-13 | 资料按分组可见 | 未执行 | |
| TC-14 | 跨学员越权返回 404 | 未执行 | 高危 |
| TC-15 | 回执确认与催办 | 未执行 | |
| TC-16 | 导出 xlsx 字段与筛选一致 | 未执行 | |
| TC-17 | Excel 导入预览/错误/回滚 | 单测/构建通过，端到端未执行 | 非蓝本，新增；模板/解析单测通过，云托管 000003 迁移与真实导入待部署验证 |

## 4. 未执行原因与计划

1. M1 只有健康检查、多老师认证单测与前端骨架；业务用例（TC-01~TC-17）需等 M2 起实现。
2. 本机无 Docker，版本化迁移实测与集成测试在 Debian/CI 上执行（Q16）；数据库已确认 MySQL 5.7.18。
3. 云托管契约测试（100 KiB/1000 KiB/15 s、fileID、WS 首帧认证）需真实云环境或 mock 网关，待云托管 dev 环境建立后接入。

## 5. 缺陷记录

| 编号 | 现象 | 严重度 | 状态 | 根因/修复 |
| --- | --- | --- | --- | --- |
| D-01 | `vue-tsc` 报 `uni.request` 不接受 `PATCH` 与 `unknown` data | 低 | 已修复 | `uni.request` 类型不含 PATCH；H5 调试降级为 POST + `X-HTTP-Method-Override`，data 收窄为 `RequestData` |
| D-02 | `uni build -p mp-weixin` 报 `Rollup failed to resolve import "nostics" from pinia` | 中 | 已修复 | pinia 4.1.0 的传递依赖在 pnpm 符号链接布局下未被 Rollup 解析；将 `nostics@1.4.0` 加为小程序直接依赖并补 `pnpm-lock.yaml`；本地已用 Junction 验证构建，正式链接需在 `frontend/` 跑一次 `pnpm install` |
| D-03 | Sass 报 `@import` 与 legacy JS API 弃用 | 低 | 待处理 | 迁移到 `@use` 需改 tokens 与各页面引用；不影响构建，排入 M2 |
| D-04 | 公网 `GET /api/v1/dashboard/summary` 返回 500 | 高 | 已修复并复测 | 查询误用 `submissions.status`（`submissions` 无 status 列），改为 `task_assignments.status='submitted'`；2026-11-24 19:55 公网复测 200 |
| D-05 | 家长端复用教师 DTO，泄露 `note/tags/next_follow_up_at` | 高 | 已修复并线上复测 | 新增 `portalStudentDTO`，只返回 id/姓名/年级/学校/分组/状态；2026-11-24 生产 `/portal/students/{id}` 已确认不含这些字段 |
| D-06 | 无 token 请求返回 401 JSON 后又追加 500 JSON | 高 | 已修复，待部署 | `fail()` 写响应后返回 sentinel error，并配置 `khttp.ErrorEncoder` 识别 `X-HM-Handled`，避免 Kratos 二次编码 |
| D-07 | `PATCH /task-templates/{id}` 返回 `created_by=""`、`created_at` 为零值 | 中 | 已修复，待部署 | 更新后重新 SELECT 整行回填 |
| D-08 | 新增学员/新建任务/批阅弹层顶部字段被裁切、字段拥挤，弹层主题与首页不一致 | 高 | 已修复，待真机验收 | 弹层未限制高度且无滚动，内容超出视口；输入框未设固定高度导致原生 placeholder 纵向裁切。四个弹层统一 `max-height:88vh + overflow-y:auto`、输入框 `height:88rpx/line-height:88rpx`、字段间距 20rpx；纸张令牌全站生效 |
| D-09 | 生产 `GET /api/v1/portal/tasks` 500 `任务操作失败` | 高 | 已修复并线上复测 | `internal/data/task.go` 的家长任务/提交查询误用 `student_guardians.status`（该表无 status 列），改为只校验 `guardians.status='active'`；`portalAssignments` 与 `Submit` 两处均已修；2026-11-24 部署后家长任务/提交/打回/重交/批阅全链路通过 |
| D-10 | 家长提交绑定申请后直接 active、未关联学员，待审批列表看不到，无法审批 | 高 | 已修复，待生产验证 | `ListPendingGuardians`/`ApproveGuardian`/`RejectGuardian` 只查 `status='pending'`；改为同时接受 `active && NOT EXISTS(student_guardians)`，老师可把未绑定的 active 家长分配到学员 |
| D-11 | 家长用手机号直接登录时返回 `students: []`，用绑定码登录才返回学员 | 低 | 已修复，待部署 | `GuardianLogin` 的手机号路径只取 guardian 未查学员；补 `PortalHome` 回填 `students`，portal 本身不受影响 |
| D-12 | 任务详情“0 逾期”背后出现整块红色 | 中 | 已修复，待真机复验 | `.danger` 是全局按钮类，误命中 `<view class="stat danger">`；改为 `button.danger`/`.danger-btn`，统计卡不再继承红底；编译产物已确认 |
| D-13 | 家长手机号直接登录返回的 `students` 仍含教师侧 `note/tags/next_follow_up_at` | 高 | 已修复，待部署 | `GuardianLogin` 回填 `PortalHome` 后复用了教师 `studentDTO`；改为 `toPortalStudentDTO`，只返回 id/姓名/年级/学校/分组/状态 |



