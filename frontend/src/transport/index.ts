/**
 * 前后端通信模块统一出口。
 *
 * - protocol：TLV 帧解析与类型化读取（数据面）
 * - client：WebSocket 客户端（一条连接，数据 + 信令两个通道）
 * - bus：共享连接与事件监听/发布的快捷入口
 */
export * from './protocol'
export * from './client'
export * from './bus'
