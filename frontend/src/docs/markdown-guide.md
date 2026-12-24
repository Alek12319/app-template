---
title: Markdown 渲染示例
order: 2
---

# Markdown 渲染示例

本页用于验证各类 Markdown 语法在应用内的渲染效果，编写新文档时可作为参考。

## 文本样式

**粗体**、*斜体*、~~删除线~~、`行内代码`、[页内锚点链接](#代码块)

## 列表

无序列表：

- 第一项
- 第二项
  - 嵌套项
- 第三项

有序列表：

1. 步骤一
2. 步骤二
3. 步骤三

任务列表（部分渲染器不支持时会显示为普通列表）：

- [x] 已完成的事项
- [ ] 待办事项

## 引用

> 这是一个引用块，适合放置提示、注意事项或引用的原文。

## 表格

| Token | 亮色值 | 用途 |
|---|---|---|
| `--bg-body` | `gray-50` | 页面背景 |
| `--text-primary` | `gray-900` | 主要文字 |
| `--brand` | `blue-600` | 品牌色 |

## 代码块

```ts
import { useStoredRef } from '../composables/useStoredRef'

// 一行代码接入持久化
const fontSize = useStoredRef('settings', 'fontSize', 14)
```

## 分割线

---

## 返回

[← 返回快速上手](./intro.md)
