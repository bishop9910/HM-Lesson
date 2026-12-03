# 鹤鸣老师课堂 · 家校交付系统（HM-Lesson）

> 把「客户分层跟进 / 任务下发与作业批阅 / 教师排课与课时台账 / 资料库 / 通知回执 / 家长门户 / 看板导出 / 录播服务」做成一套 **微信云托管 + 微信小程序** 的家校交付系统。

## 1. 当前状态

- **代码版本**：`v1.9.1`（1.9 系列第 2 个版本，1.9.x 属第一版）。后端版本见 `backend/internal/version/version.go`；小程序见 `frontend/apps/mp/src/manifest.json`（versionCode `191`）；`/healthz` 返回运行版本。
- **线上后端**：已部署 `v1.9.0`，生产库迁移 18 个（`000001`~`000018`）；`v1.9.1` 发布后执行 `000019`。
- **小程序体验版**：`1.9.0+1`（总包 687,116 B≈671 KB，主包 297,676 B≈291 KB，教师分包 389,440 B≈380 KB）。
- **生产数据**：2026-12-03 已清空业务数据，只保留 owner、内部 `system`、6 个资料分类、24 条可见性矩阵与 18 条迁移记录。
- **已验证**：`go build ./...`、`go vet ./...`、`go test ./...`、`gofmt -l .`、`vue-tsc --noEmit`、`pnpm build:mp-weixin`；线上冒烟覆盖绑定/多孩子、资料可见范围、录播提交、教师通知、排课日期/冲突/点名。
- **仍待**：上线安全收尾（关闭公网、删除环境密码、轮换 DB 账号、补上传校验）；真机验收；迁移 `000001`~`000019` 空库 down/up 复验。

## 2. 项目定位

面向独立学科老师（高中物理，班课与一对一并行）的私域交付工具，不是招生/售课平台。一期解决：

1. **学员分层与跟进**：分组、课程标签、年级、跟进记录、回访提醒、家长绑定。
2. **任务与作业闭环**：下发 → 提交（文字 + 图片）→ 批阅 / 打回 → 重交 → 两次提交对比 → 逾期统计。
3. **上课与课时**：老师在排课表直接设课 → 家长只读周课表 → 点名（到课扣课时/未到不扣），余额硬闸门。
4. **资料与通知**：分类矩阵 + 定向 audience、下载日志、通知回执/催办、导出。
5. **录播服务**：学员级服务期登记、剩余天数；学生自主多次提交练习/笔记，教师逐次反馈。
6. **教师排课表**：周视图、按老师/课程类型/学员分组筛选、owner 维护课程类型、点名扣课时、时间冲突、按周重复、课堂记录/照片。

## 3. 技术架构

```text
微信小程序（uni-app + Vue3 + TS + wot-design-uni）
  家长端主包 + 教师分包 pkg-teacher
        │  wx.cloud.callContainer / uploadFile
        ▼
微信云托管（单服务 hm-api，容器端口 80）
  Go 1.25 + Kratos v3 + HTTP/JSON
  启动迁移（embed migrations，GET_LOCK）
  进程内 worker（通知投递 / 回执再推）
        │
        ├── MySQL 5.7.18（云托管）
        └── COS（fileID，生产）
```

- 不使用 Redis；一期不做独立 worker 容器。
- 小程序不依赖服务器域名/域名 ICP 备案，`callContainer` 直连云托管。
- 生产必须关闭云托管公网访问；临时公网域名只用于联调。

## 4. 技术栈

| 层 | 选型 |
| --- | --- |
| 部署 | 微信云托管（上海，单服务 `hm-api`） |
| 后端 | Go 1.25.x、Kratos v3、GORM v2、MySQL 驱动 |
| 数据库 | MySQL 5.7.18，`utf8mb4_unicode_ci`，版本化 SQL 迁移 |
| 存储 | 云托管 COS / fileID；本地 MinIO |
| 前端 | uni-app（Vue3 + Vite）+ TypeScript + Pinia |
| UI | wot-design-uni + 自定义设计令牌（纸色/青绿/衬线标题） |
| CI | GitHub Actions：gofmt、build、test、vue-tsc、mp-weixin 构建、镜像 |
| 测试 | Go testing + testify；前端 `vue-tsc` + 构建校验；线上只读/可回滚冒烟脚本 |

