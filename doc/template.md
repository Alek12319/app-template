# 模板使用指南

本仓库既是可直接运行的示例应用，也是可复用的项目模板。本文回答三个问题：**哪些文件要带走、依赖如何还原、如何快速创建自己的项目**。

## 一、文件分类：源码 / 配置 vs 工程产物

### 必须带走（源码与配置）

| 路径 | 说明 |
|---|---|
| `main.go`、`internal/` | Go 端源码（入口 + 各功能包） |
| `go.mod`、`go.sum` | Go 依赖声明（源码级，不是产物） |
| `frontend/src/`、`frontend/index.html`、`frontend/public/` | 前端源码 |
| `frontend/package.json`、`frontend/package-lock.json` | 前端依赖声明 |
| `frontend/tsconfig.json`、`frontend/vite.config.ts` | 前端工程配置 |
| `Taskfile.yml`、`build/` | wails3 构建 / 打包配置 |
| `doc/`、`scripts/` | 文档与脚本（脚手架、更新发布、本地更新服务器） |
| `.gitignore` | 忽略规则（保证产物不进仓库） |

### 不需要带走（工程产物，均可重新生成）

| 产物 | 重新生成方式 |
|---|---|
| `frontend/node_modules/` | `cd frontend && npm install` |
| `frontend/dist/` | `wails3 build`（或 `npm run build`） |
| `bin/`（可执行文件） | `wails3 build` |
| `frontend/bindings/` | `wails3 generate bindings`（dev / build 也会自动生成） |
| `.task/`（go-task 校验和缓存） | wails3 自动重建 |
| 根目录 `*.exe`（手动 `go build` 的残留） | 直接删除 |
| `build/android/gen`、`build/ios/xcode/gen` 等移动端生成目录 | wails3 自动重建（已在 .gitignore） |

**经验法则**：用 git 分发时，`.gitignore` 已经把产物全部排除，`git clone` 得到的就是干净模板；用文件夹拷贝时，参照上表删除产物，或直接用下面的脚本。

### 环境依赖（接收方需要安装的工具链）

| 工具 | 用途 |
|---|---|
| Go 1.26+ | 编译 Go 端 |
| Node.js（含 npm） | 前端构建 |
| wails3 CLI（`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`） | 开发 / 构建 / 生成 bindings |
| WebView2 Runtime | Windows 上运行（系统一般自带） |

项目自身的依赖只有两处声明：`go.mod`（wails v3、coder/websocket）和 `frontend/package.json`（vue、vue-router、ant-design-vue、@ant-design/icons-vue、@wailsio/runtime、markdown-it 及开发依赖），其余全部由工具还原。

## 二、一键创建新项目（推荐）

```powershell
# 在模板仓库根目录执行
./scripts/new-project.ps1 -Name my-tool
# 生成到模板同级目录 ../my-tool

# 也可指定 Go module 名和目标目录
./scripts/new-project.ps1 -Name my-tool -Module github.com/me/my-tool -Dest D:\Projects\my-tool
```

脚本自动完成五步：

1. **复制模板**：排除 node_modules / dist / bin / .task / bindings 等产物
2. **替换身份信息**：`changeme` → Go module 名；`app-template` → 应用名（覆盖 Go 源码、前端导入、构建配置、打包配置、文档），并重新生成安装包的 AppId GUID
3. **还原 Go 侧**：`go mod tidy` + 重新生成前端 bindings
4. **还原前端依赖**：`npm install`
5. **构建验证**：完整跑一遍 `wails3 build DEV=true`，通过才报成功

脚本支持 `-SkipInstall`、`-SkipBuild` 跳过对应步骤。脚本本身也会被复制进新项目并完成 token 替换，所以新项目还能继续派生下一个项目。

## 三、身份信息位置表（手动改名时逐项核对）

模板的身份信息只涉及两个 token，所有出现位置如下：

| token | 含义 | 出现位置 |
|---|---|---|
| `changeme` | Go module 名 | `go.mod`、所有 `import "changeme/..."`、前端 `bindings/changeme` 导入路径、`doc/` |
| `app-template` | 应用名 | `Taskfile.yml` 的 `APP_NAME`（决定二进制名）、`internal/config/config.go` 的 `AppName`（`main.go` 与数据目录 `%AppData%\<应用名>` 都用它）、`build/windows/inno/setup.iss`、`build/` 下各平台打包配置（windows 的 info.json / nsis / msix、darwin 与 ios 的 plist / storyboard、linux 的 desktop / fpm.yaml）、`doc/` |

另有零散两处：`frontend/index.html` 的 `<title>`、`frontend/package.json` 的 `name`。

另有两个占位需要留意：

- `build/windows/inno/setup.iss` 的 `AppId`：脚本会自动重新生成 GUID，无需手动改
- `build/windows/inno/license.txt`：安装包许可证里的 `<你的名字>` / `<Your Name>`，换成自己的名字或替换整份许可证（这一项脚本不会自动改）

改名后必须重新生成 bindings（导入路径含 module 名）：

```bash
wails3 generate bindings -clean=true -ts -i
```

## 四、验证新项目

```bash
go test ./...                          # 单元测试（目前只有帧编解码）
cd frontend && npx vue-tsc --noEmit   # 前端类型检查
wails3 dev                            # 启动开发模式
```
