// Package updater 封装 Wails 官方 Updater，为前端提供应用内自更新能力。
// 更新源在 internal/config 配置，两种都留空时跳过初始化。
package updater

import (
	"context"

	"changeme/internal/config"
	"github.com/wailsapp/wails/v3/pkg/application"
	wailsupdater "github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/endpoint"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

// UpdateInfo 检查更新的结果，供前端展示。
type UpdateInfo struct {
	Available      bool   `json:"available"`
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	ReleaseName    string `json:"releaseName"`
	Notes          string `json:"notes"`
	Size           int64  `json:"size"`
}

// UpdateService 为前端提供应用内自更新能力（通过 Wails bindings 暴露）。
//
// 基于官方 updater 包，支持两种更新源（见 internal/config，可只配其一）：
//   - UpdateManifestURL：拉取一个 JSON 更新清单（推荐，任意静态托管即可）
//   - UpdateRepo：GitHub Releases
//
// 支持检查、下载、校验与二进制替换；StartUpdate 会打开框架内置的更新窗口，
// 展示发布说明与下载进度，安装完成后由用户在窗口内点击重启应用。
type UpdateService struct {
	app *application.App
}

// New 创建更新服务并初始化 Updater（两种更新源都为空时跳过初始化）。
func New(app *application.App) (*UpdateService, error) {
	var providers []wailsupdater.Provider
	if config.UpdateManifestURL != "" {
		ep, err := endpoint.New(endpoint.Config{URL: config.UpdateManifestURL})
		if err != nil {
			return nil, err
		}
		providers = append(providers, ep)
	}
	if config.UpdateRepo != "" {
		gh, err := github.New(github.Config{Repository: config.UpdateRepo})
		if err != nil {
			return nil, err
		}
		providers = append(providers, gh)
	}
	if len(providers) > 0 {
		if err := app.Updater.Init(wailsupdater.Config{
			CurrentVersion: config.Version,
			Providers:      providers,
		}); err != nil {
			return nil, err
		}
	}
	return &UpdateService{app: app}, nil
}

// CurrentVersion 返回当前应用版本。
func (s *UpdateService) CurrentVersion() string {
	return config.Version
}

// UpdateEnabled 返回是否配置了更新源（未配置时前端应提示）。
func (s *UpdateService) UpdateEnabled() bool {
	return config.UpdateManifestURL != "" || config.UpdateRepo != ""
}

// CheckForUpdate 检查最新版本（只检查，不下载）。
// UpdateInfo.Available 为 false 表示已是最新。
func (s *UpdateService) CheckForUpdate() (*UpdateInfo, error) {
	release, err := s.app.Updater.Check(context.Background())
	if err != nil {
		return nil, err
	}
	info := &UpdateInfo{CurrentVersion: config.Version}
	if release != nil {
		info.Available = true
		info.LatestVersion = release.Version
		info.ReleaseName = release.Name
		info.Notes = release.Notes
		info.Size = release.Artifact.Size
	}
	return info, nil
}

// StartUpdate 检查并安装更新（阻塞直到下载与安装完成）。
//
// 会打开框架内置的更新窗口展示进度与发布说明；
// 安装完成后用户在窗口内点击"重新启动并应用"完成替换。
func (s *UpdateService) StartUpdate() error {
	return s.app.Updater.CheckAndInstall(context.Background())
}
