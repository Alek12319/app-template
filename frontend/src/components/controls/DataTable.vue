<script setup lang="ts" generic="T extends Record<string, unknown>">
/**
 * 轻量表格：列配置驱动，支持排序、行选中、固定表头与单元格自定义渲染
 * - 列：{ key, title, width?, align?, sortable?, ellipsis? }，默认单元格显示 row[key] 转成的字符串
 * - 自定义单元格：<template #cell-name="{ row, value, index }">
 * - 行选中：v-model:selected（rowKey 组成的数组）；点击行触发 row-click
 * - 排序：点击可排序的列表头在升序 / 降序 / 不排序间切换；传 manualSort 后只触发 sort-change 事件，由外部排序
 * 不包含虚拟滚动、树形、列拖拽；数据量上万行时建议引入成熟的表格组件
 */
import { computed, ref } from 'vue'
import Checkbox from './Checkbox.vue'

/** 表格列配置 */
export interface TableColumn {
    /** 行数据中的字段名，同时作为列标识 */
    key: string
    /** 表头标题 */
    title: string
    /** 列宽（数字单位 px，也可传 '30%' 等字符串） */
    width?: number | string
    align?: 'left' | 'center' | 'right'
    /** 点击表头排序 */
    sortable?: boolean
    /** 内容超长时显示省略号（需要自定义单元格时请自行处理） */
    ellipsis?: boolean
}

type SortOrder = 'asc' | 'desc' | null

const props = withDefaults(defineProps<{
    columns: TableColumn[]
    data: T[]
    /** 行的唯一标识字段 */
    rowKey?: string
    /** 是否显示行选中复选框 */
    selectable?: boolean
    /** 为 true 时表格内部不排序，只触发 sort-change 事件 */
    manualSort?: boolean
    /** 无数据时的提示文字 */
    emptyText?: string
    /** 表体最大高度（数字单位 px），超出后表头固定、表体滚动 */
    maxHeight?: number
}>(), {
    rowKey: 'id',
    selectable: false,
    manualSort: false,
    emptyText: '暂无数据',
    maxHeight: undefined,
})

const emit = defineEmits<{
    'row-click': [row: T, index: number]
    'sort-change': [key: string, order: SortOrder]
}>()

const selected = defineModel<(string | number)[]>( 'selected', { default: () => [] })

/* ---------- 排序 ---------- */

const sortKey = ref('')
const sortOrder = ref<SortOrder>(null)

// 中文按拼音排序，数字按数值排序
const collator = new Intl.Collator('zh-CN', { numeric: true })

function compareValue(a: unknown, b: unknown): number {
    if (typeof a === 'number' && typeof b === 'number') {
        return a - b
    }
    return collator.compare(String(a ?? ''), String(b ?? ''))
}

const sortedData = computed(() => {
    if (props.manualSort || !sortKey.value || !sortOrder.value) {
        return props.data
    }
    const key = sortKey.value
    const direction = sortOrder.value === 'asc' ? 1 : -1
    return [...props.data].sort((a, b) => compareValue(a[key], b[key]) * direction)
})

function toggleSort(col: TableColumn) {
    if (!col.sortable) {
        return
    }
    if (sortKey.value !== col.key) {
        sortKey.value = col.key
        sortOrder.value = 'asc'
    } else if (sortOrder.value === 'asc') {
        sortOrder.value = 'desc'
    } else {
        sortKey.value = ''
        sortOrder.value = null
    }
    emit('sort-change', sortKey.value, sortOrder.value)
}

const ariaSort = (col: TableColumn) =>
    col.key === sortKey.value && sortOrder.value ? (sortOrder.value === 'asc' ? 'ascending' : 'descending') : undefined

/* ---------- 行选中 ---------- */

const keyOf = (row: T) => row[props.rowKey] as string | number

const allChecked = computed(() =>
    props.data.length > 0 && props.data.every(row => selected.value.includes(keyOf(row))),
)

const partialChecked = computed(() =>
    !allChecked.value && props.data.some(row => selected.value.includes(keyOf(row))),
)

function toggleAll() {
    selected.value = allChecked.value ? [] : props.data.map(keyOf)
}

function isChecked(row: T) {
    return selected.value.includes(keyOf(row))
}

