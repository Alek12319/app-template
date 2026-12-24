import { createMemoryHistory, createRouter } from 'vue-router'

import HomeView from '../components/HomeView.vue'

const routes = [
    {
        path: '/',
        component: HomeView,
        redirect: { name: 'dashboard' },
        children: [
            {
                path: 'dashboard',
                name: 'dashboard',
                component: () => import('../views/DashboardView.vue'),
            },
            {
                path: 'projects/list',
                name: 'projects-list',
                component: () => import('../views/ProjectListView.vue'),
            },
            {
                path: 'projects/archived',
                name: 'projects-archived',
                component: () => import('../views/ProjectArchivedView.vue'),
            },
            {
                path: 'icons',
                name: 'icons',
                component: () => import('../views/IconBrowserView.vue'),
            },
            {
                path: 'controls',
                name: 'controls',
                component: () => import('../views/ControlsView.vue'),
            },
            {
                path: 'stream',
                name: 'stream',
                component: () => import('../views/StreamView.vue'),
            },
            {
                path: 'remote',
                name: 'remote',
                component: () => import('../views/RemoteView.vue'),
            },
            {
                // :name? 可选参数：无参数时 DocsView 会重定向到第一篇文档
                path: 'docs/:name?',
                name: 'docs',
                component: () => import('../views/DocsView.vue'),
            },
            {
                path: 'settings',
                name: 'settings',
                component: () => import('../views/SettingsView.vue'),
            },
        ],
    },
]

const router = createRouter({
    history: createMemoryHistory(),
    routes,
})

export default router
