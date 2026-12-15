# 架构与维护指南

[返回使用入口](../README.md) · [独立年鉴操作手册](yearbook-standalone.md)

## 按责任找代码

| 边界 | 入口 | 哪些事情属于这里 |
|---|---|---|
| 进程入口和 Web 编排 | [main.go](../main.go) | 分派 CLI/服务；注册回环 HTTP 路由；协调扫码、同步、导入、公开快照、删除与嵌入资源 |
| 平台协议 | [internal/jike](../internal/jike/client.go) | 私有 API、扫码会话、刷新 token、查本人资料、使用账号 `username` 获取个人动态和游标分页 |
| 持久化与数据结构 | [store](../internal/store/store.go)、[model](../internal/model/model.go) | 进程内锁、临时文件与原子替换、凭证加解密；区分原始 `Dataset`、聚合 `Archive`、发布设置与公开快照 |
| 全档案统计 | [internal/analytics](../internal/analytics/analytics.go) | 所有时间/近三年/近一年的圈子统计、生涯、时段、连续天数、字段完整度与可解释画像 |
| 年度统计 | [internal/yearbook](../internal/yearbook/report.go) | `Build(dataset, year, loc)` 返回 `Report`，仅用所选自然年的记录和必要的相邻上年基线；不执行登录、抓图、持久化或绘图 |
| 年度适配 | [Web handler](../annual.go)、[CLI](../yearbook_cli.go)、[图片读取](../annual_photo.go) | 选择档案/备份/demo、年份与时区；获取入选配图。年度图片路由只服务已选中的图片，不是任意 URL 代理 |
| 展示和导出 | [SPA](../web/app.js)、[年度页面](../web/annual.js)、[共享导出器](../web/yearbook-export.js)、[九图](../web/annual-cards.js)、[地图](../web/town-map.js) | DOM 控件只负责输入和预览；Markdown、单图绘制、PNG 编码、ZIP 和 SVG 复用于两个入口 |
| 独立渲染与对话入口 | [Node runner](../web/yearbook-runner.cjs)、[skill](../.agents/skills/jike-yearbook/SKILL.md)、[跨宿主启动器](../.agents/skills/jike-yearbook/run.cjs)、[兼容旧版的 shell 入口](../.agents/skills/jike-yearbook/export.sh) | Agent 启动器选择并校验同包引擎，Runner 渲染并写交付清单；Skill 将用户意图转为 CLI 参数，不自己算数据、解析 token 或模拟点击页面 |

## 三条主要数据流

**采集 → 持久化。** 浏览器向 `POST /api/auth/start` 申请会话；`GET /api/auth/poll` 等待本人确认。Go 端保存凭证，`GET /api/me` 返回当前账号，`POST /api/sync` 读取资料并逐页拉取动态。客户端请求 `Accept: application/x-ndjson` 时，[进度响应](../sync_response.go)逐阶段报告读取账号、已扫页数与记录数、分析、保存及终态；普通调用仍可收 JSON。只有完整分页结果才替换 Dataset，随后返回分析档案。`GET /api/demo` 则在内存中生成样例，不执行保存。

**本地档案 → 网页年鉴。** `GET /api/archive` 返回全档案分析；`GET /api/annual?year=2026` 返回年度 Report v1；`demo=1` 明确改用示例。网页选择年份后，以报告绘制九图和独立的小镇地图。有入选图片时请求 `GET /api/annual/photo`（同一年份和来源）；浏览器拿到同源图像后可安全导出 Canvas。主页二维码在本机生成，指向用户主页，与登录二维码无关。

**文件 / 现有档案 / 示例 → CLI 年鉴。** 三种来源互斥。CLI 直接读取 Dataset，不调用导入或扫码接口。Go 将受限的年度 DTO 与所需静态文件写入私有临时目录，Node 先写 Markdown、SVG；若有 QR 和浏览器，再开一次性的 `127.0.0.1` 随机端口和临时浏览器配置目录，使用与网页相同的 JS 绘图。临时页面只用同源脚本和数据图片，不依赖常驻 Web 服务、CDN 字体或 8787 端口。最后写 manifest，关闭临时服务、清理临时资源；指定的输出目录保留。

## 存储与边界

| 内容 | 生命周期与用途 |
|---|---|
| `dataset.json` | 当前账号档案或导入数据，是重算的依据；包含原文、图片链接和可能的原始响应字段。网页导入会替换它；CLI `--input` 不会。 |
| `credentials.bin`、`local.key` | 加密凭证和本地密钥，用于 Web 同步；CLI 只读生成不需要二者。不要打印、上传或随发行包分发。 |
| `publication.json`、`snapshot.json` | 公开配置与生成时冻结的精简快照。后续更新个人数据不会自动重新发布；公开页只读快照。 |
| 内存中的 `Archive` / 年度 `Report` | 衍生数据，不替代原始备份。`dataCompleteness` 衡量字段覆盖，不能证明已拉取全部历史。 |
| 导出目录 | 指定的新目录，与应用数据目录分离。ZIP、图片和 Markdown 属于可分享但可能识别用户的文件，不自动上传。 |

默认应用目录以 `os.UserConfigDir()` 为根。Web 用 `JIKE_DATA_DIR` 覆盖；CLI `--source archive` 的优先级是 `--data-dir` → `JIKE_DATA_DIR` → 系统默认。不从任意当前工作目录猜测个人数据。`--input` 和 `--demo` 不使用这个查找链。

## 修改入口和回归路径

- **改评选口径**：先改年度计算包及 [report_test.go](../internal/yearbook/report_test.go)，再核对报告文案和卡片。例：最佳文字是当年互动总数最高的纯文字原创，不能拿带图动态补位；未收录上年不等于上年为零。
- **改布局**：九图、地图各有自己的渲染器。保留九图的次序、1080×1440 尺寸和主页码静区；小镇 SVG 是独立附图，不改变原九图 ZIP 的内容。不要在 CLI 另写一份绘图逻辑。
- **改报告结构**：Web API 和 CLI renderer 共用 `Report.version`。修改字段时同步检查 Go 契约测试、[前端测试](../web_yearbook_test.mjs)、runner 支持的版本及部分导出行为。
- **改打包或安装**：核对[发行脚本](../scripts/package-yearbook.sh)的文件白名单、[安装脚本](../scripts/install-yearbook.sh)的冲突处理。不把整个仓库、`.data` 或图片样张打入安装包。

在仓库根目录运行：

```sh
make test vet build
node --test web_yearbook_test.mjs
make yearbook-release
pkg="dist/jike-yearbook-$(go env GOOS)-$(go env GOARCH).tar.gz"
sh scripts/check-yearbook-release.sh "$pkg"                        # 临时目录安装，验证部分导出及拒绝覆盖
YEARBOOK_CHECK_FULL=1 sh scripts/check-yearbook-release.sh "$pkg"   # 另需可启动的 Chromium；验证备份和 demo 九图
```

[发行验收脚本](../scripts/check-yearbook-release.sh)使用合成备份和示例，在非项目目录运行。它不安装到真实用户目录、不接触个人凭证，并会打印保留的临时结果位置。实际扫码需本人用即刻 App 验证，不能以 fixture 测试取代。
