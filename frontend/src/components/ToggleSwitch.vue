<script setup lang="ts">
/**
 * 开关控件：v-model 双向绑定布尔值
 */
const model = defineModel<boolean>({ default: false })
</script>

<template>
    <button
        class="toggle-switch"
        :class="{ on: model }"
        role="switch"
        :aria-checked="model"
        @click="model = !model"
    />
</template>

<style scoped>

.toggle-switch {
    position: relative;
    width: 36px;
    height: 20px;
    padding: 0;
    border: none;
    border-radius: 10px;
    background-color: var(--text-disabled);
    cursor: pointer;
    transition: background-color 0.2s;
}

.toggle-switch.on {
    background-color: var(--brand);
}

/* 开关圆点 */
.toggle-switch::after {
    content: '';
    position: absolute;
    top: 2px;
    left: 2px;
    width: 16px;
    height: 16px;
    border-radius: 50%;
    background-color: #fff;
    box-shadow: var(--shadow-sm);
    transition: transform 0.2s;
}

.toggle-switch.on::after {
    transform: translateX(16px);
}

</style>
