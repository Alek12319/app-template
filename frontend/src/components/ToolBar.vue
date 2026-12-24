<script setup lang="ts">
import { ref } from 'vue';
import { CloseOutlined, LineOutlined, BorderOutlined, SwitcherOutlined, BulbFilled, BulbOutlined } from '@ant-design/icons-vue'
import { Window } from '@wailsio/runtime';
import { DesktopService } from '../../bindings/changeme/internal/desktop'
import MenuBarItem, { type MenuEntry } from './MenuBarItem.vue'
import { useTheme } from '../composables/useTheme'

const isMaximized = ref(false)

const { theme, toggleTheme } = useTheme()

async function toggleMaximize() {
  isMaximized.value = !isMaximized.value
  await Window.ToggleMaximise()
}

/* ---------- 菜单数据 ---------- */

/** 菜单配置：往数组里加一项即可新增一个菜单，模板无需改动 */
const menus: { title: string; items: MenuEntry[] }[] = [
  {
    title: '文件',
    items: [
      { key: 'file-new', label: '新建文件', shortcut: 'Ctrl+N' },
      { key: 'file-open', label: '打开文件...', shortcut: 'Ctrl+O' },
      { key: 'file-save', label: '保存', shortcut: 'Ctrl+S' },
      { key: 'file-divider-1', label: '', divider: true },
      { key: 'file-exit', label: '退出' },
    ],
  },
  {
    title: '编辑',
    items: [
      { key: 'edit-undo', label: '撤销', shortcut: 'Ctrl+Z' },
      { key: 'edit-redo', label: '重做', shortcut: 'Ctrl+Y' },
      { key: 'edit-divider-1', label: '', divider: true },
      { key: 'edit-cut', label: '剪切', shortcut: 'Ctrl+X' },
      { key: 'edit-copy', label: '复制', shortcut: 'Ctrl+C' },
      { key: 'edit-paste', label: '粘贴', shortcut: 'Ctrl+V' },
    ],
  },
  {
    title: '选择',
    items: [
      { key: 'select-all', label: '全选', shortcut: 'Ctrl+A' },
      { key: 'select-expand', label: '扩大选区', shortcut: 'Shift+Alt+Right' },
      { key: 'select-shrink', label: '缩小选区', shortcut: 'Shift+Alt+Left' },
    ],
  },
  {
    title: '查看',
    items: [
      { key: 'view-zoom-in', label: '放大', shortcut: 'Ctrl+=' },
      { key: 'view-zoom-out', label: '缩小', shortcut: 'Ctrl+-' },
      { key: 'view-zoom-reset', label: '重置缩放', shortcut: 'Ctrl+0' },
    ],
  },
  {
    title: '帮助',
    items: [
      { key: 'help-docs', label: '文档' },
      { key: 'help-divider-1', label: '', divider: true },
      { key: 'help-about', label: '关于' },
    ],
  },
]

/* ---------- 菜单动作 ---------- */

function onMenuSelect(entry: MenuEntry) {
  switch (entry.key) {
    case 'file-exit':
      // “退出”始终真正退出；关闭按钮才遵循“关闭时最小化到托盘”设置
      DesktopService.Quit()
      break
    default:
      // 其余菜单项暂未实现具体功能
      console.log('menu select:', entry.key)
  }
}

</script>

<template>
   <div class="toolbar">
        <!-- 菜单栏 -->
        <div class="menu-bar">
            <MenuBarItem
                v-for="menu in menus"
                :key="menu.title"
                :title="menu.title"
                :items="menu.items"
                @select="onMenuSelect"
            />
        </div>

        <span class="window-title">TITLE</span>

        <div class="toolbar-btn ">
            <button
                class="control-btn"
                :title="theme === 'dark' ? '切换到浅色模式' : '切换到深色模式'"
                @click="toggleTheme"
            >
                <BulbFilled v-if="theme === 'light'" />
                <BulbOutlined v-else />
            </button>
            <button class="control-btn" @click="Window.Minimise()">
                <LineOutlined />
            </button>
            <button class="control-btn" @click="toggleMaximize()">
                <BorderOutlined v-if="!isMaximized" />
                <SwitcherOutlined v-else />
            </button>
            <button class="control-btn close" @click="Window.Close()">
                <CloseOutlined />
            </button>
        </div>

   </div>

</template>

<style scoped>

.toolbar{
    width: 100%;
    display: flex;
    user-select: none;
    align-items: center;
    background-color: var(--bg-surface);
    border-bottom: 1px solid var(--border-default);
    padding: 0 12px;
    height: 100%;
}

.menu-bar{
    display: flex;
    align-items: center;
    --wails-draggable: no-drag;   /* 菜单区域不可拖拽 */
}

.window-title{
    flex: 1;
    text-align: center;
    font-size: 13px;
    font-weight: 500;
    color: var(--text-secondary);
}

.toolbar-btn{
  display: flex;
  gap: 4px;
  --wails-draggable: no-drag;   /* 按钮区域不可拖拽 */
}

.control-btn{
  width: 28px;
  height: 28px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-secondary);
  font-size: 14px;
  cursor: pointer;
  transition: background-color 0.15s, color 0.15s;
}

.control-btn:hover{
  background-color: var(--bg-hover);
  color: var(--text-primary);
}

.control-btn.close:hover{
  background-color: var(--danger);
  color: #fff;
}

</style>
