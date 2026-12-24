import { ref, watch, type Ref } from 'vue'
import { StoreService } from '../../bindings/changeme/internal/store'

/**
 * 创建一个与 Go 端持久化存储绑定的响应式引用。
 *
 * - 创建后异步从存储加载指定 key 的值（加载完成前先使用 defaultValue）
 * - 值变化（含深层变化）时自动写回存储
 * - key 不存在时返回 null，此时保持 defaultValue
 *
 * @param bucket 命名空间，如 'settings'
 * @param key 键名，如 'fontSize'
 * @param defaultValue 默认值（同时提供类型推断）
 *
 * @example
 * const fontSize = useStoredRef('settings', 'fontSize', 14)
 */
export function useStoredRef<T>(bucket: string, key: string, defaultValue: T): Ref<T> {
    const data = ref(defaultValue) as Ref<T>

    // 启动时异步加载已保存的值
    StoreService.Get(bucket, key)
        .then(value => {
            if (value !== null) data.value = value as T
        })
        .catch(err => console.error(`加载 ${bucket}/${key} 失败:`, err))

    // 变化时写回（deep 支持对象/数组）
    watch(data, value => {
        StoreService.Put(bucket, key, value).catch(err =>
            console.error(`保存 ${bucket}/${key} 失败:`, err),
        )
    }, { deep: true })

    return data
}
