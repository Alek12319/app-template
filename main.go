package main

import (
	"embed"
	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"changeme/internal/config"
	"changeme/internal/desktop"
	"changeme/internal/greet"
	"changeme/internal/store"
	"changeme/internal/stream"
	"changeme/internal/updater"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.
//
//go:embed all:frontend/dist
var assets embed.FS

// appIcon 托盘图标：复用应用图标 build/appicon.png，替换该文件即可换图标。
// go:embed 不能引用包目录之外或上级的路径，所以只能放在 main 包里，再传给 internal/desktop。
//
//go:embed build/appicon.png
var appIcon []byte

func init() {
	// Register a custom event whose associated data type is string.
	// This is not required, but the binding generator will pick up registered events
	// and provide a strongly typed JS/TS API for them.
	application.RegisterEvent[string]("time")
}

// main 是应用入口：只负责"组装"——创建服务、注册到应用、创建窗口、挂接托盘——然后启动。
// 各功能的具体实现都在 internal/ 下对应的包里，不需要某个功能时删掉该目录和这里的注册行即可。
func main() {
	// 持久化存储：服务与桌面集成共用同一个 Store（数据目录 %AppData%\<应用名>\store）
	backend, err := store.NewDefaultStore(config.AppName)
	if err != nil {
		log.Fatal(err)
	}

	// 本地 WebSocket 推流服务（数据面，TLV 二进制帧）
	streamService, err := stream.NewService()
	if err != nil {
		log.Fatal(err)
	}

	// 主窗口：单实例回调与托盘都需要引用它，先声明
	var mainWindow *application.WebviewWindow

	// Create a new Wails application by providing the necessary options.
	// 'Assets' configures the asset server with the 'FS' variable pointing to the frontend files.
	// 'Services' is a list of Go struct instances. The frontend has access to the methods of these instances.
	// 'Mac' options tailor the application when running on macOS.
	app := application.New(application.Options{
		Name:        config.AppName,
		Description: "A demo of using raw HTML & CSS",
		Services: []application.Service{
			application.NewService(&greet.GreetService{}),
			application.NewService(store.NewService(backend)),
			application.NewService(streamService),
			application.NewService(stream.NewEventService(streamService.Hub())),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		// 单实例：重复启动时第二个进程把启动参数交给第一个进程后退出，
		// 第一个进程在回调里把窗口拉到前台
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: config.AppName + "-single-instance",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				desktop.ShowWindow(mainWindow)
			},
		},
	})

	// 应用内更新服务（更新源在 internal/config 配置，留空则不启用）
	updateService, err := updater.New(app)
	if err != nil {
		log.Fatal(err)
	}
	app.RegisterService(application.NewService(updateService))

	// 桌面集成：开机自启（bindings 服务）+ 系统托盘 + 关闭到托盘
	desktopService := desktop.New(app, backend)
	app.RegisterService(application.NewService(desktopService))

	// Create a new window with the necessary options.
	// 'Title' is the title of the window.
	// 'Mac' options tailor the window when running on macOS.
	// 'BackgroundColour' is the background colour of the window.
	// 'URL' is the URL that will be loaded into the webview.
	mainWindow = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Window 1",
		// Window sized to the golden ratio (1000 / 618 ≈ 1.618).
		Width:  1000,
		Height: 618,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(6, 7, 15),
		Frameless:        true,
		URL:              "/",
	})
	desktop.SetupSystemTray(app, backend, appIcon, mainWindow)

	// Create a goroutine that emits an event containing the current time every second.
	// The frontend can listen to this event and update the UI accordingly.
	go func() {
		for {
			now := time.Now().Format(time.RFC1123)
			app.Event.Emit("time", now)
			time.Sleep(time.Second)
		}
	}()

	// Run the application. This blocks until the application has been exited.
	err = app.Run()

	// If an error occurred while running the application, log it and exit.
	if err != nil {
		log.Fatal(err)
	}
}
