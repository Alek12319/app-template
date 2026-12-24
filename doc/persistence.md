# 数据持久层教程

本模板的持久化方案：**Go 端键值存储 + Wails bindings + 前端组合式函数**。本文讲清楚设计取舍、API 用法和后续扩展路径。

## 一、为什么这样设计

### 为什么放 Go 端而不是前端 localStorage？

| 对比项 | 前端 localStorage | Go 端存储 |
|---|---|---|
| 容量 | 5~10MB 上限 | 无实际限制 |
| 可靠性 | WebView 缓存可能被清理 | 落在用户配置目录，可控 |
| 数据备份/迁移 | 困难 | 就是普通文件，可直接拷贝 |
| 多窗口共享 | 无变更通知 | 天然单一数据源 |

分工原则：**数据归 Go，状态归 Vue**。前端保持响应式状态，通过 bindings 与 Go 存储同步。

### 为什么先用 JSON 文件而不是 SQLite？

设置类数据量小（几十个 key、几十 KB），JSON 全量序列化一次只需毫秒级；SQLite 引入 SQL 心智负担和 CGO 编译问题（`mattn/go-sqlite3` 需要 CGO，与 Wails 默认的 `CGO_ENABLED=0` 跨编译冲突）。

JSON 方案的两个关键工程细节已经处理：

- **原子写**：先写 `.tmp` 临时文件再 `rename`，写入中途崩溃不会损坏原文件
- **内存缓存**：每个 bucket 首次访问时从磁盘加载，之后读写都在内存，只有写操作触发落盘

## 二、架构

```
Vue 响应式状态（useStoredRef）
        │ 启动时 Get hydrate / 变更时 Put
        ▼
StoreService（Go，Wails bindings 暴露）
        │
        ▼
store.Store 接口
        │
        ▼
JSONStore 实现（每个 bucket 一个 JSON 文件）
        │
        ▼
<用户配置目录>/app-template/store/*.json
```

数据文件位置：Windows 下为 `%AppData%\app-template\store\settings.json`，人类可读、可直接手改。

## 三、Go 端 API

### store 包（`internal/store/store.go`）

```go
type Store interface {
    Get(bucket, key string) (json.RawMessage, bool, error) // 不存在返回 (nil, false, nil)
    Put(bucket, key string, value any) error
    Delete(bucket, key string) error
    Keys(bucket string) ([]string, error)                  // 按字典序
    Close() error
}
```

概念说明：

- **bucket**：命名空间，按业务域划分（如 `settings`、`recent-files`），对应一个 JSON 文件
- **key**：bucket 内的唯一标识
- **value**：任意可 JSON 序列化的数据（对象、数组、字符串、数字、布尔均可）

bucket 名只允许字母、数字、`-`、`_`，防止路径穿越。

### StoreService（`internal/store/service.go`）

通过 `application.NewService` 注册后，Wails 自动生成 TS 绑定。四个方法：`Get / Put / Delete / Keys`，与接口一一对应（`Get` 对前端返回解析后的 JSON 值，key 不存在时返回 `null`）。

> 修改服务方法后需重新生成绑定：`wails3 generate bindings -clean=true -ts -i`（`wails3 dev` / `build` 会自动执行）。

## 四、前端用法

### 推荐：useStoredRef（一行接入）

```ts
import { useStoredRef } from '../composables/useStoredRef'

const fontSize = useStoredRef('settings', 'fontSize', 14)   // Ref<number>
```

行为：

- 创建后异步加载已保存的值；加载完成前先显示默认值（无白屏）
- `.value` 变化（含对象/数组的深层变化）时自动写回
- 设置页的语言、字号、开关等选项均通过它接入持久化，可参考 `SettingsView.vue`

### 直接调用 bindings（一次性操作）

```ts
import { StoreService } from '../../bindings/changeme'

await StoreService.Put('recent-files', 'last-open', { path: 'D:/demo.txt', at: 1700000000 })
const list = await StoreService.Keys('recent-files')
await StoreService.Delete('recent-files', 'last-open')
```

### 与主题的关系

主题（浅色/深色）**特意保留在 localStorage** 而没有迁到 Go 存储：主题必须在首帧渲染前同步应用，否则会出现“闪白”，而 bindings 调用是异步的。这是有意的设计取舍。

## 五、扩展路径

### 何时需要换存储引擎

出现以下信号时，JSON 全量落盘开始不合适：

- 单个 bucket 超过数千个 key，或文件超过几 MB
- 高频写入（如每秒多次的日志、进度记录），全量写放大明显
- 需要按条件查询、索引

### 如何换：实现同一接口即可

以 [bbolt](https://github.com/etcd-io/bbolt)（纯 Go 嵌入式 KV，无 CGO）为例：

```go
// 伪代码示意
type BoltStore struct { db *bbolt.DB }

func (s *BoltStore) Get(bucket, key string) (json.RawMessage, bool, error) { /* ... */ }
func (s *BoltStore) Put(bucket, key string, value any) error                { /* ... */ }
// ... 实现其余方法
```

然后在 `main.go` 中把 `store.NewDefaultStore(config.AppName)` 换成 BoltStore 的构造函数（它创建的 `Store` 会同时传给 `store.NewService` 和 `desktop.New`）。**由于前端只依赖 bindings、bindings 只依赖 `StoreService`、`StoreService` 只依赖 `store.Store` 接口，替换实现时上层零改动。**

### 如需 SQLite

若出现真正的关联查询需求，选纯 Go 驱动 `modernc.org/sqlite`（免 CGO，保持交叉编译能力），同样封装为实现 `Store` 接口（或另建 `SQLStore` 并行使用）。

## 六、注意事项

- 存的是 JSON：函数、`undefined`、循环引用无法序列化，存取时注意数据形态
- 值类型由调用方约定：`Get` 返回 `any`，建议统一经 `useStoredRef` 使用以获得类型推断
- 每次 `Put` 同步落盘。若未来出现高频写入场景，可在 `useStoredRef` 侧加防抖，或直接迁移到 bbolt
