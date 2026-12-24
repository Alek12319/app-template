/*
 * 远程页面桥接脚本：放在服务器上，由远程页面通过 <script src="remote-bridge.js"> 引入。
 *
 * 远程页面运行在应用的 iframe 里，拿不到应用的原生能力；这个脚本提供
 * window.wails.call(method, args)，通过 postMessage 把调用转交给应用，
 * 应用只响应"来源在允许列表 + 方法在白名单"的请求（见 RemotePage.vue）。
 *
 * 用法：
 *   const version = await window.wails.call('app.getVersion')
 *   const value   = await window.wails.call('store.get', { bucket: 'settings', key: 'language' })
 *   await window.wails.call('store.put', { bucket: 'settings', key: 'language', value: 'zh-CN' })
 *   await window.wails.call('app.openExternal', { url: 'https://example.com' })
 *   const path = await window.wails.call('dialog.pickFile')   // 用户取消时返回 ''
 *   // 第三个参数为超时毫秒数（默认 30000），传 0 表示一直等待（如需要用户操作的对话框）
 */
(function () {
    if (window.parent === window) return // 不在 iframe 里，什么都不做

    const SOURCE = 'wails-remote-bridge'
    const pending = new Map()
    let seq = 0

    window.addEventListener('message', (ev) => {
        // 只接受父窗口（应用）的回复
        if (ev.source !== window.parent) return
        const msg = ev.data
        if (!msg || msg.source !== SOURCE || typeof msg.id !== 'string') return
        const job = pending.get(msg.id)
        if (!job) return
        pending.delete(msg.id)
        clearTimeout(job.timer)
        if (msg.ok) job.resolve(msg.data)
        else job.reject(new Error(msg.error || '远程调用失败'))
    })

    window.wails = {
        /**
         * 调用应用开放的方法。
         * @param {string} method 方法名，见文件头的列表
         * @param {Record<string, unknown>} [args] 参数
         * @param {number} [timeoutMs] 超时毫秒数，0 表示不超时
         * @returns {Promise<unknown>}
         */
        call(method, args, timeoutMs = 30000) {
            return new Promise((resolve, reject) => {
                const id = String(++seq)
                const job = { resolve, reject, timer: 0 }
                pending.set(id, job)
                // 应用没有回复时明确报超时，而不是让调用方无限等待
                if (timeoutMs > 0) {
                    job.timer = setTimeout(() => {
                        pending.delete(id)
                        reject(new Error(`调用 ${method} 超时：应用在 ${timeoutMs} 毫秒内没有响应`))
                    }, timeoutMs)
                }
                // 目标来源用 *：远程页面不知道应用的来源，由应用一侧校验我们的来源
                window.parent.postMessage({ source: SOURCE, id, method, args: args ?? {} }, '*')
            })
        },
    }
})()
