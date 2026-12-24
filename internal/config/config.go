// Package config 集中存放应用的身份信息与更新源配置（发版时改这里）。
package config

const (
	// AppName 应用名称：决定数据目录名（%AppData%\<应用名>）、单实例标识与托盘提示，
	// 并与 Taskfile.yml 的 APP_NAME、build/windows/info.json 等打包配置保持一致。
	AppName = "app-template"

	// Version 当前应用版本，与 build/windows/info.json 中的版本保持一致
	// （不带 v 前缀），用于"检查更新"时的版本比较。
	Version = "0.1.0"

	// UpdateManifestURL 更新清单地址（推荐）：一个静态 JSON 文件，放在任何
	// 用户能访问的地方即可（对象存储 / CDN / 自建 Nginx），不依赖 GitHub。
	// 留空则不启用该模式。清单格式与本地验证步骤见 doc/packaging.md。
	UpdateManifestURL = ""

	// UpdateRepo 备选更新源：GitHub 仓库（owner/repo），从 Releases 拉取。
	// 留空则不启用该模式；国内用户通常连不上 GitHub，优先用 UpdateManifestURL。
	UpdateRepo = ""
)
