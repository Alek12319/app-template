import { ref, watch } from 'vue'

export type Theme = 'light' | 'dark'

const STORAGE_KEY = 'theme'

/** 读取初始主题：优先本地存储，其次跟随系统偏好 */
function getInitialTheme(): Theme {
    const saved = localStorage.getItem(STORAGE_KEY)
    if (saved === 'light' || saved === 'dark') return saved
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

/** 全局主题状态（模块级单例，全应用共享） */
const theme = ref<Theme>(getInitialTheme())

// 主题变化 → 应用到 <html> 的 data-theme
watch(theme, value => {
    document.documentElement.setAttribute('data-theme', value)
}, { immediate: true })

// 用户未手动选择时，跟随系统深浅色变化
window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', e => {
    if (!localStorage.getItem(STORAGE_KEY)) {
        theme.value = e.matches ? 'dark' : 'light'
    }
})

/** 手动设置主题并持久化 */
export function setTheme(value: Theme) {
    theme.value = value
    localStorage.setItem(STORAGE_KEY, value)
}

/** 在浅色 / 深色之间切换 */
export function toggleTheme() {
    setTheme(theme.value === 'dark' ? 'light' : 'dark')
}

/** 获取主题状态与操作方法 */
export function useTheme() {
    return { theme, setTheme, toggleTheme }
}
