<script setup lang="ts">
import { computed, ref } from 'vue'

/**
 * 滑块：v-model 双向绑定数字
 * 支持鼠标 / 触控拖拽、键盘方向键微调、Home / End 跳到两端
 */
const model = defineModel<number>({ default: 0 })

const props = withDefaults(defineProps<{
    min?: number
    max?: number
    step?: number
    disabled?: boolean
}>(), {
    min: 0,
    max: 100,
    step: 1,
    disabled: false,
})

const trackRef = ref<HTMLElement | null>(null)
const sliderRef = ref<HTMLElement | null>(null)
const dragging = ref(false)

/* 当前值对应的百分比位置 */
const percent = computed(() => {
    const range = props.max - props.min
    if (range <= 0) return 0
    return ((model.value - props.min) / range) * 100
})

/* 指针对齐到 step 并夹在 min / max 之间，消除浮点误差 */
function normalize(raw: number): number {
    const snapped = Math.round(raw / props.step) * props.step
    const value = Math.min(props.max, Math.max(props.min, snapped))
    return Number(value.toFixed(6))
}

function valueFromPointer(e: PointerEvent): number {
    const rect = trackRef.value?.getBoundingClientRect()
    if (!rect || rect.width === 0) return model.value
    const ratio = Math.min(1, Math.max(0, (e.clientX - rect.left) / rect.width))
    return normalize(props.min + ratio * (props.max - props.min))
}

function onPointerDown(e: PointerEvent) {
    // 只响应鼠标左键 / 触控 / 笔
    if (props.disabled || (e.pointerType === 'mouse' && e.button !== 0)) return
    dragging.value = true
    // 指针捕获到滑块根元素：拖出轨道甚至拖出窗口后仍能继续接收移动事件
    sliderRef.value?.setPointerCapture(e.pointerId)
    model.value = valueFromPointer(e)
}

function onPointerMove(e: PointerEvent) {
    if (!dragging.value) return
    model.value = valueFromPointer(e)
}

function onPointerUp() {
    dragging.value = false
}

function onKeyDown(e: KeyboardEvent) {
    if (props.disabled) return
    const handlers: Record<string, number> = {
        ArrowLeft: -props.step,
        ArrowDown: -props.step,
        ArrowRight: props.step,
        ArrowUp: props.step,
        PageDown: -props.step * 10,
        PageUp: props.step * 10,
    }
    if (e.key in handlers) {
        e.preventDefault()
        model.value = normalize(model.value + handlers[e.key])
    } else if (e.key === 'Home') {
        e.preventDefault()
        model.value = props.min
    } else if (e.key === 'End') {
        e.preventDefault()
        model.value = props.max
    }
}
</script>

<template>
    <div
        ref="sliderRef"
        class="slider"
        :class="{ dragging, disabled }"
        role="slider"
        tabindex="0"
        :aria-valuemin="min"
        :aria-valuemax="max"
        :aria-valuenow="model"
        :aria-disabled="disabled"
        @pointerdown="onPointerDown"
        @pointermove="onPointerMove"
        @pointerup="onPointerUp"
        @pointercancel="onPointerUp"
        @lostpointercapture="onPointerUp"
        @keydown="onKeyDown"
    >
        <div ref="trackRef" class="track">
            <div class="fill" :style="{ width: percent + '%' }" />
            <div class="thumb" :style="{ left: percent + '%' }" />
        </div>
        <!-- 仅拖拽时显示数值气泡，悬停时不显示，避免遮挡上方内容 -->
        <div class="bubble" :style="{ left: percent + '%' }">{{ model }}</div>
    </div>
</template>

<style scoped>
.slider {
    position: relative;
    display: flex;
    align-items: center;
    width: 100%;
    height: 22px;
    cursor: pointer;
    touch-action: none;
    user-select: none;
}

.slider.disabled {
    cursor: not-allowed;
    opacity: 0.5;
}

.slider:focus-visible {
    outline: none;
}

.track {
    position: relative;
    width: 100%;
    height: 4px;
    border-radius: 2px;
    background-color: var(--bg-active);
}

.fill {
    position: absolute;
    left: 0;
    top: 0;
    height: 100%;
    border-radius: 2px;
    background-color: var(--brand);
}

.thumb {
    position: absolute;
    top: 50%;
    width: 14px;
    height: 14px;
    border-radius: 50%;
    background-color: var(--bg-surface);
    border: 2px solid var(--brand);
    transform: translate(-50%, -50%);
    transition: transform 0.1s;
}

.slider:hover .thumb,
.slider.dragging .thumb {
    transform: translate(-50%, -50%) scale(1.15);
}

.slider:focus-visible .thumb {
    box-shadow: 0 0 0 2px var(--brand-subtle), 0 0 0 3px var(--brand);
}

/* 数值气泡：紧贴轨道上方，不占布局高度 */
.bubble {
    position: absolute;
    bottom: calc(100% + 2px);
    padding: 2px 6px;
    border-radius: 4px;
    background-color: var(--text-primary);
    color: var(--bg-surface);
    font-size: 11px;
    line-height: 1.4;
    transform: translateX(-50%);
    opacity: 0;
    pointer-events: none;
    transition: opacity 0.15s;
    white-space: nowrap;
}

.slider.dragging .bubble {
    opacity: 1;
}
</style>
