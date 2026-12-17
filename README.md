# 即刻档案 · Jike Archive

即刻档案是一个非官方、本地优先的个人动态归档工具。它把本人授权同步的动态或已有备份整理成生涯档案、兴趣地图和年度总结。网页适合扫码、更新和预览；命令行与 skill 适合从备份重复导出，不必开启网页服务。

## 选一个入口

| 我想做什么 | 使用方式 | 需要什么 |
|---|---|---|
| 先体验，不登录 | 启动应用，打开[示例年鉴](http://127.0.0.1:8787/?demo=1#annual) | 本机浏览器；源码构建需 Go 1.22+ |
| 扫码建立或更新真实档案 | 打开[本机首页](http://127.0.0.1:8787/)，选择「扫码建立档案」 | 即刻 App、网络和可写的数据目录 |
| 从 JSON 备份生成报告、九张分享图和地图 | `jike-archive yearbook export --input … --out …` | 独立程序、Node.js 20+；PNG 另需 Chrome/Chromium 和中文字体 |
| 在对话中生成年鉴 | 使用 [jike-yearbook 技能](.agents/skills/jike-yearbook/SKILL.md) | 源码仓库内可发现项目级技能；跨项目使用请[安装用户级技能](docs/yearbook-standalone.md#安装与发现) |
| 转发给使用 Codex、WorkBuddy 或豆包的朋友 | 发送 `dist/jike-yearbook.zip` 或它的可信下载链接；不要只转发 SKILL.md | [各宿主导入方式、依赖与验证步骤](docs/yearbook-standalone.md#跨平台-agent-skill) |

## 快速开始：运行网页

在项目根目录执行（下文 shell 命令适用于 macOS/Linux）：

```sh
make build
JIKE_DATA_DIR="$PWD/.data" ./jike-archive-macos
```

打开 <http://127.0.0.1:8787/>。`Ctrl+C` 停止服务，不删除档案。前端资源已嵌入二进制，浏览器无需安装 npm 依赖。`make build` 的输出名固定为 `jike-archive-macos`，架构由当前 Go 工具链决定；也可用 `go build -o jike-archive .` 自行命名。

**先选定数据目录，之后启动时保持一致。** 上例用工作区的 `.data`；不指定 `JIKE_DATA_DIR` 时，程序使用系统用户配置目录下的 `jike-archive`（macOS 通常是 `~/Library/Application Support/jike-archive`）。两者不会自动合并。换目录后看到欢迎页，不表示原档案丢失。

### 日常操作

1. **建立档案**：点击「扫码建立档案」，本人用即刻 App 确认。程序自动识别账号并分页拉取动态；仅在识别失败时手填个人主页链接中的 `username`，不是昵称。也可导入原始 Dataset JSON。**网页导入会替换当前档案**；只想分析文件、不替换数据时请用独立 CLI。
2. **浏览和更新**：在「我的档案」查看兴趣地图、表达节奏和人格分析。点击「重新扫描」，查看真实页数和动态条数；只有扫描到末页且全部记录通过与 JSON 导入相同的校验后，才会替换本地档案。结果为空、超过记录数上限，或任一条动态缺少有效 ID、发布时间时，整次同步不保存；不会跳过坏记录，也不会新建空档案。示例模式只刷新示例，导入模式只重算本地数据。
3. **生成年鉴**：进入[年度总结](http://127.0.0.1:8787/#annual)，选自然年，点击九个平铺选项切换预览。可下载单张 PNG、Markdown，或九图加报告的 ZIP。**即刻镇旅行地图是独立附图**，在地图板块下载 SVG，不占九图名额。
4. **备份**：在设置中选「导出原始数据」获得可恢复的 Dataset（含 `posts`）。「导出档案 JSON」是聚合分析结果，不是原始备份，不能还原动态。原始 JSON 的导出和恢复共用容量预算：默认 256 MiB（按实际文件字节计），最多 100,000 条记录；超出容量会明确报错，不返回残缺备份，也不会覆盖已有档案。若已有备份更大，请在恢复端设置 `JIKE_BACKUP_MAX_MIB` 后重启（1–4096 MiB）；跨机备份应在导出端和恢复端配置足够的上限，并预留内存。
5. **安全恢复**：选择文件后先预览记录数。每条动态必须有非空 ID 和可解析的发布时间；有一条不合格就整份拒绝，不会悄悄跳过。确认替换已有档案前，程序会在本机保存上一版（只保留一份）。可在「数据与隐私」下载上次导入前的备份，再按正常导入流程恢复。删除全部数据也会清除这份备份。预览十分钟后过期，档案有变动需重新预览。
6. **示例与公开**：示例在独立的只读页面运行，两个 JSON 导出都只含示例数据；不能在示例里导入、登录、发布、撤回或清除真实数据。关闭公开摘要或隐藏精确数字后，访客接口不会返回发帖数、表达日与覆盖年份，旧快照也按此规则读取。清除凭证后，先前启动的扫码、资料读取和同步不能把凭证写回来。

## 独立使用：不开网页也能导出

在源码根目录构建后，下面这条命令可以离线试跑，不读取个人账号，也不依赖 8787 端口：

```sh
./jike-archive-macos yearbook export --demo --offline --out ./yearbook-exports/demo-first
```

输出目录必须尚不存在。如果还没有可用的 Chrome，加 `--no-browser` 先生成文字报告和地图。安装独立版后，在任意目录都可以执行：

```sh
jike-archive yearbook export --input '/绝对路径/即刻原始备份.json' \
  --year 2026 --tz Asia/Shanghai --offline --out ./我的即刻年鉴-2026
```

导出完成后看 `manifest.json`，而不仅是退出码：`complete` 表示产物齐全；`partial` 表示只完成部分导出，原因在 `warnings`。安装、参数、产物、故障排查见[独立版手册](docs/yearbook-standalone.md)。

## 项目架构

**一个 Go 可执行文件，两种运行模式，一套年鉴规则。** 无参数启动本机 HTTP 服务；`yearbook export` 是只读批处理入口。Skill 调 CLI，不是第三套统计实现。

```text
即刻 App 确认 → Go 即刻客户端 → 本地 Dataset ← 网页导入原始备份
                                  │
                 ┌────────────────┴────────────────┐
          analytics.Build                     yearbook.Build
          全历史档案 / 兴趣地图                 自然年 Report v1
                                                   │
             网页预览（用户浏览器） ─── 共享 JS 渲染与导出 ─── CLI（Node + 可选 Chromium）
                                                   │
                                        Markdown / PNG / ZIP / 地图 SVG
```

CLI 也可直接读一份备份或生成 demo，跳过上图的登录、同步和入库步骤。[架构与维护指南](docs/architecture.md)给出模块入口、请求链路、文件归属、隐私边界和改动后的验证方法。

## 数据与隐私

- 扫码、刷新凭证和同步需要联系即刻；真实年度图片可能从即刻图床下载。**本地优先不等于不会联网**。离线 CLI 用 `--offline` 禁止下载远程配图。
- 凭证以 AES-GCM 加密保存在本机，密钥也在本机。原始帖子、公开快照和导出文件不是加密保险库。不要提交个人数据目录，也不要把回环服务反向代理成公网管理后台。
- 公开快照须手动发布或撤回；生成、导出年鉴不等于公开发布。九张图的主页二维码、原文、互动对象昵称、配图均可能识别本人或他人，请逐张预览。

## 开发与提交

```sh
make test vet build                 # Go 测试、静态检查、编译（含前端资源）
node --test web_yearbook_test.mjs    # 前端年鉴与导出回归测试
node --test scripts/agent-skill.test.cjs   # 跨平台引擎选择、完整性与浏览器路径
make yearbook-skill                 # 分享给 Agent：一个含 Mac / Windows 四套引擎的 ZIP
make yearbook-release               # 原有的单平台 CLI 安装包（macOS/Linux）
```

修改 `web/` 后需要**重新构建并重启**，刷新浏览器本身不会更新已嵌入旧进程的资源。开发工作在 `feature/*` 等非 `main` 分支上提交；核对 `git diff --cached --stat`，确认不含 `.data/`、导出目录、样张和构建产物。`main` 只接受经审查的开发分支合并。本地 `.git/hooks` 不随克隆传播，不要把本地 hook 当作服务端保护。
