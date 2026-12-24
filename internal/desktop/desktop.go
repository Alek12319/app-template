// Package desktop 提供桌面集成能力：开机自启（bindings 服务）、系统托盘与关闭到托盘，
// 全部基于 Wails v3 内置能力，不引入额外依赖。
//
// 托盘图标必须在 main 包里用 go:embed 嵌入（embed 不能引用上级目录），
// 再通过参数传给本包。单实例见 main.go 的 SingleInstance 选项，本包只提供
// 把窗口拉到前台的 ShowWindow。
package desktop

import (
	"encoding/json"
	"sync/atomic"

	"changeme/internal/config"
	"changeme/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// DesktopService 为前端提供桌面集成能力（通过 Wails bindings 暴露）：开机自启。
//
// 只有需要前端调用的方法才放在这个类型上（导出方法都会生成 bindings）；
// 托盘等纯 Go 侧的能力用包级函数实现（见 SetupSystemTray）。
type DesktopService struct {
	app   *application.App
	store store.Store
}

// quitting 标记“正在退出”。置位后关闭窗口不再被拦截，保证 app.Quit 能正常收尾。
var quitting atomic.Bool

// quit 真正退出应用：托盘菜单“退出”和前端菜单“退出”都走这里。
func quit(app *application.App) {
	if quitting.CompareAndSwap(false, true) {
		app.Quit()
	}
}

// New 创建桌面集成服务，并让系统中的开机自启注册状态与存储中的设置保持一致。
//
// 注册项指向当前可执行文件的路径：应用搬家后旧注册项会失效，
// 因此每次启动都按存储中的值重新注册一遍（以存储为准）。
func New(app *application.App, st store.Store) *DesktopService {
	if boolSetting(st, "launchAtLogin", false) {
		_ = app.Autostart.Enable()
	}
	return &DesktopService{app: app, store: st}
}

// LaunchAtLogin 返回系统中真实注册的开机自启状态（Windows 为注册表 Run 项）。
func (s *DesktopService) LaunchAtLogin() bool {
	enabled, err := s.app.Autostart.IsEnabled()
	return err == nil && enabled
}

// SetLaunchAtLogin 开启 / 关闭开机自启，并把结果写入持久化存储。
func (s *DesktopService) SetLaunchAtLogin(enabled bool) error {
	var err error
	if enabled {
		err = s.app.Autostart.Enable()
	} else {
		err = s.app.Autostart.Disable()
	}
	if err != nil {
		return err
	}
	return s.store.Put("settings", "launchAtLogin", enabled)
}

// Quit 真正退出应用（不受“关闭时最小化到托盘”影响），供前端菜单“退出”调用。
func (s *DesktopService) Quit() {
	quit(s.app)
}

// ShowWindow 把主窗口恢复到前台（托盘点开、第二次启动时调用）。
func ShowWindow(window *application.WebviewWindow) {
	if window == nil {
		return
	}
	window.Show()
	window.Restore()
	window.Focus()
}

// SetupSystemTray 创建托盘图标与菜单，并让主窗口的"关闭"按设置改为隐藏到托盘。
//
// 关闭到托盘的开关是持久化设置 settings/minimizeToTray（默认开启）；
// 从托盘菜单"退出"才会真正结束进程。
func SetupSystemTray(app *application.App, st store.Store, icon []byte, window *application.WebviewWindow) {
	menu := application.NewMenu()
	menu.Add("显示主窗口").OnClick(func(*application.Context) { ShowWindow(window) })
	menu.AddSeparator()
	menu.Add("退出").OnClick(func(*application.Context) { quit(app) })

	tray := app.SystemTray.New()
	tray.SetIcon(icon)
	tray.SetTooltip(config.AppName)
	tray.SetMenu(menu)
	tray.OnClick(func() { ShowWindow(window) })

	// 用户点关闭按钮：按设置改为隐藏到托盘，或直接退出。
	//
	// 必须用 RegisterHook 而不是 OnWindowEvent：Wails 内部真正关闭窗口的监听与
	// OnWindowEvent 的监听是并发执行的，在 OnWindowEvent 里 Cancel() 拦不住关闭；
	// 钩子是同步、按注册顺序执行，取消后后续监听不会再收到事件。
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if quitting.Load() {
			return
		}
		e.Cancel()
		if boolSetting(st, "minimizeToTray", true) {
			window.Hide()
			return
		}
		quit(app)
	})
}

// boolSetting 读取布尔型持久化设置，不存在或格式不对时返回默认值。
func boolSetting(st store.Store, key string, def bool) bool {
	raw, ok, err := st.Get("settings", key)
	if err != nil || !ok {
		return def
	}
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		return def
	}
	return v
}
