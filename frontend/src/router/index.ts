import { createRouter, createWebHashHistory } from 'vue-router'

export const Layout = () => import('@/layout/Layout.vue')

// ⚠️ 注意：meta.title 存储的是 i18n key，不要在模块顶层调用 useI18n().t()
// useTitle 会在路由切换时延迟解析翻译
const routes = [
  {
    path: '',
    component: Layout,
    redirect: '/home',
    children: [
      {
        path: '/home',
        component: () => import('@/views/home/index.vue'),
        name: 'Home',
        meta: { title: 'router.home' }
      },
      {
        path: '/about',
        component: () => import('@/views/about/index.vue'),
        name: 'About',
        meta: { title: 'router.about' }
      },
      {
        path: '/setting',
        component: () => import('@/views/setting/index.vue'),
        name: 'Setting',
        meta: { title: 'router.setting' }
      },
      {
        path: '/demo',
        component: () => import('@/views/demo/index.vue'),
        name: 'Demo',
        meta: { title: 'router.demo' }
      }
    ]
  }
]

export const router = createRouter({ history: createWebHashHistory(), routes })
