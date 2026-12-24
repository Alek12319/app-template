# 远程页面：内容热更新

很多内容（帮助文档、公告、使用说明、运营页面）希望**不发版就能更新**。模板的做法是提供一个基础控件 `RemotePage`：在应用里显示一个来自服务器的网页，服务器改了内容，所有用户下次打开就是新的。

应用外壳（导航、设置页、原生能力）仍然是编译进去的；热更新的只是这个控件里的内容。

## 一、用法

```vue
<script setup lang="ts">
import RemotePage from '../components/controls/RemotePage.vue'
</script>

<template>
    <RemotePage url="https://你的服务器/help/index.html" height="100%" />
</template>
```

| 属性 | 默认 | 说明 |
|---|---|---|
| `url` | 必填 | 网页地址，`http` / `https`；也支持相对地址（用于随应用打包的本地页面） |
| `allowedOrigins` | `[]` | 额外信任的来源（`协议://域名:端口`）；默认只信任 `url` 自身的来源 |
| `allowedMethods` | 全部 5 个 | 开放给网页的本地方法，见第三节 |
| `height` | `640px` | 容器高度 |
| `loadTimeout` | `15000` | 加载超过该毫秒数后显示"加载时间较长"提示与重新加载按钮 |

事件：`@loaded` 网页加载完成。方法：通过模板引用调用 `reload()` 可重新加载。

进入页面时组件会重新挂载，自然拉到最新内容；需要手动刷新时调 `reload()`。

## 二、网页自身的能力

网页运行在 `iframe` 里，就是一个完整的浏览器页面，以下能力**原生可用**，与本控件无关：

- `fetch` / `XMLHttpRequest` 向服务器请求、上传文件（与服务器同源时无需 CORS）
- WebSocket、SSE 实时推送
- 任意前端框架、图表、表单

它**不能**直接访问应用窗口和 Wails bindings——这是浏览器跨域隔离的结果，也是合理的：远程网页不应该拥有任意原生能力。

## 三、调用本地能力：受控桥

需要用到本地后端时，网页引入 `frontend/public/remote-bridge.js`（部署时和网页一起放到服务器），通过 `window.wails.call(method, args)` 调用：

```html
<script src="remote-bridge.js"></script>
<script>
    const version = await window.wails.call('app.getVersion')
    const lang = await window.wails.call('store.get', { bucket: 'settings', key: 'language' })
    await window.wails.call('store.put', { bucket: 'settings', key: 'language', value: 'zh-CN' })
    await window.wails.call('app.openExternal', { url: 'https://example.com' })
    // 第三个参数为超时毫秒数（默认 30000）；需要等用户操作的调用传 0 表示一直等待
    const path = await window.wails.call('dialog.pickFile', undefined, 0)   // 用户取消时返回 ''
</script>
```

### 开放的方法（白名单）

| 方法 | 参数 | 返回 | 对应的本地能力 |
|---|---|---|---|
| `store.get` | `bucket`, `key` | 存储的值 | `StoreService.Get` |
| `store.put` | `bucket`, `key`, `value` | — | `StoreService.Put` |
| `app.getVersion` | — | 版本号字符串 | `UpdateService.CurrentVersion` |
| `app.openExternal` | `url`（仅 http / https） | — | 用系统浏览器打开 |
| `dialog.pickFile` | — | 所选文件路径 | 系统文件选择框 |

传入的 `allowedMethods` 只能从这个集合里缩小范围；网页请求了未开放的方法，会收到"应用未开放该方法"的错误。

### 工作方式

```text
网页 (iframe)                              RemotePage (应用)                     本地后端
window.wails.call('store.get', args)
  └─ parent.postMessage({source, id, method, args})
                                         ① event.source 必须是我们的 iframe
                                         ② event.origin 必须在允许列表
                                         ③ method 必须在白名单
                                         ④ 执行 handler ─────────────────▶ StoreService.Get()
                                         ◀─ postMessage({id, ok, data})
  ◀─ 按 id 找到等待中的 Promise，resolve(data)
```

### 新增一个方法

1. 在 `RemotePage.vue` 的 `METHOD_HANDLERS` 里加一项，参数用 `expectString(args, 'xxx')` 做校验
2. 把方法名加进 `allowedMethods` 的默认数组
3. 在网页里 `window.wails.call('新方法名', {...})`

保持集合小而明确：每个方法都是你愿意让远程网页代用户执行的动作。

## 四、安全要点

- **只信任自己的域名**：来源校验默认只放行 `url` 自身的来源；网页换了域名必须同步改 `allowedOrigins`
- **方法白名单**：永远不提供"调用任意 bindings"的通用方法；网页只能调上面列出的几个
- **参数校验**：`app.openExternal` 只放行 http / https 链接；`store.*` 要求非空字符串参数
- **本地页面隔离**：当 `url` 与应用同源（如模板自带的演示页）时，iframe 会去掉 `allow-same-origin`，在不透明来源里运行——即使这类页面被篡改，也摸不到应用窗口、无法绕过白名单
- 网页向应用 `postMessage` 时目标来源是 `*`（网页不知道应用的来源），安全由应用一侧的来源校验保证；应用回传结果时目标来源是网页的实际来源，不会被别的窗口截获
- 正式环境网页地址必须是 **https**，服务器按生产资产保护

## 五、演示

模板自带一个模拟"服务器网页"的演示页 `frontend/public/remote-demo/index.html`：应用内"远程页面"页面加载它，可以试读取版本、读写设置页的语言、打开浏览器、选择文件。把 `remote-demo/index.html` 和 `remote-bridge.js` 一起复制到任意静态服务器，把 `url` 换成服务器地址，就是一个真实的远程页面。

## 六、常见问题

| 现象 | 原因与处理 |
|---|---|
| 一直显示"正在加载" | 网络不通或地址有误；iframe 无法感知 HTTP 错误（错误页也会触发 load），超时后会出现重新加载按钮 |
| 网页空白 | 地址返回了非网页内容（如 JSON）；用浏览器直接打开地址核对 |
| `call` 报"超时：应用…没有响应" | 应用没有回复：来源不在允许列表（校验失败时应用直接忽略消息），或方法未在白名单里但被旧版本忽略。检查网页的实际来源与 `allowedOrigins` / `allowedMethods`；需要用户操作的调用（如文件对话框）传 `timeoutMs = 0` 关闭超时 |
| 返回"应用未开放该方法" | 方法名写错，或 `allowedMethods` 没包含它 |
| 网页里的链接在应用内打不开 | 跨域 iframe 内的导航无法由应用控制；网页自身用 `window.wails.call('app.openExternal', { url })` 打开外链 |
| 终端出现 `Worker request cancellation setup: The parameter is incorrect.` | Wails 框架在 Windows 上对 iframe 目标做调试协议配置时打的无害日志，随后会照常放行页面，不影响功能，可忽略 |
| 取消文件选择时终端出现 `Dialog.OpenFile failed ... cancelled by user` | Wails 把用户取消记为错误日志；桥已把这种情况处理为返回空字符串，网页侧不会收到失败 |
