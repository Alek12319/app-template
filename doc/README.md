# app-template 模板文档

基于 Wails3 + Vue3 的桌面小工具模板，内置设计系统、导航布局、路由、主题切换与本地持久化，可作为各类小工具的起点。

长期方向（能力开放给 AI、应用内对话等）与现有不足见 [roadmap.md](./roadmap.md)。供 AI 助手接手项目时阅读的说明见仓库根目录的 `AGENTS.md`。

## 技术栈

| 层 | 技术 |
|---|---|
| 桌面框架 | Wails3 (v3.0.0) + Go 1.26+ |
| 前端框架 | Vue 3（`<script setup>` + TypeScript） |
| 构建 | Vite 8 |
| 路由 | vue-router 4（内存路由） |
| 图标 | @ant-design/icons-vue（ant-design-vue 4） |
| 持久化 | Go 端 JSON 键值存储（见 [persistence.md](./persistence.md)） |
| 数据推流 | 本地 WebSocket + TLV 二进制帧（见 [stream.md](./stream.md)） |
| 安装包 | Inno Setup 6（简体中文向导 + 许可证页，见 [packaging.md](./packaging.md)） |
| 自动更新 | Wails 官方 Updater + JSON 更新清单（见 [packaging.md](./packaging.md)） |
| 桌面集成 | 系统托盘 / 单实例 / 开机自启（见 [desktop.md](./desktop.md)） |
| 内容热更新 | 远程网页控件 + 受控桥（见 [remote-page.md](./remote-page.md)） |

## 环境与依赖安装

需要先安装：

| 工具 | 用途 |
|---|---|
| Go 1.26 或更高 | 编译后端 |
| Node.js（含 npm） | 构建前端 |
| wails3 命令行工具 | 开发和构建，安装命令：`go install github.com/wailsapp/wails/v3/cmd/wails3@latest` |
| WebView2 运行时 | 在 Windows 上运行，系统一般自带 |

克隆或解压后不需要手动装依赖，两种方式任选其一：

- **自动（推荐）**：直接执行 `wails3 dev` 或 `wails3 build`，它会自动安装前端依赖、下载 Go 依赖并生成绑定，不需要手动执行 `npm install` 或 `go mod download`。
- **手动**：进入 `frontend/` 目录执行 `npm install`，然后在根目录执行 `go mod download`。注意必须在 `frontend/` 目录里执行 `npm install`，在根目录执行会出错。

## 常用命令

```bash
wails3 dev                 # 开发模式（热重载，自动生成 bindings）
wails3 build              # 生产构建，产物在 bin/ 下
wails3 package GOOS=windows   # 打安装包（默认 Inno Setup，见 packaging.md）
./scripts/publish-update.ps1 -Version x.y.z -Notes "..."   # 生成更新发布目录（清单 + 产物，见 packaging.md）
./scripts/serve-update.ps1     # 本地更新服务器（验证自动更新用）
wails3 generate bindings -clean=true -ts -i   # 手动重新生成前端 bindings
```

前端单独操作（在 `frontend/` 目录）：

```bash
npm install               # 安装前端依赖
npm run build:dev          # 类型检查 + 开发构建
npx vue-tsc --noEmit       # 仅类型检查
```

> 安装前端包时必须先进入 `frontend/` 目录再执行 `npm install <包名>`，在根目录执行会在根目录误建 package.json 并触发构建卡顿，详见 [troubleshooting.md](./troubleshooting.md)。

## 目录结构

