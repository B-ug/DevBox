# DevBox

Windows 上的开发者工具箱。界面使用 [MyGo](https://mygo.egoist.dev) Native UI 绘制，不使用 WebView。

优先支持 Windows 11。

## 已有功能

- 主窗口：默认 1200×800，最小 900×600
- 侧边导航、工作区和状态栏。导航和常用操作带图标；说明性文字收在圆圈问号里，鼠标移上去即显示。有收藏或最近使用时，这两组排在全部工具上面
- 右下角托盘图标：单击打开主界面，右键菜单可以打开主界面或退出。关闭主窗口后默认继续在后台运行，剪贴板历史照常记录，已启动的隧道保持公开，直到从菜单「退出」；可在设置页关掉，关掉后关闭窗口即退出
- 呼出快捷键：默认 `Alt+Shift+Space`，在任何程序里按下即打开主窗口和搜索面板，窗口在最前面时再按一次隐藏。面板里输入名称或说明筛选工具，上下键选择，回车或单击打开，Esc 关闭。设置页点击快捷键后按下新的组合即可更换，需带 `Ctrl`、`Alt`、`Win` 之一或使用 `F1`–`F12`，也可以停用或恢复默认
- 工具快捷键：在设置页「新增」一行，录下组合键并选择工具，之后在任何程序里按下即打开该工具，该工具已在最前面时再按一次隐藏。可以有多条，彼此之间以及和呼出快捷键不能重复
- 自动复制：工具快捷键可以勾选「自动复制」，按下时先用 `Ctrl+Insert` 复制当前程序里选中的文字，再打开工具并填入（仅 JSON、Base64、时间戳和翻译）。JSON、Base64 和时间戳只填入文本；翻译填入后自动翻译。系统剪贴板会换成这段文字。没有选中内容时只打开工具。`Ctrl+Insert` 因此不能用作快捷键；以管理员身份运行的程序，普通权限的 DevBox 复制不到
- 同一时间只运行一个 DevBox，再次启动会唤起已经运行的窗口
- 深色 / 浅色主题，默认深色；也可以跟随 Windows 外观
- 设置页：从侧边栏「应用」打开，在其中选择深色、浅色或跟随系统，设置关闭窗口后是否保留右下角图标、呼出快捷键和工具快捷键，并配置翻译用的模型，再回到刚才的工具
- 主题保存在 MyGo 应用目录的 `config.json`，下次启动会沿用。Windows 上，`go run` 和安装后的程序使用 `%AppData%\DevBox\config.json`；`mygo dev` 使用 `%AppData%\DevBox Dev\config.json`
- 最近使用：打开过的工具出现在侧边栏，最近的在最上面，最多 5 个。还没有记录时不显示这一组
- 收藏：工具页的「收藏」把当前工具放进侧边栏「收藏工具」，再点一次取消。没有收藏时不显示这一组
- 设置和关于固定在侧边栏底部
- 最近使用、收藏、主题、呼出快捷键、工具快捷键、翻译、隧道、黄金和天气的选择一起写入 `config.json`
- 检查更新：关于页的「检查更新」打开 MyGo 的更新窗口。安装后的程序会在启动后检查 [GitHub Releases](https://github.com/B-ug/DevBox/releases)，有新版本时可以下载、安装并重新启动。`go run` 和 `mygo dev` 会说明当前是开发版本，不能自行更新
- JSON 工具
  - 格式化、压缩、去除转义、校验
  - 清空、复制当前内容
  - 单个编辑器，操作直接改写其中的文本，支持 JSON 语法高亮；失败时保留原文
- Base64 工具：标准与 URL Safe 编码、解码，结果写回同一个编辑器；换行和空格会被忽略，缺少填充符也可以解码
- 时间戳工具：秒与毫秒由用户选择，不按位数判断；与日期互转；当前时间每秒刷新；同时显示本地和 UTC
- PDF 工具：按 DPI 和质量缩小内嵌图片并重新编码为 JPEG，文字、矢量和注释保留；输出为 `原文件名_compressed.pdf`
- 翻译工具：原文和译文分开放。输入原文或更换目标语言后自动调用模型。模型在设置页配置
  - Base URL、API Key、模型名和 Prompt 在设置页修改，并写入本机 `config.json`。API Key 用密码框遮住
  - `{{target}}` 会替换成目标语言，原文作为用户消息发送
  - 接口是 OpenAI 兼容的 Chat Completions。默认地址 `https://api.openai.com/v1`，默认模型 `gpt-4o-mini`
- 黄金：查看现货报价和日收盘走势。重量可选克、盎司、千克，币种可选人民币、美元、欧元、英镑、日元、港币。走势按重量换算，币种保持美元。回看窗口为 1 个月、3 个月、6 个月、1 年、5 年
  - 重量、币种和回看窗口写入本机 `config.json`
  - 价格是参考价，来源 [xaus.com](https://xaus.com/api/)
- 天气：查看城市实况、气象预警、24 小时温度曲线（每 2 小时一个点）、7 天温度区间和生活指数，默认北京。预警默认只显示一行，点「详情」看全文和防御指南
  - 输入城市或区县名后回车，显示最匹配的一个；同名地点列在下面，单击切换。选中的城市写入本机 `config.json`
  - 页面打开时每 10 分钟刷新一次，也可以手动刷新
  - 天气图标来自 [Meteocons](https://meteocons.com)（MIT，许可证在 `internal/ui/icons/weather/LICENSE`）
  - 需要自己的 API Key：在 [晴川观象](https://meteo.weishenai.cn/#api-ai) 用邮箱注册后取得，填在设置页，只保存在本机
- 界面图标来自 [Lucide](https://lucide.dev)（ISC，许可证在 `internal/ui/icons/lucide/LICENSE`）
- 剪贴板：DevBox 运行期间记下系统剪贴板里新出现的文本、图像和文件路径。一次复制一条，最新用过的在最上面；相同内容不重复保留。单击选中一条并高亮，再单击取消，可以同时选中多条。双击一条写回系统剪贴板。搜索栏右侧的「复制」和「发送」作用于当前选中的记录：多条文本按换行拼成一条，多条文件路径合并成一次文件列表；多张图像或不同种类不能一起复制。发送在写回成功后最小化窗口。右键可以复制、发送或删除选中的记录。清空要再确认，且不清系统剪贴板里当前还能粘贴的那一份
  - 可搜索文本和路径。图像在有搜索词时不出现。离开这个工具后搜索词和选中一起清空
  - 最多 200 条。文本超过 8 MiB、图像超过 32 MiB 的不收。文件只记路径，不另存一份
  - 历史单独放在应用目录的 `clipboard.history`，用当前 Windows 用户加密，不写入 `config.json`。换电脑或重装系统后打不开，没有找回密码。带系统保密标记的内容（密码管理器常用）不进入历史

## 环境

- Go 1.27 或更高版本
- 不需要 Bun，也不需要 WebView Runtime

## 开发

```powershell
go test ./...          # 业务测试和无窗口界面测试
go run .               # 启动当前程序
go tool mygo dev       # 热重载开发
go tool mygo build     # 打包到 build/
```

这次构建的产物在 `build/windows-amd64/`：

- `DevBox.exe`
- 安装包 `*-setup-*.exe`

检查更新的签名密钥这样生成。把命令打印的公钥填进 `mygo.json` 的 `updates.publicKey`，私钥内容设为仓库 Secret `MYGO_UPDATER_PRIVATE_KEY`。私钥不要提交到仓库。

```powershell
go tool mygo keygen
```

推送与 `mygo.json` 版本一致的 `v*` 标签后，工作流会把安装包和签名更新上传到草稿 Release；发布该草稿后，已安装的程序才能看到这一版。

## 目录

| 路径 | 内容 |
| --- | --- |
| `main.go` | 程序入口 |
| `internal/app` | 启动和主窗口 |
| `internal/ui` | 界面布局，以及 JSON、Base64、时间戳、PDF、翻译、黄金、剪贴板、天气操作。图标在 `internal/ui/icons` |
| `internal/tools/json` | JSON 格式化、压缩、去转义和校验 |
| `internal/tools/base64` | Base64 标准与 URL Safe 编解码 |
| `internal/tools/datetime` | 时间戳与日期互转 |
| `internal/tools/pdf` | 缩小 PDF 内嵌图片并写回 |
| `internal/tools/translate` | 调用 OpenAI 兼容接口翻译文本 |
| `internal/tools/gold` | 现货金价与日收盘走势 |
| `internal/tools/clipboard` | 剪贴板历史：文本、图像和文件路径 |
| `internal/tools/weather` | 城市天气、气象预警和预报 |
| `internal/model` | 应用状态和工具列表 |
| `internal/config` | 读写 MyGo 应用目录里的 `config.json` |
| `mygo.json` | 应用名称、标识和版本 |
