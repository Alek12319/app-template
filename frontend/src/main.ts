import { createApp } from 'vue'
import App from './App.vue'

import '@wailsio/runtime'   // 只要这一行，触发初始化
import router from './routers/router'
import './composables/useTheme'   // 启动时立即应用主题（含暗色）
import './assets/style.css'

const app=createApp(App)
app.use(router)
app.mount('#app')
