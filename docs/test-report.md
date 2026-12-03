# 测试与验收报告

> 只记录**真实执行过**的验证。当前代码 `v1.9.1`（待发布），线上后端 `1.9.0`，体验版 `1.9.0+1`。

## 1. 本地静态与构建

| 检查 | 结果 | 备注 |
| --- | --- | --- |
| `go build ./...` | 通过 | 每次后端改动后执行 |
| `go vet ./...` | 通过 | |
| `go test ./...` | 通过 | biz/data/service/pkg 全部 ok |
| `gofmt -l .` | 无输出 | CI 有门禁 |
| `pnpm exec vue-tsc --noEmit` | 通过 | 小程序全量 |
| `pnpm build:mp-weixin` | 通过 | `DONE Build complete.`；仅 Sass @import 弃用警告 |
| CI run 59（`14cb851`） | 成功 | backend / frontend / image 全绿 |

## 2. 线上冒烟（生产域名，1.9.0）

| 脚本 | 覆盖 | 结果 |
| --- | --- | --- |
| `probe-binding.mjs` | 发码、凭码登录、预览/加绑、幂等、家长列表、解绑、归档联动、1054、停用/恢复 | 22/22 |
| `probe-work4.mjs` | 录播学员识别、`course_type=recording` 任务、发布、筛选（历史：录播课型已回退，脚本不再适用） | 11/11 |
| `probe-notify.mjs` | 作业提交→教师通知、预约→教师通知、未读数、已读 | 18/18 |
| `probe-work7.mjs` | 资料年级/audience 命中、归档后门户计数 | 9/9 |
| `probe-recording-write.mjs` | 录播自主提交、教师反馈、删除权限、409 | 12/12 |
| `probe-m10-delete.mjs` | 家长删除待反馈、已反馈 409、教师删除 | 13/13 |
| 1.9.0 预约改造临时探针 | 教师排课 201、家长 `GET /portal/schedules` 200 且日期正确、`POST /portal/bookings` 404、清理 200 | 通过 |
| `/healthz` | `{"status":"ok","version":"1.9.0"}` | 通过 |

- 测试数据均在脚本 `finally` 或用例末尾清理；学员有课时流水时用 `?force=1`。
- 2026-12-03 上线前再次通过 system SQL 清空业务数据：students/guardians/course_schedules/tasks/materials/slots/bookings 等全部为 0，只保留 staff 2、资料分类 6、可见性 24、迁移 18、audit_logs 1。
- SQL 控制台批量清理必须 `DELETE ... WHERE 1=1`。

## 3. 微信开发者工具走查

- 打开 `dist/build/mp-weixin`；owner 登录成功。
- 全局加载页：点「我是老师」先显示品牌加载页，约 0.5s 后进入教师登录，返回栈正确。
- 教师工作台、资料库、学员详情、作业档案、录播反馈、待批阅、任务详情可渲染。
- 资料库：年级含初/高中选项；可见范围 audience 可保存；门户按规则命中。
- 作业档案：点行打开提交详情，圆圈勾选两次可对比。
- 待批阅/任务详情：分组/年级筛选代码已接入，构建通过；未逐页点击验证。

## 4. 未验证 / 待验收

- [ ] 真机拍照上传、`wx.cloud.uploadFile`、图片预览。
- [ ] 真机订阅消息服务通知（三条模板）。
- [ ] 真机弱网、加载页、返回栈。
- [ ] 空的 MySQL 5.7.18 库执行 `000001`~`000018` up/down/up。
- [ ] 生产关闭公网后 `callContainer` 复测。
- [ ] 多孩子家长资料按孩子过滤（功能尚未实现）。

## 5. 已知问题

- 家长资料列表仍为多孩子并集（TODO P1）。
- Sass `@import` 弃用警告（不影响产物）。
- 沙箱内 `pnpm build:mp-weixin` 可能 `spawn EPERM`，需宿主/CI。
