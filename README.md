# 虚拟 MFA 桌面端工具

一个基于 [Fyne](https://fyne.io/) 框架构建的虚拟 MFA（TOTP）桌面管理工具，支持跨平台运行（默认针对 Windows 做了字体与显示优化）。
使用 [pquerna/otp](https://github.com/pquerna/otp) 生成动态验证码。

## 功能特性

- **跨平台桌面支持**: 基于 Go 和 Fyne 框架，天然支持跨平台编译。
- **现代化卡片式界面**: 采用 Material Design 风格，蓝色渐变标题栏 + 白色圆角卡片 + 硬件加速阴影，简洁专业。
- **账号管理**:
  - **添加 / 编辑账号**: 可视化表单添加或就地修改名称与密钥（自动过滤非法字符、校验 Base32 字符集、长度与可解码性）。
  - **完整 OTP 参数支持**: 保留 otpauth 链接中的位数（6 / 8 位）、刷新周期（默认 30 秒）与哈希算法（SHA1 / SHA256 / SHA512），非标准参数的账号同样出码正确，卡片上会标注其参数。
  - **置顶与排序**: 卡片菜单支持置顶、上移、下移；置顶账号固定在列表顶部，已在边界时给出提示。
  - **删除账号**: 二次确认后移除。
  - **导入 / 导出**: 支持 otpauth:// 文本、JSON 账号数组、authenticator 二维码（图片或屏幕截图）、JSON 备份；导入按密钥去重，名称重复时自动追加序号。
- **动态颜色进度条**: 每张卡片的验证码生命周期进度条按各自周期独立变化（>60% 绿色, >20% 黄色, <20% 红色）。
- **实时刷新**: 实时同步系统时间并更新两步验证码（默认 30 秒为一个刷新周期）。
- **一键复制与提示**: 点击显示的验证码数字即可自动复制到系统剪贴板，并弹出 1200ms 后自动关闭的成功提示。剩余不超过 5 秒且周期更长时，改为复制下一周期的验证码，并提示即将刷新。
- **搜索过滤**: 支持顶部输入框实时模糊搜索过滤账号列表（不区分大小写，忽略首尾空格）。
- **线程安全**: 使用 `sync.RWMutex` 读写锁保护共享数据，账号增删走统一入口，窗口关闭时无 panic。
- **数据持久化**: 账号数据以明文 JSON 保存在程序同目录 `mfa.json`（权限 `0600`），便于备份迁移。写入走临时文件 + fsync + rename 原子替换，避免崩溃截断；落盘失败会回滚内存状态，界面与磁盘始终一致。
- **只读保护**: 数据文件无法读取时（格式损坏、编码异常等），启动前先把原文件留档为 `mfa.json.corrupt-<时间戳>`，并以只读模式运行，本次操作不会写盘。
- **系统托盘**: 托盘菜单可显示窗口或退出程序；关闭窗口即退出。
- **全局快捷键**: `Ctrl+Alt+M` 显示 / 隐藏主窗口。
- **关于**: 菜单「关于」显示版本号、构建号、作者 `lqyzc18` 和开源地址 https://github.com/lqyzc18/mfa_reader。
- **窗口记忆**: 记住上次的尺寸与位置。

## 项目结构

```text
mfa_reader/
├── main.go                  # 入口：Fyne 应用、数据仓库、主窗口
├── internal/
│   ├── cryptutil/           # 加密信封格式的解密（Windows DPAPI / 本地密钥 AES-GCM）
│   ├── hotkey/              # Ctrl+Alt+M 全局热键
│   ├── model/               # MFAAccount、密钥校验、置顶排序
│   ├── qrscan/              # 图片 / 屏幕截图二维码识别
│   ├── singleinstance/      # 单实例互斥：重复启动时唤起已有窗口
│   ├── storage/             # 明文 JSON 持久化、otpauth 导入导出
│   ├── theme/               # 主题、配色、图标
│   ├── ui/                  # 主界面、卡片、导入导出、托盘
│   └── winpos/              # Windows 窗口位置读写
├── FyneApp.toml
├── build_windows.bat
├── icon.png
└── README.md
```

## 运行与编译

### 1. 运行程序

确保您已经安装了 Go 环境（>= 1.25），在项目根目录下执行：

`go.mod` 中的语言版本是 `go 1.25.0`。`golang.org/x` 的更高版本要求 Go 1.26，这些依赖停在 Go 1.25 仍能编译的最新版。

```bash
go run main.go
```

*初次运行后，您可以直接点击界面右上角的"添加"按钮来录入您的 MFA 密钥。*

### 2. 编译为可执行文件

如果只需要一个简单的可执行文件用于日常使用：

```bash
go build -o mfa_reader.exe
```

### 3. 运行测试

```bash
go test ./...
```

## 打包发布 (Windows)

如果需要打包为带有图标且没有命令行黑窗口的正式 Windows GUI 应用程序，请按以下步骤操作：

1. **安装 Fyne 命令行工具**（与依赖的 Fyne v2.8.5 对齐，可在 Go 1.25 下安装）：
   ```bash
   go install fyne.io/fyne/v2/cmd/fyne@v2.8.5
   ```

2. **执行打包脚本**：
   ```cmd
   build_windows.bat
   ```
   或手动执行：
   ```powershell
   &"$HOME\go\bin\fyne.exe" package -os windows -icon icon.png
   ```

3. **打包结果**：
   执行完成后，您会在当前目录下看到生成的 `虚拟MFA.exe`（名称来自 `FyneApp.toml`），双击即可运行。

4. **关于中文字体**：
   程序启动时会自动检测 Windows 系统下的 `simhei.ttf` 或 `msyh.ttf` 以防止中文乱码。如果使用其他操作系统或缺少对应字体，请手动配置环境变量 `FYNE_FONT` 指向有效的 `.ttf` 中文字体文件路径。

5. **关于主题**：
   默认使用浅色主题（仅当 `FYNE_THEME` 环境变量未显式设置时生效）。如需切换深色主题，可手动设置 `FYNE_THEME=dark`；注意当前自定义卡片使用了固定浅色背景，深色模式下视觉可能与系统背景不一致。

## 数据存储

账号数据以 JSON 格式存储在程序可执行文件同目录下：

```
mfa.json
```

数据格式示例：

```json
[
	{
		"accountName": "Google",
		"secret": "JBSWY3DPEHPK3PXP",
		"pinned": true
	}
]
```

文件权限 `0600`。如需备份或迁移，直接复制该文件，或使用应用内「导出」。磁盘上为加密信封格式时，启动会自动解密并写回明文 JSON；文件带 UTF-8 BOM 也能正常读取。

## 技术亮点

- **参数化出码**: 每个账号按自己的位数、周期与算法出码（`totp.GenerateCodeCustom`），验证码按位数分组显示（`XXX XXX` / `XXXX XXXX`），卡片上标注非标准参数。
- **逐卡独立主题**: 每张卡片持有自己的 `MFATheme` 实例，进度条颜色随各自周期独立变化、互不影响；`SizeNameCardRadius`、`SizeNameButtonRadius`、`SizeNameDialogRadius` 统一管理全局圆角，`MFA_TEXT_SIZE` 环境变量可调整字体大小。
- **硬件加速阴影**: 卡片使用 `canvas.Shadow`（`DropShadow` 变体），通过 GPU 着色器渲染，性能优于传统软件阴影。
- **线程安全**: `sync/atomic` 管理窗口生命周期与提示序号，`sync.RWMutex` 保护 `accounts` / `cards` 切片；账号变更经统一加锁路径写入磁盘，落盘失败会回滚内存状态。
- **验证码更新**: `accountCard` 持有 `codeText` 缓存；进入新周期时由共享的 `codeGen` 生成并 `widget.Label.SetText` 局部刷新，避免整表 `Refresh`。`codeGen` 按「参数 + 周期序号」缓存 HMAC 计算结果，搜索重建时同周期内不再重复计算。
- **墙钟对齐刷新**: 刷新协程用自对齐 `time.Timer` 唤醒在整秒，而非从启动时刻起算的固定 `Ticker`，保证周期切换的瞬间就换码，倒计时不产生固定偏移。
- **密钥校验**: `NormalizeSecret()` 统一标准化密钥（大写、去分隔符与补齐符）；`ValidateSecret()` 校验字符集、最小长度与 Base32 可解码性，从源头避免保存出不了码的密钥。
- **输入验证**: 表单字段使用 `FormItem.Required` 标记必填，同名或同密钥的重复账号在写入前拦截。
- **错误可观测**: 存储层加载/解析失败、参数回落都会通过 `log.Printf` 输出日志，保存失败会在界面明确提示。
- **原子持久化**: `mfa.json` 采用临时文件 + fsync + rename 的原子写入，任何时刻磁盘上都是完整 JSON，崩溃不丢数据。

## 更新日志

### 关于信息 (2026-12-21)

- 菜单「关于」显示版本号（当前 2.9.0）、构建号、作者 `lqyzc18` 和开源地址 https://github.com/lqyzc18/mfa_reader
- 剩余不超过 5 秒、且周期更长时，复制下一组验证码，并提示即将刷新
- 搜索忽略首尾空格
- 屏幕截图导入只识别缩小后的图片
- Windows 打包生成 `虚拟MFA.exe`

### 依赖更新 (2026-12-21)

- 升级 `github.com/boombuler/barcode` 至 v1.2.0
- 语言版本保持 Go 1.25。`golang.org/x/image` v0.45.0、`golang.org/x/sys` v0.47.0、`golang.org/x/net` v0.58.0、`golang.org/x/text` v0.41.0 已是 Go 1.25 下的最新发布
- `go-i18n` v2.7.0 与 `srwiley/oksvg` v0.1.0 要求 Go 1.26，未升级

### v2.9 (2026-10-12)
- 🔐 完整支持 otpauth 参数：位数（6 / 8 位）、刷新周期与哈希算法（SHA1 / SHA256 / SHA512），非标准参数账号出码正确并在卡片上标注
- 🛡️ 密钥校验补充 Base32 可解码性检查，避免保存后无法出码
- 📥 导入按密钥去重，名称重复时自动追加序号
- 🧯 数据文件读取失败时先留档为 `mfa.json.corrupt-<时间戳>`，并以只读模式启动，原文件不会被覆盖
- 💾 落盘失败回滚内存状态，界面与磁盘保持一致；兼容带 UTF-8 BOM 的数据文件
- 🧭 历史数据中的非法 OTP 参数自动回落为标准默认值，不会导致整份文件读取失败
- 🚫 单实例运行：重复启动会唤起已有窗口，避免两个实例互相覆盖数据
- 🎨 每张卡片持有独立主题，进度条颜色按各自周期独立变化
- 🪟 关闭窗口直接退出程序，不再驻留托盘
- ⚡ 列表重建保留滚动位置；二维码识别支持放大重试，截图导入失败自动重试
- 🧹 清理无用依赖与死代码，新增 `.gitattributes` 统一 LF 行尾
- 🧪 单元测试扩充至 57 个用例

### v2.8 (2026-09-20)
- ✏️ 卡片菜单：编辑、置顶、上移、下移、删除
- 📥 导入 otpauth / JSON / 二维码图片 / 屏幕截图 / JSON 备份；导出 otpauth 或 JSON 备份
- 🪟 记住窗口尺寸与位置；系统托盘支持显示窗口与退出程序
- ⌨️ 全局快捷键 `Ctrl+Alt+M` 显示或隐藏窗口
- ⏱️ 倒计时对齐墙钟整秒，周期切换即时换码
- 🧹 TOTP 周期常量收敛为单一入口
- 📄 `mfa.json` 采用明文 JSON，磁盘上为加密信封格式时启动会自动解密并写回明文

### v2.7 (2026-09-20)
- ⏱️ 刷新改用自对齐 Timer 唤醒在墙钟整秒，倒计时与验证码切换保持同步
- 🧹 `totpPeriod` 常量 + `periodOf` / `progressRatio` 收敛散落在 4 个文件的 6 处 `30`；`appContext` 与 `liveRefresher` 各减一个字段
- 🧪 新增秒边界对齐与周期换算的单元测试；全量测试通过 `-race` 检测

### v2.6 (2026-09-20)
- 🔒 `mfa.json` 改为原子写入（临时文件 + fsync + rename），进程崩溃/断电不再截断密钥文件导致账号全丢
- 🐛 修复图标加载路径：优先查找可执行文件目录，兼容快捷方式/计划任务等 CWD 与程序目录不一致的启动方式
- 🧹 替换 Fyne 已废弃的 `container.NewMax` 为 `container.NewStack`
- ⚡ `NormalizeSecret` 单趟处理，包级 `strings.Replacer` 复用
- 📦 `icon.png` 从 2048×2048 (1.4MB) 压缩至 256×256 (92KB)，仓库与打包体积减少约 1.3MB
- 🧹 `coverage` 移出 git 跟踪；`FyneApp.toml` 版本同步至 2.6.0
- 🧪 新增原子保存覆盖写与图标路径查找的单元测试

### v2.5 (2026-09-02)
- 🧩 UI 拆分：`SetupMainWindow` 从 446 行降至 ~250 行，抽出 `accountCard` 组件、`liveRefresher` 与 `codeGen` 三个职责单一的单元
- ⚡ TOTP 生成按 `(密钥, 周期)` 缓存；搜索重建同周期内不再重复 HMAC 计算
- ⚡ 搜索框加 150ms 防抖，连续输入抖动期间只触发一次列表重建
- 🧹 `theme` 集中 0.6/0.2 阈值常量，新增 `RemainTextColor` 消除卡片中的 magic number
- 🧹 删除复制分支的 `--- ---` 死代码；修复添加账号后触发的重复渲染
- 🎨 `FYNE_THEME` 不再强制覆盖：未显式设置时给出 light 默认，尊重用户/系统主题偏好
- 🧪 新增 `codegen_test.go`（缓存命中、周期切换、错误密钥）与 `debouncer_test.go`（合并、取消、并发）

### v2.4 (2026-08-04)
- 🔒 修复添加账号时未加锁的并发竞态，账号增删统一经 `appContext` 加锁保存
- ⚡ TOTP 仅在 30 秒周期切换或列表重建时重新生成，进度条每秒更新，减少无效计算与整表刷新
- ✅ 密钥校验下沉到 `model.ValidateSecret`，搜索改为不区分大小写，删除后保留当前搜索条件
- 📁 `go run` 时数据文件回退到工作目录；`mfa.json` 写入权限改为 `0600`
- 🧹 移除 `lancet` 依赖，改用标准库；打包脚本改为自动查找 `fyne`
- ✨ 交互优化：轻量 Toast 替代复制弹窗、空状态提示、倒计时秒数、搜索清除、添加框校验失败不关闭、密钥密文输入、回车提交、重复账号检测、首屏立即出码

### v2.3 (2026-05-27)
- ⬆️ 升级 Fyne 框架至 v2.8.0，支持 Wayland、Accessibility、GPU Shader 等新特性
- 🎨 卡片新增 `canvas.Shadow` 硬件加速阴影（`DropShadow` 变体，GPU 着色器渲染）
- 📐 主题新增 `SizeNameCardRadius`、`SizeNameButtonRadius`、`SizeNameDialogRadius` 统一管理全局圆角
- 📋 表单字段使用 `FormItem.Required` 标记必填，提升交互体验

### v2.2 (2026-05-27)
- 🔒 修复 `accounts` 切片并发访问问题，使用 `sync.RWMutex` 保护读写操作
- ⚡ 优化定时器 goroutine 退出逻辑，避免窗口关闭后 `fyne.Do()` 阻塞
- ✅ 添加 Base32 字符集输入验证，防止无效密钥导致生成失败
- 📏 字体大小支持通过 `MFA_TEXT_SIZE` 环境变量自定义，适配不同 DPI 屏幕
- 🧪 添加单元测试，覆盖 model、storage、theme 核心逻辑

### v2.1 (2026-05-27)
- 🔒 修复 `updateItems` 并发竞态问题，使用 `sync.RWMutex` + 快照机制
- 📁 存储路径改为程序同目录下的 `mfa.json`，便于随程序备份迁移
- 🗑️ 移除脆弱的 CSV 兼容解析，统一使用 JSON 格式
- 🧹 提取 `NormalizeSecret()` 方法，消除密钥清理的重复代码
- 📝 存储层错误改为日志输出，便于排查问题
- 🏗️ 引入 `appContext` 结构体，优化函数参数传递

### v2.0 (2026-04-13)
- ✨ 全新现代化界面设计，Material Design 风格
- 🎨 蓝色渐变标题栏 + 圆角卡片布局
- 🔒 修复并发安全问题，窗口关闭时不再 panic
- ⚡ 优化复制提示响应速度 (1s → 800ms)
- 💄 统一配色方案，使用标准化主题变量

### v1.0 (2026-04-12)
- 初始版本发布
- 支持 MFA 账号添加/删除
- 实现 TOTP 验证码实时生成
- 基础搜索过滤功能

## 依赖库

直接依赖与 `go.mod` 一致，需要 Go 1.25。

- [fyne.io/fyne/v2](https://github.com/fyne-io/fyne) v2.8.5：跨平台 UI
- [github.com/pquerna/otp](https://github.com/pquerna/otp) v1.5.0：TOTP 验证码
- [github.com/boombuler/barcode](https://github.com/boombuler/barcode) v1.2.0：测试中生成二维码
- [github.com/makiuchi-d/gozxing](https://github.com/makiuchi-d/gozxing) v0.1.1：识别 otpauth 二维码
- [golang.org/x/image](https://pkg.go.dev/golang.org/x/image) v0.45.0、[golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) v0.47.0：Go 1.25 下可用的最新版
