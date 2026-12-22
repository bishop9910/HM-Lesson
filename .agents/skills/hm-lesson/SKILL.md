---
name: hm-lesson
description: 在 HM-Lesson 仓库开发、排查或评审 Go Kratos v3 后端、微信小程序 UI 与交互、uni-app Vue 3 和 Pinia、MySQL 数据及微信云托管联调时使用。按任务关联项目规范和本机设计、开发技能。
---

# HM-Lesson 项目协作

以本技能所在仓库为根目录。遵循 [AGENTS.md](../../../AGENTS.md)，从 [交接记录](../../../HANDOVER.md) 定位代码，按 [路线图](../../../docs/roadmap.md) 和 [待办](../../../TODO.md) 区分已实现和待验收。先核对 [未决问题](../../../docs/open-questions.md)，涉及产品规则时先同步相应需求与决策。

## 按任务选择

下表对应 Skills Manager 的 `HM-Lesson` 预设。只读取与当前任务相关的技能。优先按会话目录找到对应的 `SKILL.md`。未部署到会话的技能从用户主目录下的 `.skills-manager/skills/<库名>/SKILL.md` 读取，引用文件相对该技能目录解析。若位置有变，用 `manage-skills` 查询库里的实际路径。缺少可选技能时依据项目文档继续，不自动下载安装。

| 工作 | 指引和关联技能 |
| --- | --- |
| 代码定位、跨模块排查 | 使用 `graphflow`，传入当前仓库绝对路径。优先查询上下文，大改动先规划。MCP 不可用时按本机 CLI 帮助选用相应命令。 |
| Go 接口、权限、事务、迁移 | 使用 `kratos-skills` 的分层、排错和评审流程。该技能面向 v2，本项目用 v3，版本适配见下文。 |
| 页面设计、布局重构、视觉走查 | 按 [界面线框与验收](../../../docs/ui-m2.md) 确定首屏任务。设计用 `frontend-design`（库名 `frontend-design-2`），视觉评审用 `ui-taste`。 |
| Sleek 移动端设计稿 | 用户明确选用 Sleek 时读取 `design-mobile-apps`。外部服务需要授权，页面实现仍按 uni-app 规范。 |
| Vue 组件、页面状态、接口联调 | 阅读 [前端需求](../../../docs/frontend-requirements.md) 和 `vue-best-practices`。涉及 Pinia store 时再读 `vue-pinia-best-practices`。 |
| 微信开发者工具、预览与运行时排查 | 使用 `wechatide-skill`，按场景选择编译、模拟器操作或日志取证。区分预览、上传和发布，遵守本次授权范围。 |
| 微信云托管、文件上传、发布排查 | 查 [部署手册](../../../docs/deploy-wechat-cloudrun.md) 和 [验收记录](../../../docs/test-report.md)，区分本地构建、云端实测与真机验收。 |

## 项目适配

- 后端以 [go.mod](../../../backend/go.mod) 和 [服务入口](../../../backend/cmd/hm/main.go) 为准。沿路由追踪 service、biz、data，检查实际依赖组装。先核对 v3 的 API 和中间件签名，不照搬 v2 导入路径、生成命令或 Wire 假设。涉及学员与课时，按 [后端需求](../../../docs/backend-requirements.md) 和 [数据模型](../../../docs/data-model.md) 核对绑定范围、越权 404、幂等及事务。
- 小程序优先复用 [设计令牌](../../../frontend/apps/mp/src/styles/tokens.scss)、[公共样式](../../../frontend/apps/mp/src/styles/workspace.scss)、`HmRow`、`HmTabs`。家长主包检查切换孩子后的数据一致性，教师分包检查连续操作、筛选和返回位置。跨端变更沿 [统一请求入口](../../../frontend/apps/mp/src/utils/request.ts) 核对字段和错误处理。
- 项目规范和用户指定的范围优先于通用技能建议。按改动范围执行验证，报告实际结果、未验证项与回滚方式。
