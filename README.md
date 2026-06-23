# go-wails-starter

基于 Wails v3 的跨平台桌面应用启动模板，含系统托盘、自动更新、开机自启等完整功能。

## 快速开始

```bash
# 开发模式（热重载）
wails3 dev

# 开发模式（指定端口）
wails3 dev -port 9245

# Task 方式
task dev
```

## 项目结构

```
├── main.go                          # 入口：加载配置 → 日志 → 启动
├── configs/config.yaml              # 默认配置（可被 XDG 路径覆盖）
├── scripts/build.sh                 # 构建脚本
├── build/                           # 平台构建资源、图标、安装器
│   └── config.yml                   # Wails 构建配置
├── internal/
│   ├── app/app.go                   # Wails 应用工厂（窗口、托盘、菜单、更新）
│   ├── config/config.go             # YAML 配置管理（XDG + 默认值合并）
│   ├── logger/logger.go             # zerolog 日志（轮转、slog 桥接）
│   ├── binding/                     # 前端绑定（门面层）
│   │   ├── binding.go               # 服务注册中心
│   │   ├── configservice.go         # 配置读写
│   │   └── updateservice.go         # 更新服务
│   ├── service/                     # 业务逻辑层
│   │   ├── configservice.go         # 配置 CRUD
│   │   └── updateservice.go         # 更新逻辑
│   └── updater/
│       └── provider.go              # 自定义 HTTP 更新源
└── frontend/                        # Vue 3 + Element Plus + Pinia
    ├── src/
    │   ├── views/
    │   │   ├── home/                # 首页
    │   │   ├── about/               # 关于页（版本信息 + 检查更新）
    │   │   ├── setting/             # 设置页（启动、更新、托盘）
    │   │   └── demo/                # 示例页
    │   ├── router/                  # 前端路由
    │   ├── store/                   # Pinia（主题、locale、用户）
    │   ├── hooks/                   # 自定义 hooks
    │   └── components/              # 通用组件
    └── bindings/                    # Wails 自动生成的 JS 绑定
```

## 配置

所有配置定义在 `configs/config.yaml`，缺失字段自动合并默认值，路径优先级：

1. `{exe_dir}/configs/config.yaml` — 可执行文件同目录
2. `{XDG_CONFIG_HOME}/go-wails-starter/config.yaml` — 用户目录
3. 硬编码默认值 — 容错兜底

```yaml
app:
  name: "go-wails-starter"
  version: "0.0.1"

window:
  title: "Window 1"
  background_colour: "#1B2636"

tray:
  close_behaviour: "minimize"   # "quit" | "minimize"
  tooltip: "go-wails-starter"

startup:
  enabled: 0

update:
  provider: ""                  # "github" | "custom" | "" (disabled)
  repository: ""                # GitHub: "myorg/myrepo"
  api_url: ""                   # Custom: "https://api.example.com/update"
  auto_check: 0                 # 0=off, 1=on (6h interval)
```

## 功能

### 系统托盘

`close_behaviour: "minimize"` 时关闭窗口自动隐藏到托盘，左键恢复，右键菜单可退出。

### 自动更新（Wails 内置 updater）

支持两种更新源，配置 `provider` 切换：

| Provider | 配置 | 说明 |
|----------|------|------|
| `github` | `repository: "myorg/myrepo"` | 读取 GitHub Releases API，自动匹配平台/架构 |
| `custom` | `api_url: "https://"` | 自定义 HTTP API，见[接口规范](#自定义更新-api) |

内置校验流程：下载 → SHA256 → 校验 → 安装 → 提示重启。可额外配 Ed25519 签名验证。

### 开机自启

`startup.enabled: 1` 使用 Wails 内置 `app.Autostart` 注册登录项：

| 平台 | 机制 |
|------|------|
| Windows | `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` |
| macOS 13+ | SMAppService.mainAppService |
| macOS 旧版 | LaunchAgent plist |
| Linux | XDG autostart `.desktop` |

设置页切换开关即刻生效，无需重启。

### 自定义更新 API

**Check 请求**：
```
GET {api_url}?version={current}&platform={os}&arch={arch}
```

**响应**（200 = 有新版本，204/304 = 已最新）：
```json
{
  "version": "1.0.1",
  "notes": "更新日志内容（支持 Markdown）",
  "publishedAt": "2025-01-01T00:00:00Z",
  "artifact": {
    "filename": "https://cdn.example.com/releases/1.0.1/app.zip"
  },
  "verification": {
    "digestAlgo": "sha256",
    "digest": "base64-of-sha256-hash"
  }
}
```

## 构建

```bash
# 当前平台
./scripts/build.sh --version 1.2.3

# 全平台发布包（zip + SHA256SUMS）
./scripts/build.sh --version 1.2.3 --release --platform all

# 指定平台
./scripts/build.sh --version 1.2.3 --release --platform windows/amd64,darwin/arm64

# 带 Ed25519 签名
./scripts/build.sh --version 1.2.3 --release --platform all --sign-key ~/.ssh/update_ed25519
```

### 发布产物结构

```
release/
├── go-wails-starter-v1.2.3-windows-amd64.zip   ← 单顶层目录
│   └── go-wails-starter-v1.2.3-windows-amd64/
│       ├── go-wails-starter.exe
│       ├── configs/config.yaml
│       └── *.dll
├── go-wails-starter-v1.2.3-darwin-amd64.zip
├── go-wails-starter-v1.2.3-darwin-arm64.zip
├── go-wails-starter-v1.2.3-linux-amd64.zip
├── go-wails-starter-v1.2.3-linux-arm64.zip
├── SHA256SUMS                              ← 所有平台 hash
└── *.sig                                   ← 签名文件（如有）
```

### GitHub Release 发布

1. 在 GitHub 创建 release，tag 为 `v1.2.3`
2. 上传所有 `release/*.zip` + `release/SHA256SUMS` 作为 assets
3. 配置 `provider: "github"` + `repository: "myorg/myrepo"`

GitHub provider 自动按 `{platform}/{arch}` 匹配对应 zip，并通过 SHA256SUMS 校验完整性。

### 生成 Ed25519 密钥

```bash
# 生成私钥
openssl genpkey -algorithm ed25519 -out update_ed25519.pem

# 提取公钥（硬编码到 app.go 的 publicKey 变量）
openssl pkey -in update_ed25519.pem -pubout -out update_ed25519.pub
```

在 `internal/app/app.go` 嵌入公钥：

```go
//go:embed update_ed25519.pub
var publicKey []byte

// setupUpdater 中：
cfg := updater.Config{
    PublicKey: publicKey,   // ← 加这行
    ...
}
```

## 技术栈

| 层 | 技术 |
|----|------|
| 框架 | Wails v3 |
| 后端 | Go 1.25, zerolog, lumberjack |
| 前端 | Vue 3, Element Plus, Pinia, Vue Router, vue-i18n |
| 包管理 | pnpm |
| 构建 | Task (Taskfile.yml), Bash |
| 更新 | Wails 内置 updater + GitHub/Custom Provider |
| 配置 | YAML + XDG 规范 |
