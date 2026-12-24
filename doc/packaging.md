# 打包与自动更新

本文讲清两件事：**怎么把应用打成安装包**，以及**应用如何检查并安装新版本**（以 Windows 平台为例）。

## 一、整体流程

一条链路，两半：

```
【发布侧】                                【应用侧】
wails3 package                          应用启动（知道自己版本 0.1.0）
  └─ 前端构建 + Go 编译                    └─ 用户点"检查更新"
  └─ ISCC 编译 Inno 脚本                       └─ GET 更新清单（update.json）
       └─ bin/<应用名>-setup.exe                    ├─ 有新版 → 显示版本号与说明
            └─ 发给新用户安装                          └─ 用户确认 → 下载 → 校验 → 替换 → 重启

wails3 build
  └─ bin/<应用名>.exe（裸二进制）
       └─ publish-update.ps1 生成 update.json
            └─ 上传到更新托管处（任何用户能访问的静态地址）
```

两个概念先分清：

- **安装包（Inno Setup）**：给新用户的"首次安装"方式，双击安装向导
- **自动更新（Updater）**：已安装应用内的"检查 → 下载 → 替换"能力

两者相互独立：自动更新替换的是安装目录里的可执行文件，不重跑安装向导。

## 二、打包（安装包）

模板支持两种安装器，默认 **Inno Setup**（现代向导、支持暗色模式），备选 NSIS（wails3 官方默认）。两者产物都是安装包 exe，与自动更新无关。

### 前置：安装 Inno Setup

```powershell
winget install JRSoftware.InnoSetup
```

装完确认（新开终端）：

```powershell
ISCC /?    # 输出帮助即 OK
```

> ISCC 不在 PATH 也没关系，打包任务会回退到默认安装位置 `C:\Program Files (x86)\Inno Setup 6\ISCC.exe`。

### 打包命令

```bash
wails3 package GOOS=windows                    # 默认 Inno Setup，machine 作用域（需管理员）
wails3 package GOOS=windows INSTALL_SCOPE=user   # user 作用域（装到用户目录，免管理员）
wails3 package GOOS=windows FORMAT=nsis          # 改用 NSIS 安装器
```

产物：`bin/<应用名>-setup.exe`（Inno）或 `bin/<应用名>-amd64-installer.exe`（NSIS）。安装脚本在 `build/windows/inno/setup.iss`，可自定义向导文案、快捷方式、安装后动作等。

### CGO 依赖的 DLL 怎么带上

如果项目用了 CGO 调用动态库（OCR、加密、硬件驱动等），约定很简单：

**把 DLL 放在项目根目录，其余全自动。**

- `wails3 dev`：进程工作目录就是项目根，Windows 搜索 DLL 时会命中当前目录，直接能跑
- `wails3 build`：构建任务自动把根目录的 `*.dll` 复制到 `bin/`（与 exe 同目录，这是 Windows 搜索 DLL 的第一优先级，唯一可靠位置）
- `wails3 package`：Inno 自动把根目录的 `*.dll` 与 exe 一起装到 `{app}`（没有 DLL 时自动跳过）

注意两个坑：

1. cgo 链接的 DLL 是**进程启动时加载**的——DLL 不在位，应用直接启动失败（弹系统错误），轮不到你的 Go 代码报错
2. 不要只放 `bin/`（会被重新构建覆盖冷落）或 `build/`（那是构建配置目录，不会进安装包）

如果库提供静态库版本（`.a` / `.lib`），也可以改为静态链接彻底消灭 DLL 依赖（`#cgo LDFLAGS: -l:libfoo.a`），代价是 exe 体积变大。

### 安装向导语言与许可证

安装向导已内置**简体中文**（`build/windows/inno/ChineseSimplified.isl`，随模板自带，无需额外安装语言包）。

安装向导第二页展示**许可证**（`build/windows/inno/license.txt`，默认内容为 MIT 中英双语）。派生新项目后记得把其中的 `<你的名字>` / `<Your Name>` 占位换成自己的名字，或整份替换成其它许可证文本。

### 发版前要改的地方