## 5. 角色与入口

| 角色 | 入口 | 能力 |
| --- | --- | --- |
| 家长 | 主包 `pages/guardian-login` / `pages/portal/*` | 多孩子切换/加绑、任务提交、我的课表、课时/录播服务、资料、通知回执、消息 |
| 教师 owner | 分包 `pkg-teacher/*` | 全部功能：学员/家长/任务/排课/课时/资料/通知/班课/看板/成员/系统维护 |
| 教师 assistant | 分包 `pkg-teacher/*` | 批阅、下发任务、排课、资料处理；跟进/收费/导出/成员/设置为 owner 专属 |
| 内部 system | `pkg-teacher/pages/system` | 隐藏账号，审计/权限视图/受限 SQL 控制台（无 DDL，写操作审计） |

## 6. 已实现功能

- **认证与成员**：手机号+密码（Argon2id）、JWT、owner/assistant、成员管理、自助改密、内部 system 账号。
- **学员 CRM**：建档/编辑/归档/删除、分组、课程标签、年级枚举、跟进、批量删除、Excel 导入与回滚。
- **家长**：手机号绑定申请、6 位绑定码、审批设密码、多学员绑定（邀请码一码一学员）、解绑/停用、家长账号管理。
- **任务/作业**：课程类型（班课/一对一）、年级范围、时间范围筛选、任务图片、发布/关闭/删除、逐份批阅/打回/打分/批改图、多次提交 diff、作业档案（按任务/按学员、分数与提交时间排序）。
- **上课与课时**：教师排课 → 家长只读周课表（周切换、按天分组）→ 到课扣课时/余额预警；历史时段与预约只读保留；充值/调整/流水。
- **排课表**：周视图/老师筛选、课程类型与学员分组筛选、owner 维护课程类型（删除后历史课显示未知并可重选）、添加课程、点名扣课时（余额不足不扣）、冲突 409、按周重复 1–8 周、课堂表现/照片、剩余课时。
- **资料库**：六分类、矩阵 + audience（同类型 OR、跨类型 AND）、发布/归档/删除、下载日志。
- **通知/回执**：发布、回执、催办、48h 再推、回执 xlsx、家长未读角标；教师站内消息（作业提交等）。
- **班课**：班级、成员、出勤、归档。
- **看板/导出**：四组看板（60s 缓存）、回执导出。
- **录播**：服务期 CRUD/剩余天数/到期提醒色；家长自主提交（≤9 图、多次）、教师反馈/打分/打回/删除。
- **学情**：手写时间线（默认仅教师可见）、作业汇总、多孩子切换、资料/录播/档案入口。
- **体验**：全局加载页（`PAGE_LOADING_MS`，当前 500ms）、空态/错误态、二次确认、审计。

## 7. 仓库结构

```text
HM-Lesson/
├── AGENTS.md / README.md / HANDOVER.md / TODO.md
├── docs/                 # 需求、数据模型、ADR、部署、测试、问题清单
├── backend/
│   ├── cmd/hm/           # 单进程入口（HTTP + 内嵌 worker）
│   ├── internal/         # service / biz / data / server / conf
│   ├── migrations/       # 000001~000018，成对 up/down
│   ├── pkg/              # authz / storage / wx / notify / xlsx / idgen
│   └── Dockerfile
├── frontend/apps/mp/     # 家长端主包 + pkg-teacher 教师分包
├── deploy/               # 云托管与本地 compose
├── scripts/dev/          # 冒烟/探针脚本（从环境变量读账号）
└── .github/workflows/    # CI + 部署
```

## 8. 本地开发

### 8.1 环境

- Go 1.25.x、Node 20+、pnpm、微信开发者工具。
- MySQL 5.7.18（本地 Docker 或远程 dev 库）、MinIO（本地文件）。

### 8.2 启动

