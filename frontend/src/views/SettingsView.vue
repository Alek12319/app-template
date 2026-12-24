<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import PageContainer from '../components/PageContainer.vue'
import SettingCard from '../components/SettingCard.vue'
import SettingRow from '../components/SettingRow.vue'
import ToggleSwitch from '../components/ToggleSwitch.vue'
import Button from '../components/controls/Button.vue'
import RadioGroup from '../components/controls/RadioGroup.vue'
import Slider from '../components/controls/Slider.vue'
import Tag from '../components/controls/Tag.vue'
import { useTheme } from '../composables/useTheme'
import { useMessage } from '../composables/useMessage'
import { useStoredRef } from '../composables/useStoredRef'
import { DesktopService } from '../../bindings/changeme/internal/desktop'
import { UpdateService, type UpdateInfo } from '../../bindings/changeme/internal/updater'

/* ---------- 全局反馈 ---------- */

const message = useMessage()

/* ---------- 选项数据 ---------- */

const languageOptions = [
    { label: '简体中文', value: 'zh-CN' },
    { label: 'English', value: 'en-US' },
]

/* ---------- 主题（全局单例，与标题栏快捷按钮共享） ---------- */

const { theme, setTheme } = useTheme()

/* ---------- 其他设置项（通过 Go 端 Store 持久化） ---------- */

const language = useStoredRef('settings', 'language', 'zh-CN')
const fontSize = useStoredRef('settings', 'fontSize', 14)
const launchAtLogin = useStoredRef('settings', 'launchAtLogin', false)
const minimizeToTray = useStoredRef('settings', 'minimizeToTray', true)
const desktopNotify = useStoredRef('settings', 'desktopNotify', true)
const soundNotify = useStoredRef('settings', 'soundNotify', false)

// 开机自启除了写入存储，还要同步到系统（Windows 注册表 Run 项），
// 每次启动时 Go 端也会按存储值重新注册一遍
watch(launchAtLogin, async (enabled) => {
    try {
        await DesktopService.SetLaunchAtLogin(enabled)
    } catch (err) {
        launchAtLogin.value = !enabled
        message.error(`设置开机自启失败：${err}`)
    }
})

/* ---------- 版本与更新（Go 端 UpdateService，官方 Updater） ---------- */

const currentVersion = ref('')
const updateEnabled = ref(false)
const checking = ref(false)
const updating = ref(false)
const updateInfo = ref<UpdateInfo | null>(null)

onMounted(async () => {
    currentVersion.value = await UpdateService.CurrentVersion()
    updateEnabled.value = await UpdateService.UpdateEnabled()
})

async function checkUpdate() {
    checking.value = true
    updateInfo.value = null
    try {
        const info = await UpdateService.CheckForUpdate()
        if (info?.available) {
            updateInfo.value = info
        } else {
            message.success('已是最新版本')
        }
    } catch (err) {
        // 失败原因需要用户看清，关闭时间比默认的长
        message.error(`检查失败：${err}`, { duration: 5000 })
    } finally {
        checking.value = false
    }
}

async function startUpdate() {
    updating.value = true
    try {
        // 打开框架内置更新窗口：展示发布说明与进度，安装完成后由用户重启应用
        await UpdateService.StartUpdate()
    } catch (err) {
        message.error(`更新失败：${err}`, { duration: 5000 })
    } finally {
        updating.value = false
    }
}

</script>

<template>
    <PageContainer title="设置" description="应用程序偏好设置。">

        <div class="settings-list">

            <!-- 外观 -->
            <SettingCard title="外观" description="自定义应用的视觉样式。">
                <SettingRow label="主题" description="切换浅色 / 深色模式，立即生效。">
                    <div class="segmented">
                        <button
                            class="segment-btn"
                            :class="{ active: theme === 'light' }"
                            @click="setTheme('light')"
                        >浅色</button>
                        <button
                            class="segment-btn"
                            :class="{ active: theme === 'dark' }"
                            @click="setTheme('dark')"
                        >深色</button>
                    </div>
                </SettingRow>

                <SettingRow label="界面字号" description="基础文字大小（12 - 20 px）。">
                    <Slider v-model="fontSize" :min="12" :max="20" :step="1" style="width: 180px" />
                </SettingRow>
            </SettingCard>

            <!-- 通用 -->
            <SettingCard title="通用" description="启动、语言等基础行为。">
                <SettingRow label="语言" description="界面显示语言。">
                    <RadioGroup v-model="language" :options="languageOptions" />
                </SettingRow>

                <SettingRow label="开机自动启动" description="登录系统时自动运行应用。">
                    <ToggleSwitch v-model="launchAtLogin" />
                </SettingRow>

                <SettingRow label="关闭时最小化到托盘" description="点关闭按钮隐藏窗口，从托盘菜单退出才真正关闭。">
                    <ToggleSwitch v-model="minimizeToTray" />
                </SettingRow>
            </SettingCard>

            <!-- 通知 -->
            <SettingCard title="通知" description="控制系统通知与提示方式。">
                <SettingRow label="桌面通知" description="有新消息时弹出系统通知。">
                    <ToggleSwitch v-model="desktopNotify" />
                </SettingRow>

                <SettingRow label="提示音" description="通知时播放提示音。">
                    <ToggleSwitch v-model="soundNotify" />
                </SettingRow>
            </SettingCard>

            <!-- 关于 -->
            <SettingCard title="关于">
                <SettingRow label="版本">
                    <span class="about-value">{{ currentVersion || '…' }}</span>
                </SettingRow>

                <SettingRow v-if="updateEnabled" label="检查更新" description="检查并安装最新版本。">
                    <div class="update-area">
                        <div class="update-actions">
                            <Button :disabled="checking || updating" @click="checkUpdate">
                                {{ checking ? '检查中…' : '检查更新' }}
                            </Button>
                            <Button
                                v-if="updateInfo"
                                variant="primary"
                                :disabled="updating"
                                @click="startUpdate"
                            >
                                {{ updating ? '安装中…' : `更新到 ${updateInfo.latestVersion}` }}
                            </Button>
                        </div>
                        <p v-if="updateInfo?.notes" class="update-notes">{{ updateInfo.notes }}</p>
                    </div>
                </SettingRow>

                <SettingRow
                    v-else
                    label="检查更新"
                    description="在 internal/config/config.go 配置 UpdateManifestURL（更新清单地址，推荐）或 UpdateRepo（GitHub 仓库）后启用自动更新。"
                >
                    <Tag>未配置更新源</Tag>
                </SettingRow>
            </SettingCard>

        </div>
    </PageContainer>
</template>

<style scoped>

.settings-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
}

/* 分段选择器 */
.segmented {
    display: flex;
    gap: 2px;
    padding: 2px;
    border: 1px solid var(--border-default);
    border-radius: 6px;
}

.segment-btn {
    padding: 3px 12px;
    border: none;
    border-radius: 4px;
    background: transparent;
    color: var(--text-secondary);
    font-size: 12px;
    cursor: pointer;
    transition: background-color 0.15s, color 0.15s;
}

.segment-btn:hover {
    color: var(--text-primary);
}

.segment-btn.active {
    background-color: var(--brand-subtle);
    color: var(--brand);
    font-weight: 500;
}

.about-value {
    font-size: 13px;
    color: var(--text-secondary);
}

.update-area {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 6px;
}

.update-actions {
    display: flex;
    gap: 8px;
}

.update-notes {
    max-width: 360px;
    margin: 0;
    font-size: 12px;
    color: var(--text-secondary);
    white-space: pre-wrap;
}

</style>