| 位置 | 内容 |
|---|---|
| `internal/config/config.go` 的 `Version` | 应用版本（不带 v 前缀），用于更新比较 |
| `Taskfile.yml` 的 `APP_VERSION` | 传给 Inno Setup 的版本号 |
| `build/windows/info.json` | exe 版本资源（与上面保持一致）+ 公司名、产品名等（替换掉模板占位 My Company / My Product） |
| `build/windows/inno/setup.iss` 的 `AppId` | 卸载注册表唯一标识，**派生新项目后重新生成**（PowerShell：`[guid]::NewGuid()`） |
| `build/windows/inno/license.txt` | 安装向导展示的许可证，替换掉模板占位 `<你的名字>` |

## 三、自动更新

Wails v3 内置了官方 Updater（`pkg/updater`）——它**不是独立工具，而是编译进应用里的一个库**，负责检查、下载、进度、校验、二进制替换和内置更新窗口 UI。本模板已接入（`internal/updater/updater.go`），**只需在 `internal/config/config.go` 配置更新源**。

### 它是怎么工作的

```text
用户点"检查更新"
  └─ GET 更新清单（自动带上 ?platform=windows&arch=amd64&version=0.1.0）
       └─ 清单版本号 > 当前版本号？
            ├─ 否 → "已是最新版本"（清单不存在 / 404 也按此处理）
            └─ 是 → 按 platform/arch 挑出产物，显示版本号与发布说明

用户点"更新到 x.y.z"
  └─ 打开内置更新窗口：下载产物 → 校验 SHA-256 → 替换 exe → 重启
```

替换那一步由框架的隐藏 helper 进程完成（运行中的 exe 无法覆盖自己），对用户表现为"应用重启后变成新版本"。

### 两种更新源（`internal/config/config.go`）

| 模式 | 配置项 | 适合场景 |
|---|---|---|
| **更新清单（推荐）** | `UpdateManifestURL`：一个 JSON 文件的 URL | 任何用户能访问的静态托管：对象存储、CDN、NAS、内网文件服务；国内可用 |
| GitHub Releases | `UpdateRepo`：`owner/repo` | 用户能访问 GitHub；版本与资产直接读 Release |

两者可只配其一（也可同时配，框架逐个查询）。都留空则不启用自动更新，设置页显示"未配置更新源"。

### 更新清单格式

```json
{
  "schemaVersion": 1,
  "version": "0.2.0",
  "name": "app-template 0.2.0",
  "notes": "更新说明，展示在设置页和更新窗口",
  "publishedAt": "2026-12-24T00:00:00+08:00",
  "artifacts": [
    {
      "platform": "windows",
      "arch": "amd64",
      "url": "app-template-windows-amd64.exe",
      "filename": "app-template-windows-amd64.exe",
      "size": 20622848,
      "digestAlgo": "sha256",
      "digest": "<SHA-256 哈希的 base64>"
    }
  ]
}
```

| 字段 | 说明 |
|---|---|
| `version` | 最新版本号（semver，可带 v 前缀），与 `internal/config/config.go` 的 `Version` 比较 |
| `name` / `notes` | 标题与发布说明 |
| `artifacts[]` | 每个平台一条；`platform` / `arch` 用 Go 的 GOOS / GOARCH 命名（也接受 `win64`、`x64` 等别名） |
| `url` | 产物下载地址；相对路径按清单地址解析（产物与清单放同一目录最省事） |
| `size` | 可选；填了可在下载前显示总大小 |
| `digestAlgo` + `digest` | 可选但强烈建议：`sha256` 哈希的 **base64**（不是 hex），下载后校验，防止文件损坏或被篡改 |

要点：**产物必须是 `wails3 build` 的裸二进制，不是安装包**。安装包只负责首次安装；自动更新是直接替换安装目录里的 exe。一般不需要手写清单，用 `scripts/publish-update.ps1` 生成（见下）。

### 本地验证（约 10 分钟，走通整条链路）

目标：安装 0.1.0 → 用本地服务器发布 0.2.0 → 在应用里把 0.1.0 更新到 0.2.0。

**1. 准备"旧版本"应用**

`internal/config/config.go` 填上本地清单地址（之后构建的 0.1.0 会记住它）：

```go
Version           = "0.1.0"
UpdateManifestURL = "http://127.0.0.1:8765/update.json"
```

打包、安装并运行：

```powershell
wails3 package GOOS=windows INSTALL_SCOPE=user
# 到 bin\ 双击 app-template-setup.exe 安装，然后运行应用
```

此时设置页"关于"应显示版本 `0.1.0`，"检查更新"按钮可用。

**2. 构建"新版本" 0.2.0**

