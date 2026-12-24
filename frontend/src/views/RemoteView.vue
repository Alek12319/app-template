<script setup lang="ts">
import { ref } from 'vue'
import PageContainer from '../components/PageContainer.vue'
import SettingCard from '../components/SettingCard.vue'
import RemotePage from '../components/controls/RemotePage.vue'
import Button from '../components/controls/Button.vue'

// 演示页放在 frontend/public/remote-demo/，随应用打包，用相对地址加载；
// 真实使用时换成服务器地址，如 https://example.com/help/index.html
const demoUrl = '/remote-demo/index.html'
const remote = ref<InstanceType<typeof RemotePage> | null>(null)
</script>

<template>
    <PageContainer title="远程页面" description="从服务器加载的网页：服务器更新后，所有用户下次打开就是新内容。">

        <SettingCard
            title="网页调用本地能力（受控桥）"
            description="下面这个页面来自“服务器”，它通过 window.wails.call(...) 请求应用执行白名单内的方法。写入语言后再去设置页看看，值已经同步。"
        >
            <div class="remote-toolbar">
                <span class="remote-url">{{ demoUrl }}</span>
                <Button size="sm" @click="remote?.reload()">重新加载</Button>
            </div>
            <RemotePage ref="remote" :url="demoUrl" height="420px" />
        </SettingCard>

    </PageContainer>
</template>

<style scoped>
.remote-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    margin-bottom: 10px;
}

.remote-url {
    font-size: 12px;
    color: var(--text-tertiary);
    font-family: ui-monospace, Consolas, monospace;
}
</style>
