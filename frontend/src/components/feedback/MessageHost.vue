<script setup lang="ts">
/**
 * 轻提示容器：在窗口顶部居中堆叠显示，点击可提前关闭
 * 全应用只挂载一次（App.vue），业务代码通过 useMessage 的 message 触发
 */
import { computed } from 'vue'
import { CheckCircleFilled, CloseCircleFilled, ExclamationCircleFilled, InfoCircleFilled } from '@ant-design/icons-vue'
import { message } from '../../composables/useMessage'

// message.items 是 ref，模板里不会自动解包普通对象内的 ref，这里显式取出
const items = computed(() => message.items.value)

const icons = {
    success: CheckCircleFilled,
    info: InfoCircleFilled,
    warning: ExclamationCircleFilled,
    error: CloseCircleFilled,
}
</script>

<template>
    <!-- 容器不拦截鼠标，只有提示本身可点击 -->
    <div class="message-host" role="status" aria-live="polite">
        <TransitionGroup name="message">
            <div
                v-for="item in items"
                :key="item.id"
                class="message"
                :class="item.type"
                @click="message.close(item.id)"
            >
                <component :is="icons[item.type]" class="message-icon" />
                <span class="message-text">{{ item.text }}</span>
            </div>
        </TransitionGroup>
    </div>
</template>

<style scoped>
.message-host {
    /* 标题栏高 40px，提示显示在其下方 */
    position: fixed;
    top: 48px;
    left: 50%;
    z-index: 1100;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    transform: translateX(-50%);
    pointer-events: none;
}

.message {
    display: flex;
    align-items: center;
    gap: 8px;
    max-width: 480px;
    padding: 8px 12px;
    border: 1px solid var(--border-default);
    border-radius: 6px;
    background-color: var(--bg-elevated);
    box-shadow: var(--shadow-lg);
    color: var(--text-primary);
    font-size: 13px;
    cursor: pointer;
    /* 容器不拦截鼠标，提示本身需要恢复可点击 */
    pointer-events: auto;
    transition: opacity 0.2s, transform 0.2s;
}

.message-icon {
    flex-shrink: 0;
    font-size: 15px;
}

.message.success .message-icon {
    color: var(--success);
}

.message.info .message-icon {
    color: var(--brand);
}

.message.warning .message-icon {
    color: var(--warning);
}

.message.error .message-icon {
    color: var(--danger);
}

.message-text {
    line-height: 20px;
    word-break: break-word;
}

/* 进场：从上方滑入；离场：原地淡出 */
.message-enter-from {
    opacity: 0;
    transform: translateY(-12px);
}

.message-leave-to {
    opacity: 0;
}

.message-move {
    transition: transform 0.2s;
}
</style>