```
app-template/
├── main.go                  # 应用入口：只做组装（注册服务、窗口、托盘、单实例）并启动
├── internal/                # Go 端实现，一个功能一个包，不需要的删掉目录 + main.go 中的注册行即可
│   ├── config/              # 应用名、版本号与更新源配置（发版时改这里）
│   ├── greet/               # Wails 服务示例
│   ├── store/               # 键值持久化：Store 接口 + JSONStore 实现 + 暴露给前端的服务（见 persistence.md）
│   ├── stream/              # WebSocket 推流：TLV 帧编解码 + WS Hub + 推流 / 事件服务（见 stream.md）
│   ├── updater/             # 应用内自更新服务（官方 Updater，见 packaging.md）
│   └── desktop/             # 桌面集成：托盘 / 关闭到托盘 / 开机自启（见 desktop.md）
├── frontend/
│   ├── bindings/            # wails3 自动生成的 TS 绑定（勿手改），路径与 Go 包一致：bindings/changeme/internal/<包>/
│   └── src/
│       ├── transport/        # 前后端通信模块：TLV 解析 / WS 客户端 / 事件总线（见 stream.md）
│       ├── assets/style.css # 设计系统：色板 + 语义化 Token + 暗色主题
│       ├── docs/             # Markdown 文档（放入即自动发布到文档中心）
│       ├── routers/         # 路由配置
│       ├── views/           # 页面（懒加载）
│       ├── components/      # 通用组件
│       └── composables/     # 组合式函数（主题、持久化）
├── build/                   # 各平台构建配置：windows 的 Inno/NSIS 脚本、info.json、Taskfile 等
├── scripts/                 # 脚手架脚本（一键创建新项目）、更新发布与本地验证脚本
└── doc/                     # 文档（template.md / persistence.md / stream.md / packaging.md / desktop.md / remote-page.md / troubleshooting.md）
```

## 设计系统

`frontend/src/assets/style.css` 分三层组织：

1. **基础色板**：`--gray-*`、`--blue-*` 等，对标 Tailwind 色阶（50 ~ 950）
2. **语义化 Token**：`--bg-*`、`--text-*`、`--border-*`、`--brand-*`、`--success/--warning/--danger`、`--shadow-*`
3. **暗色主题**：`[data-theme="dark"]` 覆盖语义化 Token

**组件只允许引用语义化 Token，不写死颜色**，这是暗色模式“免费”的前提。

主题切换：标题栏灯泡按钮，或 设置 → 外观 → 主题。实现见 `composables/useTheme.ts`（全局单例，启动即生效、localStorage 持久化、跟随系统偏好）。

## 内置组件

| 组件 | 说明 |
|---|---|
| `ToolBar` | 标题栏：VSCode 风格菜单栏（配置驱动）+ 主题切换 + 窗口控制 |
| `MenuBarItem` | 菜单项：下拉菜单、下划线动效、分隔线、禁用态 |
| `NavItems` | 侧边导航：子项展开、徽标、禁用、折叠为图标栏 |
| `PageContainer` | 页面基础容器：统一标题/描述 + 内容插槽 |
| `SettingCard` / `SettingRow` | 设置页卡片与设置行；卡片可开启 `collapsible` 折叠 |
| `ToggleSwitch` | 开关控件（v-model） |
| `controls/Button` | 按钮：default / primary / danger / ghost，sm / md |
| `controls/Tag` | 状态标签：info / success / warning / danger |
| `controls/TextInput` | 文本输入（可清空） |
| `controls/NumberInput` | 数字输入（步进按钮、min/max/step） |
| `controls/Checkbox` | 复选框（v-model，支持半选态 `indeterminate`） |
| `controls/RadioGroup` | 单选组（配置驱动 options） |
| `controls/Slider` | 滑块（拖拽 + 键盘方向键/Home/End） |
| `controls/Alert` | 行内横幅：留在内容区、不自动消失的提示，可带操作按钮 |
| `controls/Collapse` | 折叠面板：点击标题展开 / 收起 |
| `controls/DataTable` | 轻量表格：列配置、排序、行选中、固定表头、单元格插槽 |
| `controls/Drawer` | 侧边抽屉：右侧滑出，常用于行详情 / 编辑 |
| `controls/RemotePage` | 远程网页：加载服务器页面，网页经白名单桥调用本地能力（见 [remote-page.md](./remote-page.md)） |

控件使用约定：表单类基础控件一律使用 `controls/` 下的自建控件（与设计系统一致、暗色自动适配）；不引入 ant-design-vue 组件库，仅使用其图标。交互效果可在“控件演示”页验证。

### 全局反馈

操作结果用轻提示，需要用户阅读和处理的状态用行内横幅，危险操作前用确认对话框：

```ts
import { message } from '../composables/useMessage'
import { confirmDialog } from '../composables/useConfirm'

message.success('保存成功')
message.error('网络连接失败，请稍后重试', { duration: 5000 })   // 默认 3 秒自动关闭

const ok = await confirmDialog({ title: '删除项目', content: '确定删除吗？', okText: '删除', danger: true })
```