```powershell
# 后端（默认 :8000；云托管内 :80）
cd backend
go run ./cmd/hm

# 小程序构建
cd frontend/apps/mp
pnpm install
pnpm build:mp-weixin
# 用微信开发者工具导入 dist/build/mp-weixin
```

启动时自动执行 `migrations/*.up.sql`；手工迁移用 `go run ./cmd/migrate up|down|version`。

### 8.3 常用校验

```powershell
cd backend
go build ./...
go vet ./...
go test ./...
gofmt -l .
cd ../frontend/apps/mp
pnpm exec vue-tsc --noEmit
pnpm build:mp-weixin
```

## 9. 数据库与迁移

- 迁移位于 `backend/migrations/NNNN_<snake>.up.sql` / `.down.sql`，成对提供，只前进。
- 当前 19 个：初始化、教学、导入、任务模板、通知/批改图、订阅、预约课时（含 000008 重建）、家长密码、系统账号、资料库、通知投递、M10 标签/服务期、任务筛选、录播/学情、任务图片、排课表、教师通知、排课课程类型。
- MySQL 5.7 限制：无部分唯一索引、CHECK 不生效、JSON 无默认值；枚举/范围校验必须在 Go 侧再做一遍。
- 所有时间 UTC 入库；DSN 必须 `time_zone='+00:00'`。

## 10. 部署

详见 [`docs/deploy-wechat-cloudrun.md`](docs/deploy-wechat-cloudrun.md)。要点：

1. 构建镜像（根 `Dockerfile`，`ARG VERSION=1.9.1`）。
2. 云托管环境变量：`HM_DB_DSN`、`HM_JWT_SECRET`、`HM_WX_APP_ID`、`HM_WX_CALL_MODE=cloud`、`HM_WX_SUBSCRIBE_TEMPLATES`、`HM_BOOTSTRAP_PASSWORD`（首启后删除）等。
3. 订阅消息走云调用，需在云托管控制台配置 `subscribeMessage.send` 权限与 URL 白名单（`http://api.weixin.qq.com/cgi-bin/message/subscribe/send`）。
4. 上线后关闭公网访问，删除 bootstrap/system 初始密码，轮换 DB 账号。

## 11. 范围边界（不做）

即时通讯/聊天/群聊/客服、直播授课、商城交易、自动最优排课、短信兜底、线上支付/退款、视频托管/播放/售课。录播只做服务期与练习反馈，不接支付。

## 12. 文档索引

| 文档 | 读者 | 内容 |
| --- | --- | --- |
| [`AGENTS.md`](AGENTS.md) | Agent/开发 | 强制工程规范、红线、技术栈、DoD |
| [`HANDOVER.md`](HANDOVER.md) | 接手 Agent | 代码地图、接口分组、踩坑、当前状态 |
| [`TODO.md`](TODO.md) | 全员 | 仅保留未完成项与上线检查 |
| [`docs/backend-requirements.md`](docs/backend-requirements.md) | 后端/产品 | 业务规则、权限、接口与状态机 |
| [`docs/data-model.md`](docs/data-model.md) | 后端 | 表结构、索引、迁移与字段语义 |
| [`docs/frontend-requirements.md`](docs/frontend-requirements.md) | 前端/设计 | 页面清单、交互、三态与验收 |
| [`docs/decisions.md`](docs/decisions.md) | 全员 | ADR-001~ADR-043 |
| [`docs/open-questions.md`](docs/open-questions.md) | 全员 | 仍待确认的上线决策（L1–L4）与已定制度性结论 |
| [`docs/deploy-wechat-cloudrun.md`](docs/deploy-wechat-cloudrun.md) | 运维 | 云托管、环境变量、排错 |
| [`docs/test-report.md`](docs/test-report.md) | 全员 | 最近验证结果与待验证项 |

## 13. 约定

- 文档优先级：用户当次指令 > `AGENTS.md` > 需求/数据/前端/部署文档 > README > 代码注释。
- 产品规则变化先改需求文档，再改代码；架构选择写 ADR。
- 不主动安装依赖；只本地 commit，绝不执行 `git push`。