三处版本号同步改为 `0.2.0`（`internal/config/config.go` 的 `Version`、`Taskfile.yml` 的 `APP_VERSION`、`build/windows/info.json`），然后：

```powershell
wails3 build
# 生成 update-dist\：裸二进制 + 清单（自动计算 SHA-256）
.\scripts\publish-update.ps1 -Version 0.2.0 -Notes "新增托盘与自动更新"
```

**3. 起本地更新服务器**

```powershell
.\scripts\serve-update.ps1
# 更新清单地址：http://127.0.0.1:8765/update.json
```

**4. 在运行中的 0.1.0 应用里检查更新**

设置页 → 检查更新 → 应显示"更新到 0.2.0"及发布说明 → 点击 → 内置更新窗口下载、校验、安装 → "重新启动并应用" → 重启后设置页显示 `0.2.0`。

服务器窗口里应看到两行请求日志：`200 update.json` 和 `200 app-template-windows-amd64.exe`。

**5. 收尾**

- `Ctrl+C` 停掉服务器；`update-dist\` 可删除（已在 .gitignore 中）
- 把 `internal/config/config.go` 的 `UpdateManifestURL` 改成正式托管地址（或留空）

### 正式发版流程

1. 改三处版本号 → `wails3 build` → `.\scripts\publish-update.ps1 -Version x.y.z -Notes "..."`
2. 把 `update-dist\` 整个目录上传到托管处，保证清单地址与 `internal/config/config.go` 的 `UpdateManifestURL` 一致
3. 需要给新用户安装包时再 `wails3 package`，安装包同样可放在该托管处供下载

托管处只有一个要求：用户能通过 HTTP(S) 访问到清单和产物。对象存储（OSS / COS / S3）、CDN、GitHub Pages、自己的 Nginx 都可以。

### 应用内行为

设置页"关于"卡片：

- 显示当前版本（来自 `internal/config/config.go`，不再硬编码）
- 点"检查更新"：拉取更新清单 → 有新版则显示版本号与发布说明 → 点"更新到 x.y.z"打开框架内置更新窗口（下载进度、校验、安装），完成后在窗口内点击"重新启动并应用"

### 安全

- 清单里填 `digest` 后，产物下载完成会校验 SHA-256，不匹配则拒绝安装（`publish-update.ps1` 默认已填）
- 需要更强的防篡改保证时，可启用签名校验：生成 Ed25519 密钥对，公钥配置进 `updater.Config.PublicKey`，清单的 `signatureAlgo` / `signature` 字段填入签名——防止托管处被攻破后推送伪造产物。详见官方文档 updater 章节

## 四、常见问题

| 症状 | 处理 |
|---|---|
| 打包报找不到 ISCC | Inno Setup 未安装（见上文），或非默认安装路径且未加 PATH |
| 卸载时和别的应用冲突 | `setup.iss` 的 `AppId` 未重新生成，两个应用共用了同一个 GUID |
| 检查更新总提示"已是最新"，但清单明明写了新版本 | ① 清单 `version` 不比应用当前版本新；② 清单地址返回 404（路径写错）——框架把 404 当作"暂无更新"而不报错，看服务器日志确认 |
| 检查失败：decode manifest | 清单地址返回的不是 JSON（写错路径指向了 HTML 页面），或文件带 BOM / 非 UTF-8；用浏览器直接打开清单地址核对 |
| 检查失败：has no artifact for windows/amd64 | 清单 `artifacts` 里没有匹配 `platform: windows` + `arch: amd64` 的条目 |
| 检查失败：connection refused | 本地服务器没启动，或端口与 `UpdateManifestURL` 不一致 |
| 下载后提示校验失败 | 上传的产物与清单 `digest` 不对应——产物被重新打包过但清单没重新生成；重跑 `publish-update.ps1` 并整体重新上传 |
| 更新后版本没变 | 替换的是安装目录里的 exe；如果验证时直接运行的是 `bin\` 下的 exe，请确认它没有被后续 `wails3 build` 覆盖回旧版本 |
| GitHub 模式检查更新 404 | `UpdateRepo` 必须是 `owner/repo` 格式且仓库存在 Release |
| GitHub 模式检查更新 403（限流） | 公开仓库频繁检查会触发 GitHub API 限流，配一个 PAT 可提额 |
| 版本号不生效 | `internal/config/config.go`、`Taskfile.yml` 的 `APP_VERSION`、`info.json` 三处都要改，改完重新构建 |
