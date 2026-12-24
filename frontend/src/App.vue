<script setup lang="ts">
// 由路由负责渲染 HomeView
import MessageHost from './components/feedback/MessageHost.vue'
import DialogHost from './components/feedback/DialogHost.vue'
</script>

<template>
  <router-view />
  <!-- 全局反馈层：轻提示与确认对话框，各挂载一次 -->
  <MessageHost />
  <DialogHost />
</template>

<style lang="css">

* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
  
}

/* * { outline: 1px solid red; } */

html,
body,
#app{
  height: 100%;
  padding: 0;
  margin: 0;
  overflow: hidden;

  /* font-family: -apple-system, BlinkMacSystemFont, "Segoe UI",
               "PingFang SC", "Microsoft YaHei", sans-serif; */
  background-color: var(--bg-body);
  color: var(--text-primary);
  font-size: 14px;
  line-height: 1.5;
  -webkit-font-smoothing: antialiased;
}


</style>