```vue
<Alert variant="warning" title="更新源未配置" closable>
    在 internal/config/config.go 中配置更新源。
    <template #actions><Button size="sm">去配置</Button></template>
</Alert>
```

`MessageHost` 与 `DialogHost` 已在 `App.vue` 挂载一次，页面中直接调用即可，无需再引入容器组件。

### 表格与抽屉

```vue
<DataTable v-model:selected="selected" :columns="columns" :data="rows" selectable @row-click="openDetail">
    <template #cell-status="{ value }"><Tag variant="success">{{ value }}</Tag></template>
</DataTable>

<Drawer v-model="open" title="任务详情">
    ...
    <template #footer><Button variant="primary">保存</Button></template>
</Drawer>
```

`DataTable` 只覆盖中小工具的常用场景（列配置、排序、行选中、固定表头、单元格插槽），不含虚拟滚动、树形表格、列拖拽；数据量上万行或需要这些功能时，再单独引入成熟的表格组件并桥接主题。

## 页面与路由

路由采用“布局 + 子路由”结构，页面均懒加载：

| 路由 | 页面 | 说明 |
|---|---|---|
| `/dashboard` | DashboardView | 仪表盘（占位） |
| `/icons` | IconBrowserView | 图标库：搜索 / 筛选 / 点击复制组件名 |
| `/controls` | ControlsView | 控件演示：内置基础控件总览，可交互试用 |
| `/stream` | StreamView | 推流演示：WS + TLV 二进制帧实时波形，TLV vs JSON 对照 |
| `/remote` | RemoteView | 远程页面：加载服务器网页，演示网页经白名单桥调用本地能力 |
| `/docs/:name` | DocsView | 文档中心：渲染 Markdown，目录 / 跳转 / 锚点 |
| `/projects/list` | ProjectListView | 项目列表（占位） |
| `/projects/archived` | ProjectArchivedView | 已归档（占位） |
| `/settings` | SettingsView | 设置页（设置项已接入持久化） |

**新增页面步骤**：

1. 在 `views/` 下建 `XxxView.vue`（用 `PageContainer` 包裹内容）
2. 在 `routers/router.ts` 的 `children` 中加一条路由
3. 在 `HomeView.vue` 的 `navItems` 中加一个导航项（`key` 与路由 `name` 一致）

## 文档中心

应用内置 Markdown 渲染，介绍、说明、帮助页直接写 md 即可：

1. 在 `frontend/src/docs/` 下新建 `.md` 文件（自动发现，无需注册路由）
2. 文件开头写 frontmatter：

```md
---
title: 我的文档
order: 3
---
```

3. 文档间跳转用普通链接 `[说明](./other.md)`，页内锚点用 `[标题](#标题)`，外链自动用系统浏览器打开

渲染基于 markdown-it（已禁用原始 HTML），样式在 `assets/markdown.css`，全部引用语义化 Token，暗色模式自动适配。示例见 `src/docs/` 下的两篇文档。

## 持久化

详见 [persistence.md](./persistence.md)。数据文件位于用户配置目录：Windows 下为 `%AppData%\app-template\store\*.json`。核心用法：

```ts
import { useStoredRef } from '../composables/useStoredRef'

const fontSize = useStoredRef('settings', 'fontSize', 14)
// fontSize.value 变化自动落盘；启动时自动恢复
```

## 模板化使用

本仓库可直接作为新项目的起点。一条命令创建自己的项目（自动排除工程产物、替换身份信息、还原依赖并构建验证）：

```powershell
./scripts/new-project.ps1 -Name my-tool
```

哪些文件要带走、哪些是产物、依赖如何还原、手动改名清单，见 [template.md](./template.md)。

## 常见问题

遇到 `wails3 dev` / `build` 卡住不动、前端依赖安装位置等问题，见 [troubleshooting.md](./troubleshooting.md)。

## 打包与更新

安装包制作、自动更新（JSON 更新清单模式 / GitHub Releases 模式）、本地走通更新链路的步骤与常见问题，见 [packaging.md](./packaging.md)。

## 桌面集成

系统托盘、关闭到托盘、单实例运行、开机自启的实现与扩展方式，见 [desktop.md](./desktop.md)。

## 远程页面（内容热更新）

在应用内显示来自服务器的网页，服务器更新后内容随之更新；网页可通过白名单桥调用少量本地能力，见 [remote-page.md](./remote-page.md)。
