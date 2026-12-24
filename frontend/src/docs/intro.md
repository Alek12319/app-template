---
title: 快速上手
order: 1
---

# 欢迎使用 app-template

这是一个基于 **Wails3 + Vue 3** 的桌面小工具模板，内置设计系统、路由导航、主题切换、本地持久化、前后端通信与基础控件库，包含打包与自动更新，开机自启，系统托盘，单实例运行可作为各类小工具的起点，远程页面（内容热更新）。

- 开发期：路由 + 导航、设计系统与主题、基础控件库、文档中心、一键脚手架派生新项目
- 运行期：持久化、TLV 推流 + 事件总线、远程页面（内容热更新）、托盘 / 单实例 / 开机自启
- 发布期：Inno Setup 中文安装包、应用内自动更新（JSON 清单模式，不依赖 GitHub）

## 内置能力一览

| 页面 | 能力 |
|---|---|
| 仪表盘 | 页面骨架示例（PageContainer） |
| 图标库 | 搜索 ant-design-vue 全部图标，点击复制组件名 |
| 文档中心 | 就是本页，编写 Markdown 即可发布 |
| 控件演示 | 内置基础控件总览，可交互试用（含表格、抽屉、反馈提示） |
| 推流演示 | WebSocket + TLV 二进制帧实时波形，含 JSON 性能对照与事件总线演示 |
| 远程页面 | 从服务器加载网页，内容随服务器更新；网页可经白名单桥调用少量本地能力 |
| 设置 | 所有设置项通过 Go 端持久化，重启不丢失 |

横切能力：语义化色板 Token（暗色模式自动适配）、VSCode 风格标题栏菜单、可折叠侧边导航、全局主题切换（标题栏灯泡按钮）。

## 数据持久化：一行代码

```ts
import { useStoredRef } from '../composables/useStoredRef'

// 启动时自动恢复，值变化自动落盘（Go 端，重启不丢失）
const fontSize = useStoredRef('settings', 'fontSize', 14)
```

数据保存在用户配置目录的 JSON 文件中（Windows：`%AppData%\app-template\store\`），人类可读、可直接手改。

## 前后端通信

- **请求-响应**（小数据）：直接调用 bindings 生成的方法，如 `StoreService.Get(...)`
- **事件总线**（后端主动通知 / 小信令）：一行监听，组件卸载时取消

```ts
import { onEvent } from '../transport'

const off = await onEvent('app', '*', (payload, event) => console.log(event, payload))
// 组件卸载时：off()
```

- **二进制推流**（大数据、高频）：Go 端通过 WebSocket 推送 TLV 帧，前端零拷贝解析，详见“推流演示”页

## 基础控件

表单类基础控件一律使用 `components/controls/` 下的自建控件（风格统一、暗色自动适配）：

`Button` `TextInput` `NumberInput` `Checkbox` `RadioGroup` `Slider` `Tag` `ToggleSwitch`，以及展示类控件 `Alert`（行内横幅）`Collapse`（折叠面板）`DataTable`（轻量表格）`Drawer`（侧边抽屉）。

```vue
<Slider v-model="fontSize" :min="12" :max="20" />
<Button variant="primary">保存</Button>
```

操作反馈用全局轻提示与确认对话框，不需要在页面里放任何容器：

```ts
import { message } from '../composables/useMessage'
import { confirmDialog } from '../composables/useConfirm'

message.success('保存成功')
const ok = await confirmDialog({ title: '删除项目', content: '确定删除吗？', danger: true })
```

## 作为模板创建新项目

```powershell
./scripts/new-project.ps1 -Name my-tool
```

自动完成：复制模板（排除工程产物）→ 替换应用名与 Go module 名 → 还原依赖 → 构建验证。详见仓库 `doc/template.md`。

## 打包与自动更新

```bash
wails3 package GOOS=windows    # 打安装包（Inno Setup：简体中文向导 + 许可证页）
./scripts/publish-update.ps1 -Version x.y.z -Notes "..."   # 生成更新发布目录（清单 + 产物）
```

安装包只负责首次安装；**应用内自动更新**是另一条独立链路：设置页“关于”卡片可检查并安装更新。更新源在 `internal/config/config.go` 配置，支持两种模式：

- `UpdateManifestURL`（推荐）：一个 JSON 更新清单，放在任何用户能访问的静态托管处即可，不依赖 GitHub
- `UpdateRepo`：GitHub Releases

两者都留空则不启用（设置页显示“未配置更新源”）。想亲眼验证整条链路，仓库自带本地更新服务器：`./scripts/serve-update.ps1`，步骤见 `doc/packaging.md` 的“本地验证”。

## 桌面集成

模板已内置：

- **系统托盘**：点关闭按钮只是隐藏到托盘，右键托盘图标可“显示主窗口 / 退出”（设置页可关闭此行为）
- **单实例**：重复启动时不会开出第二个窗口，而是把已运行的窗口拉到前台
- **开机自启**：设置页“通用”里的开关，真实写入系统启动项

实现与扩展方式见 `doc/desktop.md`。

## 远程页面（内容热更新）

帮助文档、公告、说明页这类内容，不需要每次改文案都发版。用 `RemotePage` 控件显示一个来自服务器的网页：

```vue
<RemotePage url="https://你的服务器/help/index.html" height="100%" />
```

服务器更新网页后，用户下次打开就是新内容。网页自身具备完整的浏览器能力（请求服务器、上传、WebSocket）；需要读写本地设置、打开外链、选择文件时，网页引入 `remote-bridge.js`，通过 `window.wails.call(...)` 调用，应用只放行白名单内的方法。详见 `doc/remote-page.md`。

## 如何新增一篇文档

1. 在 `frontend/src/docs/` 目录下新建一个 `.md` 文件
2. 在文件开头写 frontmatter：

```md
---
title: 我的文档
order: 3
---

# 正文标题

内容支持完整的 Markdown 语法……
```

3. 保存即可，文档会自动出现在左侧目录中（按 `order` 排序），无需注册路由或修改任何代码

## 文档之间如何跳转

使用普通的 Markdown 链接指向另一个 md 文件即可，例如：

[查看 Markdown 渲染示例](./markdown-guide.md)

点击后会在应用内直接切换文档，不会打开外部窗口。

## 更多资料

- 仓库 `doc/` 目录：持久化、推流协议、模板使用指南、打包与自动更新、常见问题排查
- Wails3 官方文档（外部链接，点击会用系统浏览器打开）：[https://v3alpha.wails.io](https://v3alpha.wails.io)
