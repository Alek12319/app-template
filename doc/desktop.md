# 桌面集成：托盘、单实例、开机自启

桌面小工具的三个"常规动作"模板都已接好，实现集中在 `internal/desktop/desktop.go`，在 `main.go` 中接入，全部基于 Wails v3 内置能力，不引入额外依赖。

## 一览

| 能力 | 实现方式 | 用户可见行为 |
|---|---|---|
| 系统托盘 | `app.SystemTray.New()` | 托盘图标 + 右键菜单（显示主窗口 / 退出）；左键单击显示主窗口 |
| 关闭到托盘 | 拦截主窗口 `WindowClosing` 事件 | 点关闭按钮只是隐藏窗口；从托盘菜单"退出"才真正结束 |
| 单实例 | `application.Options.SingleInstance` | 重复启动时第二个进程立即退出，并把已运行的窗口拉到前台 |
| 开机自启 | `app.Autostart`（Windows 写注册表 Run 项） | 设置页"开机自动启动"开关 |

## 系统托盘

```text
托盘图标（build/appicon.png）
  ├─ 左键单击        → 显示主窗口
  └─ 右键菜单
       ├─ 显示主窗口
       └─ 退出        → 真正结束进程
```

- 图标复用应用图标 `build/appicon.png`（`go:embed` 嵌入），换图标直接替换该文件
- 托盘菜单在 `internal/desktop/desktop.go` 的 `SetupSystemTray` 里用 `menu.Add("...").OnClick(...)` 追加即可，例如"检查更新""偏好设置"
- 悬停提示（tooltip）为应用名

### 关闭到托盘

主窗口注册了 `WindowClosing` 事件钩子：

```go
window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
    if quitting.Load() {
        return // 正在退出：放行
    }
    e.Cancel()  // 取消关闭
    if boolSetting(st, "minimizeToTray", true) {
        window.Hide()
        return
    }
    quit(app)   // 开关关闭：点关闭按钮就是退出
})
```

> 必须用 `RegisterHook`，不能用 `OnWindowEvent`：Wails v3.0.0 内部真正关闭窗口的监听与 `OnWindowEvent` 注册的监听是并发执行的，在后者里 `Cancel()` 拦不住关闭（表现为“关闭后直接退出”）。

开关是持久化设置 `settings/minimizeToTray`（默认开启），设置页"通用"卡片里的"关闭时最小化到托盘"。托盘菜单"退出"和前端菜单"退出"（`DesktopService.Quit()`）会先置 `quitting` 标记，钩子放行，进程正常结束。

> 默认开启意味着开发时点关闭按钮应用不会退出——这是预期行为。想让它关掉就在设置页关掉开关，或改 `boolSetting` 的默认值为 `false`。

## 单实例

```go
SingleInstance: &application.SingleInstanceOptions{
    UniqueID: config.AppName + "-single-instance",
    OnSecondInstanceLaunch: func(application.SecondInstanceData) { desktop.ShowWindow(mainWindow) },
},
```

- `UniqueID` 必须每个应用唯一，模板用应用名派生，脚手架改名时自动跟着变
- 第二个进程启动时发现已被占用，把命令行参数（`SecondInstanceData.Args`）交给第一个进程后退出——如果以后要支持"双击文件用本应用打开"，就在回调里处理这个 `Args`
- 当前回调只做"把窗口拉到前台"

## 开机自启

Wails v3 的 `AutostartManager` 跨平台封装了注册动作：Windows 写 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`，macOS 写 LaunchAgent，Linux 写 `~/.config/autostart/*.desktop`。

```go
app.Autostart.Enable()    // 注册（可重复调用，会覆盖）
app.Autostart.Disable()   // 取消注册
app.Autostart.IsEnabled() // 查询真实状态
```

模板的处理方式：

- **存储是唯一事实来源**：设置页开关对应持久化设置 `settings/launchAtLogin`
- 用户切换开关 → 前端调 `DesktopService.SetLaunchAtLogin(enabled)` → 写系统注册项 + 写存储
- 每次启动 → `syncLaunchAtLogin()` 读存储，为 `true` 就重新 `Enable()` 一次。这样应用搬家（安装目录变了）后注册项自动指向新路径，不会留下失效项

> 开发时（`wails3 dev`）打开这个开关会把**开发用的临时可执行文件路径**注册进系统，重启电脑后会启动一个可能已不存在的 exe。验证完记得关掉。

## 绑定接口

`DesktopService`（`internal/desktop/desktop.go`）暴露给前端：

| 方法 | 返回 | 说明 |
|---|---|---|
| `SetLaunchAtLogin(enabled)` | `Promise<void>` | 开启 / 关闭开机自启并写入存储 |
| `LaunchAtLogin()` | `Promise<boolean>` | 读取系统中的真实注册状态 |

托盘与单实例不经过前端；如果想从页面里"退出应用"或"隐藏到托盘"，在 `DesktopService` 上加方法调用 `app.Quit()` / `mainWindow.Hide()` 即可（bindings 会自动生成）。