function toggleRow(row: T) {
    const key = keyOf(row)
    selected.value = isChecked(row)
        ? selected.value.filter(item => item !== key)
        : [...selected.value, key]
}

/* ---------- 单元格取值 ---------- */

const colStyle = (col: TableColumn) => ({
    width: typeof col.width === 'number' ? `${col.width}px` : col.width,
    textAlign: col.align ?? 'left',
})

const textOf = (row: T, col: TableColumn) => {
    const value = row[col.key]
    return value == null ? '' : String(value)
}
</script>

<template>
    <div class="table" :style="{ maxHeight: typeof maxHeight === 'number' ? `${maxHeight}px` : undefined }">
        <table>
            <thead>
                <tr>
                    <th v-if="selectable" class="cell-check">
                        <Checkbox :model-value="allChecked" :indeterminate="partialChecked" @update:model-value="toggleAll" />
                    </th>
                    <th
                        v-for="col in columns"
                        :key="col.key"
                        :class="{ sortable: col.sortable, [`align-${col.align ?? 'left'}`]: true }"
                        :style="colStyle(col)"
                        :aria-sort="ariaSort(col)"
                        @click="toggleSort(col)"
                    >
                        <span class="th-label">{{ col.title }}</span>
                        <span v-if="col.sortable" class="sorter" :class="sortKey === col.key ? sortOrder ?? '' : ''">
                            <span class="sorter-arrow asc">▲</span>
                            <span class="sorter-arrow desc">▼</span>
                        </span>
                    </th>
                </tr>
            </thead>
            <tbody>
                <tr v-if="sortedData.length === 0">
                    <td :colspan="columns.length + (selectable ? 1 : 0)" class="cell-empty">{{ emptyText }}</td>
                </tr>
                <tr
                    v-for="(row, index) in sortedData"
                    :key="keyOf(row)"
                    :class="{ selected: isChecked(row) }"
                    @click="emit('row-click', row, index)"
                >
                    <td v-if="selectable" class="cell-check" @click.stop>
                        <Checkbox :model-value="isChecked(row)" @update:model-value="toggleRow(row)" />
                    </td>
                    <td
                        v-for="col in columns"
                        :key="col.key"
                        :class="{ ellipsis: col.ellipsis, [`align-${col.align ?? 'left'}`]: true }"
                        :title="col.ellipsis ? textOf(row, col) : undefined"
                    >
                        <slot :name="`cell-${col.key}`" :row="row" :value="row[col.key]" :index="index">
                            {{ textOf(row, col) }}
                        </slot>
                    </td>
                </tr>
            </tbody>
        </table>
    </div>
</template>

<style scoped>
.table {
    overflow: auto;
    border: 1px solid var(--border-default);
    border-radius: 6px;
}

table {
    width: 100%;
    border-collapse: collapse;
    font-size: 13px;
}

th,
td {
    padding: 0 12px;
    height: 36px;
    border-bottom: 1px solid var(--border-subtle);
    white-space: nowrap;
    text-align: left;
}

th:last-child,
td:last-child {
    border-right: none;
}

/* 表头固定：表体滚动时表头贴在顶部 */
th {
    position: sticky;
    top: 0;
    z-index: 1;
    background-color: var(--bg-muted);
    color: var(--text-secondary);
    font-weight: 500;
    user-select: none;
}

th.sortable {
    cursor: pointer;
}

th.sortable:hover {
    color: var(--text-primary);
}

.align-center {
    text-align: center;
}

.align-right {
    text-align: right;
}

.cell-check {
    width: 40px;
    padding: 0 0 0 12px;
}

.cell-empty {
    height: 80px;
    color: var(--text-tertiary);
    text-align: center;
}

tbody tr:hover {
    background-color: var(--bg-hover);
}

tbody tr.selected {
    background-color: var(--brand-subtle);
}

tbody tr:last-child td {
    border-bottom: none;
}

td.ellipsis {
    max-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
}

/* 排序图标：上下两个三角，当前排序方向高亮 */
.sorter {
    display: inline-flex;
    flex-direction: column;
    gap: 1px;
    margin-left: 4px;
    vertical-align: middle;
    line-height: 1;
}

.sorter-arrow {
    font-size: 7px;
    color: var(--text-disabled);
}

.sorter.asc .sorter-arrow.asc,
.sorter.desc .sorter-arrow.desc {
    color: var(--brand);
}
</style>
