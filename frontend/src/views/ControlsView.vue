<script setup lang="ts">
import { ref } from 'vue'
import PageContainer from '../components/PageContainer.vue'
import SettingCard from '../components/SettingCard.vue'
import ToggleSwitch from '../components/ToggleSwitch.vue'
import Button from '../components/controls/Button.vue'
import Tag from '../components/controls/Tag.vue'
import TextInput from '../components/controls/TextInput.vue'
import NumberInput from '../components/controls/NumberInput.vue'
import Checkbox from '../components/controls/Checkbox.vue'
import RadioGroup from '../components/controls/RadioGroup.vue'
import Slider from '../components/controls/Slider.vue'
import Alert from '../components/controls/Alert.vue'
import Collapse from '../components/controls/Collapse.vue'
import DataTable, { type TableColumn } from '../components/controls/DataTable.vue'
import Drawer from '../components/controls/Drawer.vue'
import { message } from '../composables/useMessage'
import { confirmDialog } from '../composables/useConfirm'

/* ---------- 基础控件演示状态 ---------- */

const text = ref('你好，模板')
const number = ref(50)
const checked = ref(true)
const radio = ref<string | number>('b')
const sliderValue = ref(60)
const switchOn = ref(true)

const radioOptions = [
    { label: '选项 A', value: 'a' },
    { label: '选项 B', value: 'b' },
    { label: '选项 C', value: 'c' },
]

/* ---------- 反馈 ---------- */

function showConfirm() {
    confirmDialog({
        title: '删除项目',
        content: '确定删除“示例项目”吗？删除后无法恢复。',
        okText: '删除',
        danger: true,
    }).then(ok => {
        if (ok) {
            message.success('已删除')
        }
    })
}

const alertVisible = ref(true)

/* ---------- 表格与抽屉 ---------- */

interface Task {
    id: number
    name: string
    owner: string
    status: '进行中' | '已完成' | '已暂停'
    progress: number
    updatedAt: string
}

const tasks = ref<Task[]>([
    { id: 1, name: '登录页改版', owner: '李雷', status: '进行中', progress: 60, updatedAt: '2026-12-24 10:20' },
    { id: 2, name: '接口联调', owner: '韩梅梅', status: '已完成', progress: 100, updatedAt: '2026-12-23 17:45' },
    { id: 3, name: '安装包签名', owner: '王芳', status: '已暂停', progress: 30, updatedAt: '2026-12-22 09:10' },
    { id: 4, name: '暗色主题适配', owner: '李雷', status: '进行中', progress: 80, updatedAt: '2026-12-24 08:30' },
    { id: 5, name: '更新清单发布', owner: '赵敏', status: '已完成', progress: 100, updatedAt: '2026-12-20 14:00' },
])

const columns: TableColumn[] = [
    { key: 'name', title: '任务名称', sortable: true, ellipsis: true },
    { key: 'owner', title: '负责人', sortable: true, width: 100 },
    { key: 'status', title: '状态', width: 100 },
    { key: 'progress', title: '进度', width: 90, align: 'right', sortable: true },
    { key: 'updatedAt', title: '更新时间', width: 170, sortable: true },
    { key: 'actions', title: '操作', width: 80, align: 'center' },
]

const statusVariant = { 进行中: 'info', 已完成: 'success', 已暂停: 'warning' } as const

const selected = ref<(string | number)[]>([1, 2])
const empty = ref(false)

const drawerOpen = ref(false)
const currentTask = ref<Task | null>(null)

function openTask(row: Task) {
    currentTask.value = row
    drawerOpen.value = true
}

async function removeSelected() {
    if (selected.value.length === 0) {
        message.warning('请先勾选要删除的行')
        return
    }
    const ok = await confirmDialog({
        title: '删除任务',
        content: `确定删除选中的 ${selected.value.length} 项任务吗？删除后无法恢复。`,
        okText: '删除',
        danger: true,
    })
    if (!ok) {
        return
    }
    tasks.value = tasks.value.filter(task => !selected.value.includes(task.id))
    selected.value = []
    message.success('已删除')
}

