# 即刻档案 · Skill 与本机程序

已有档案或原始备份时，生成报告不依赖源码仓库、工作目录、常驻 Web 服务或 Agent。CLI 与原网页使用同一套年度选择规则、版式和地图。导出不会刷新、删除或替换任何档案。

## 跨平台 Agent Skill

分享 [GitHub 技能目录](https://github.com/findingsea/jike-archive/tree/codex-skill-link/.agents/skills/jike-archive)，让 Agent 安装整个目录。首次使用 `node run.cjs --doctor` 获取引擎并验证。安装阶段不需要扫码，也不会读取个人档案。直接打开链接仅浏览代码，实际安装由本地 Agent 完成。

- 下载清单 `download.json` 固定 Git 提交和各平台的 SHA-256。引擎仅从项目的 raw.githubusercontent.com 地址下载，缓存到 `~/.cache/jike-archive/engines`。不自动追踪最新版，更新时重新安装技能目录。校验失败请停止，确认来源后清理对应缓存。
- 断网前可执行 `node run.cjs --doctor --offline` 检查缓存。完全离线的年鉴命令也需加 `--offline`。没有缓存且无法访问 GitHub 时可直接安装离线包。
- 无法从 GitHub 导入目录的宿主可以在本地项目中读技能说明并运行同级脚本，前提是用户已允许本地执行。这样只在本次会话使用。

离线分发可使用 `dist/jike-archive.zip`。ZIP 根目录即完整 Skill：`SKILL.md`、`run.cjs`、`engines.json`、六个本机引擎和依赖许可。接收方无需 Go、Python、Bash、npm 包或发送者的电脑。**仍需本地 Node.js 20+；九图还需要可启动的 Edge、Chrome 或 Chromium 和中文字体。** 不包含个人数据，不自动上传、不改 Agent 配置、不绕过系统签名/企业策略。包内校验仅防止程序缺损；有来源疑问时应通过可信渠道核对发行方提供的整包 SHA-256。宿主可能限制包大小、二进制附件和进程启动。

| 接收方 | 初次导入 | 生成方式 |
|---|---|---|
| Codex 本地 CLI / IDE | 优先让 `$skill-installer` 安装上方 GitHub 目录。离线时将 ZIP 内容解压为一个名为 `jike-archive` 的目录，放入此版本实际发现的技能根目录（以 [Codex 官方说明](https://developers.openai.com/codex/skills/) 为准），让新会话发现它。避免重复嵌套目录。 | 在会话点名 `$jike-archive`，附自己的本地备份路径。 |
| WorkBuddy | 官方支持在「技能 → 添加技能 → 上传技能」导入自有技能包，可交给接收方选择该 ZIP；未上架的自定义技能不等同于市场对话安装。见[官方技能说明](https://www.workbuddy.cn/docs/workbuddy/From-Beginner-to-Expert-Guide/Function-Description/Skills-Market)。 | 启用技能，在有本地文件/终端权限的会话里请求生成；是否允许包内二进制以该版本与组织策略为准。 |
| 豆包办公，本地电脑模式 | 如果接收方版本提供技能导入就使用其入口；否则将 ZIP 解压为当前环境已授权的用户技能根目录下的 `jike-archive/`，新会话确认能发现该技能。不硬编码 Profile 或用户目录。 | 说「用即刻档案，从我选的备份生成年度总结」。纯聊天或仅云端执行不等于本地文件授权。 |

无需全局安装也能试用：让有本机文件与命令权限的 Agent 解压到经授权的空目录，读取该目录的 SKILL.md 并执行同级 run.cjs；**这只代表本次按说明调用，不代表已经完成宿主原生安装**。自带 `--doctor` 检测引擎；`--open-archive` 是需本人明确授权的扫码入口。若宿主不允许本地执行，不能在该模式下生成。Windows 用原生 Windows Node，而不是 WSL；空格和中文路径均以独立参数传入。

转发时可附：**请在我的本机使用这份「即刻档案」Skill。先检查环境，确认我选的即刻原始 JSON 后，离线生成最新有记录年份的年报、九图和地图；不要上传备份。**

维护者：`make archive-skill` 交叉构建 darwin/arm64、darwin/amd64、windows/amd64、windows/arm64、linux/amd64、linux/arm64，输出 ZIP 和 `.sha256`。`python3 scripts/check-agent-skill.py dist/jike-archive.zip --full` 在当前原生系统从陌生目录运行离线验收（Windows 也可用 `py -3`）；不读真实档案、不安装到任何宿主。交叉编译不代表 Windows 真机或任一宿主的原生导入经过验证。

### 维护者更新引擎

1. 在干净的源码检出目录运行 `make archive-skill` 和上面的完整验收。不要从包含私人文件的工作目录打包。
2. 执行 `python3 scripts/prepare-skill-link.py`。脚本创建独立的本地引擎分支，只有平台文件和许可证，并更新项目 Skill 的 `download.json`。不会自动推送。
3. 检查并推送脚本列出的引擎分支，保留已发布的旧分支以支持旧版客户端。确认引擎可下载后再将清单和启动脚本一起发布到分发分支。只更改说明或启动脚本时可复用原清单。

## 安装与发现

1. 解压适合本机系统和架构的 `jike-archive-<os>-<arch>.tar.gz`。安装 Node.js 20+；若要九张 PNG，安装 Chrome/Chromium 及中文字体。无需 npm 包或 Python。
2. 在解压目录执行 `sh install.sh`。默认安装 skill 到 `${DSH_HOME:-$HOME/.dsh}/skills/jike-archive`，并在 `~/.local/bin` 建立 `jike-archive` 命令链接。确保该 bin 目录在 PATH 中。不使用 sudo，不修改 shell 配置，遇同名文件会停止而非覆盖。自定义安装目录：`sh install.sh /absolute/skill-root /absolute/bin-dir`。
3. 不想安装也可以直接从解压目录运行 `node skill/run.cjs --help`。安装后的 DSH 在其他项目中可发现 `jike-archive`，本仓库仍保留项目级 skill。

## 使用即刻档案

在新会话中说「用 $jike-archive 查看同步状态」「分析我的兴趣变化」「备份我的即刻档案」或「生成我的年度总结」。扫码和恢复需要本人在本机页面确认。分析、状态查询和备份可离线执行，备份只写入新文件，不会覆盖原档案。

在解压的 Skill 目录中可以直接运行以下命令。把示例中的目录换成自己的档案目录。

```sh
node run.cjs --doctor
node run.cjs open --data-dir "/path/to/archive"
node run.cjs status --data-dir "/path/to/archive"
node run.cjs analyze --data-dir "/path/to/archive"
node run.cjs backup --data-dir "/path/to/archive" --out "./backup.json"
node run.cjs yearbook --demo --offline --out "./demo-result"
```

open 启动本机应用，默认使用 127.0.0.1:8787。可用 JIKE_PORT 切换端口。在首页进入我的档案、深度分析、导出档案或数据与隐私。选择文件导入时先看预览，再确认替换。如需分享，请将导出文件自行发送给对方。跨目录调用同一份 run.cjs 时用绝对路径。

## 直接使用年鉴命令

```sh
# 离线试跑，不读取个人账号
jike-archive yearbook export --demo --year 2025 --offline --out ./demo-2025
# 从指定原始 Dataset JSON 直接生成，不导入/覆盖已有档案
jike-archive yearbook export --input '/absolute/path/备份.json' --year 2026 --out ./my-2026
# 从已知的本地数据目录生成；不是任意工作目录下的 .data
jike-archive yearbook export --source archive --data-dir '/absolute/path/to/archive' --year 2026 --out ./my-2026-latest
```

`--out` 必须是一个新目录，而非已有目录或 ZIP 文件。年份省略时使用档案里最新有效年份。`--tz Asia/Shanghai` 指定自然年的统计时区。仅打开离线备份且禁止下载图片，使用 `--offline`；`--no-browser` 表示不生成 PNG，`--browser /absolute/path/to/chrome` 指定浏览器可执行文件。导出完整 PNG 与导出文字并非同一件事：请检查 `manifest.json` 中的产物和警告，即使进程正常结束也不要把部分导出误当作全套。

### 如何判断导出成功

| 清单状态 | 实际内容 | 下一步 |
|---|---|---|
| `complete` | 9 张卡片 PNG、1 张 1080×10160 长图 PNG、1 份 Markdown、1 张 SVG 地图、1 个 ZIP、1 份 manifest，共 14 个文件 | 看 `warnings`，预览原文、配图和主页码后再分享。`complete` 不代表每条原图都成功获取。 |
| `partial` | Markdown、SVG 和 manifest；浏览器完全不可用时没有九图 ZIP。仅长图失败时保留九图和 ZIP | 查看警告。若主动使用 `--no-browser`，这是预期结果；要补齐九图，请排除原因后指定另一个新目录重跑。 |

ZIP 内是 9 张 PNG 和 Markdown；长图和地图在 ZIP 外独立提供。长图文件名为 `即刻年鉴-年份-长图.png`，包含全部九项总结。`--offline` 控制是否访问远程图片，**不等同于** `--no-browser`：前者仍可用本机 Chrome 绘图，后者不生成图片。

### 常见问题

- **命令找不到**：确认 `~/.local/bin` 在 PATH，或直接执行解压包中的 `node skill/run.cjs --help`。从源码构建时，使用 `./jike-archive-macos yearbook export …`。
- **归档不存在 / 所选年份没有有效记录**：确认指向当时启动应用使用的目录；沙箱中常显式指定工作区 `.data`。备份必须是包含 `posts` 数组的原始 Dataset，不是聚合报告。先省略 `--year` 验证最新有记录年份。
- **目录已存在**：导出器不会覆盖旧交付，换一个新的 `--out` 即可，无需删除旧目录。
- **浏览器找不到或无法启动**：用 `--browser` 指向 Chrome/Chromium 可执行文件（macOS 不是 `.app` 目录本身）。若运行环境禁止浏览器启动，改在允许浏览器运行的环境中导出，或用 `--no-browser` 先取报告和地图。
- **报告有了，但没有分享卡**：检查清单是否提示缺少有效主页标识。不要用昵称或登录二维码替代账号主页码；必要时重新确认数据来源。
- **年度最佳图片为空或不可用**：当年没有符合条件的带图动态、CDN 下载失败或主动离线都可能导致无图；不需要为此清除登录凭证或删除档案。

## 扫码、数据与网络边界

无参数运行同一个 `jike-archive` 程序仍是原网页。需要新的账号数据时，让本人在本地页面扫码并确认，完成同步后可关闭服务，再单独执行导出。命令不会自行发起扫码。首次同步和重新扫描会核对各年份的互动，网络中断可从已完成的动态继续。在线 `--source archive` 导出发现所选年份互动不齐时，会用本地凭证验证本人、查询明细并更新榜单。使用 `--no-photo` 可查询互动并跳过远程图片。同步依赖即刻非官方 API；真实配图下载仅使用允许的即刻图床，不发送账号凭证。使用 `--offline` 不访问即刻。备份、示例不查询互动。互动未齐会在清单中标为 partial，即使已经生成全部图片也请核对覆盖数。

完整导出包含一张长图、九张 1080×1440 PNG、Markdown 年报、原有九图＋年报的 ZIP、独立的即刻镇 SVG 和清单。没有上年档案不计算同比；没有最佳图片候选或原图不可用会用说明替代；没有有效主页码时不伪造分享卡。不要公开包含第三方昵称或个人原文的文件，除非用户已预览并确认。

开发者：在项目根目录执行 `make archive-release` 生成当前平台发行包；`GOOS=linux GOARCH=amd64 make archive-release` 可交叉编译，目标系统仍需自己的运行时。仅当前实测平台可以称为经过端到端验收。升级时先核对自己安装的版本与文件，安装脚本不会自动删除旧版或用户数据。

### Skill 检测到档案缺口时

新版 run.cjs 在生成前检查档案。档案缺失、记录无效、选定年份无数据或分享图缺少主页标识时，返回 REAUTH_REQUIRED。读取档案目录或标记为即刻同步的备份时，还要确认已扫描到末页，并检查同步时间。当前年和未指定年份按所选时区当天零点判断，往年按次年元旦零点判断。指定的普通 JSON 备份只校验可用性，无法证明平台覆盖范围。

Agent 会先提示缺口。本人同意后，通过 --open-archive --data-dir 指向确认的目录，在本机 [重新扫码并拉取动态](http://127.0.0.1:8787/?reauthorize=1)。同步成功后由 Agent 复查并重试一次。授权取消、同步失败或仍没有记录时停止。明确只需旧快照时可用 --require-current=false。独立 Go CLI 可用 --offline 只读历史快照，使用 --require-current 可启用相同检查。
