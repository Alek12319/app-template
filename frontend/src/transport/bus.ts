import { StreamClient } from './client'

/**
 * 全局通信入口：共享一条 StreamClient 连接，组件只管订阅/监听，不关心连接生命周期。
 */

let clientPromise: Promise<StreamClient> | null = null

/** 获取共享连接（首次调用时建立，失败后允许重试）。 */
export function getStream(): Promise<StreamClient> {
    if (!clientPromise) {
        clientPromise = StreamClient.connect().catch(err => {
            clientPromise = null
            throw err
        })
    }
    return clientPromise
}

/**
 * 监听主题上的事件（自动连接），返回取消监听函数。
 *
 * @param event 事件名；传 '*' 监听该主题全部事件
 *
 * @example
 * const off = await onEvent('app', 'demo-started', payload => console.log(payload))
 * // 组件卸载时
 * off()
 */
export async function onEvent(
    topic: string,
    event: string | '*',
    handler: (payload: unknown, event: string) => void,
): Promise<() => void> {
    const client = await getStream()
    return client.onEvent(topic, (name, payload) => {
        if (event === '*' || name === event) handler(payload, name)
    })
}

/** 发布事件（自动连接）：经后端转发给该主题的其他订阅者。 */
export async function publishEvent(topic: string, event: string, payload?: unknown): Promise<void> {
    const client = await getStream()
    client.publish(topic, event, payload)
}