function saveTask() {
    drawerOpen.value = false
    message.success('已保存')
}
</script>

<template>
    <PageContainer title="控件演示" description="内置基础控件总览，可直接交互试用；全部基于语义化 Token，自动适配亮暗主题。">

        <div class="demo-list">

            <!-- 本页每张卡片都可折叠：点击标题栏展开 / 收起 -->
            <SettingCard title="反馈" description="轻提示、确认对话框与行内横幅。" collapsible>
                <div class="demo-stack">
                    <div class="demo-row">
                        <Button @click="message.success('保存成功')">成功提示</Button>
                        <Button @click="message.info('有 3 条新消息')">信息提示</Button>
                        <Button @click="message.warning('存储空间即将用完')">警告提示</Button>
                        <Button @click="message.error('网络连接失败，请稍后重试', { duration: 5000 })">错误提示（5 秒）</Button>
                        <Button @click="showConfirm">确认对话框</Button>
                    </div>
                    <Alert variant="info" title="提示" closable>
                        这是一条普通提示，可关闭。
                    </Alert>
                    <Alert variant="success">
                        所有设置已保存。
                    </Alert>
                    <Alert variant="warning" title="更新源未配置">
                        在 internal/config/config.go 中配置 UpdateManifestURL 后启用自动更新。
                        <template #actions>
                            <Button size="sm">去配置</Button>
                        </template>
                    </Alert>
                    <Alert v-if="alertVisible" variant="danger" title="连接失败" closable @close="alertVisible = false">
                        无法连接到更新服务器。
                        <template #actions>
                            <Button size="sm" @click="message.info('正在重试…')">重试</Button>
                        </template>
                    </Alert>
                </div>
            </SettingCard>

            <SettingCard title="列表与抽屉" description="点击表头排序，勾选后可批量删除；点击任意行在右侧抽屉查看详情。" collapsible>
                <div class="demo-stack">
                    <div class="demo-row">
                        <Button variant="danger" size="sm" :disabled="empty" @click="removeSelected">
                            删除选中（{{ selected.length }}）
                        </Button>
                        <Button size="sm" @click="empty = !empty">{{ empty ? '恢复数据' : '清空数据' }}</Button>
                        <span class="demo-value">已选 {{ selected.length }} 行</span>
                    </div>
                    <DataTable
                        v-model:selected="selected"
                        :columns="columns"
                        :data="empty ? [] : tasks"
                        row-key="id"
                        selectable
                        :max-height="260"
                        @row-click="openTask"
                    >
                        <template #cell-status="{ value }">
                            <Tag :variant="statusVariant[value as Task['status']]">{{ value }}</Tag>
                        </template>
                        <template #cell-progress="{ value }">
                            {{ value }}%
                        </template>
                        <template #cell-actions="{ row }">
                            <Button size="sm" variant="ghost" @click.stop="openTask(row)">详情</Button>
                        </template>
                    </DataTable>
                </div>

                <Drawer v-model="drawerOpen" :title="currentTask?.name ?? '任务详情'" :width="400">
                    <template v-if="currentTask">
                        <dl class="detail-list">
                            <dt>负责人</dt>
                            <dd>{{ currentTask.owner }}</dd>
                            <dt>状态</dt>
                            <dd>
                                <Tag :variant="statusVariant[currentTask.status]">{{ currentTask.status }}</Tag>
                            </dd>
                            <dt>进度</dt>
                            <dd>{{ currentTask.progress }}%</dd>
                            <dt>更新时间</dt>
                            <dd>{{ currentTask.updatedAt }}</dd>
                        </dl>
                    </template>
                    <template #footer>
                        <Button @click="drawerOpen = false">取消</Button>
                        <Button variant="primary" @click="saveTask">保存</Button>
                    </template>
                </Drawer>
            </SettingCard>

            <SettingCard title="折叠面板" description="Collapse 独立使用；本页的卡片也开启了 collapsible。" collapsible>
                <div class="demo-stack">
                    <Collapse title="默认展开的面板" default-open>
                        <p class="collapse-text">
                            内容区通过 grid-template-rows 做高度过渡，收起后其中的控件不再响应键盘聚焦。
                        </p>
                    </Collapse>
                    <Collapse title="默认收起的面板">
                        <p class="collapse-text">
                            点击标题展开。标题行右侧的 extra 插槽可以放标签或按钮。
                        </p>
                        <template #extra>
                            <Tag>可选</Tag>
                        </template>
                    </Collapse>
                </div>
            </SettingCard>

            <SettingCard title="按钮 Button" description="四种变体 × 两种尺寸。" collapsible>
                <div class="demo-row">
                    <Button>默认</Button>
                    <Button variant="primary">主操作</Button>
                    <Button variant="danger">危险操作</Button>
                    <Button variant="ghost">幽灵</Button>
                    <Button disabled>禁用</Button>
                </div>
                <div class="demo-row">
                    <Button size="sm">小号</Button>
                    <Button size="sm" variant="primary">小号主操作</Button>
                </div>
            </SettingCard>

            <SettingCard title="标签 Tag" description="状态标记。" collapsible>
                <div class="demo-row">
                    <Tag>默认</Tag>
                    <Tag variant="success">成功</Tag>
                    <Tag variant="warning">警告</Tag>
                    <Tag variant="danger">危险</Tag>
                </div>
            </SettingCard>

            <SettingCard title="输入类" description="文本 / 数字输入。" collapsible>
                <div class="demo-row">
                    <TextInput v-model="text" placeholder="请输入内容" clearable style="width: 240px" />
                    <span class="demo-value">{{ text || '（空）' }}</span>
                </div>
                <div class="demo-row">
                    <NumberInput v-model="number" :min="0" :max="100" :step="5" />
                    <span class="demo-value">{{ number }}</span>
                    <TextInput model-value="禁用状态" disabled style="width: 240px" />
                </div>
            </SettingCard>

            <SettingCard title="选择类" description="复选框 / 单选组 / 开关。" collapsible>
                <div class="demo-row">
                    <Checkbox v-model="checked">复选框</Checkbox>
                    <span class="demo-value">{{ checked ? '已选中' : '未选中' }}</span>
                </div>
                <div class="demo-row">
                    <RadioGroup v-model="radio" :options="radioOptions" />
                    <span class="demo-value">当前值：{{ radio }}</span>
                </div>
                <div class="demo-row">
                    <ToggleSwitch v-model="switchOn" />
                    <span class="demo-value">{{ switchOn ? '开' : '关' }}</span>
                </div>
            </SettingCard>

            <SettingCard title="滑块 Slider" description="拖拽调节，支持键盘方向键 / Home / End。" collapsible>
                <div class="demo-row">
                    <Slider v-model="sliderValue" :min="0" :max="100" :step="1" style="width: 320px" />
                    <span class="demo-value">{{ sliderValue }} px</span>
                </div>
            </SettingCard>

        </div>
    </PageContainer>
</template>

<style scoped>
.demo-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
}

.demo-stack {
    display: flex;
    flex-direction: column;
    gap: 10px;
}

.demo-row {
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 28px;
    flex-wrap: wrap;
}

/* 多行演示之间留出间距，滑块拖拽时不会贴到上一行 */
.demo-row + .demo-row {
    margin-top: 12px;
}

.demo-value {
    font-size: 12px;
    color: var(--text-tertiary);
}

.collapse-text {
    margin: 0;
    font-size: 13px;
    line-height: 22px;
    color: var(--text-secondary);
}

.detail-list {
    display: grid;
    grid-template-columns: 72px 1fr;
    row-gap: 12px;
    margin: 0;
}

.detail-list dt {
    font-size: 13px;
    color: var(--text-tertiary);
}

.detail-list dd {
    margin: 0;
    font-size: 13px;
    color: var(--text-primary);
}
</style>
