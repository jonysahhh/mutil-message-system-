import { createRouter, createWebHistory } from 'vue-router'
import Layout from '@/layout/index.vue'

const routes = [
  {
    path: '/',
    component: Layout,
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: {
          title: '仪表盘',
          icon: 'House',
          affix: true
        }
      },
      {
        path: 'messages',
        name: 'Messages',
        component: () => import('@/views/messages/index.vue'),
        meta: {
          title: '消息管理',
          icon: 'Message'
        }
      },
      {
        path: 'messages/:id',
        name: 'MessageDetail',
        component: () => import('@/views/messages/detail.vue'),
        meta: {
          title: '消息详情',
          hidden: true
        }
      },
      {
        path: 'messages/send',
        name: 'MessageSend',
        component: () => import('@/views/messages/send.vue'),
        meta: {
          title: '发送消息',
          hidden: true
        }
      },
      {
        path: 'messages/batch-send',
        name: 'MessageBatchSend',
        component: () => import('@/views/messages/batch-send.vue'),
        meta: {
          title: '批量发送',
          hidden: true
        }
      },
      {
        path: 'messages/import',
        name: 'MessageImport',
        component: () => import('@/views/messages/import.vue'),
        meta: {
          title: '消息导入',
          hidden: true
        }
      },
      {
        path: 'routing',
        name: 'Routing',
        component: () => import('@/views/routing/index.vue'),
        meta: {
          title: '路由配置',
          icon: 'Guide'
        }
      },
      {
        path: 'channels',
        name: 'Channels',
        component: () => import('@/views/channels/index.vue'),
        meta: {
          title: '渠道管理',
          icon: 'Connection'
        }
      },
      {
        path: 'templates',
        name: 'Templates',
        component: () => import('@/views/templates/index.vue'),
        meta: {
          title: '模板管理',
          icon: 'Document'
        }
      },
      {
        path: 'monitoring',
        name: 'Monitoring',
        component: () => import('@/views/monitoring/index.vue'),
        meta: {
          title: '监控中心',
          icon: 'Monitor'
        }
      },
      {
        path: 'settings',
        name: 'Settings',
        component: () => import('@/views/settings/index.vue'),
        meta: {
          title: '系统设置',
          icon: 'Setting'
        }
      }
    ]
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: {
      title: '登录',
      hidden: true
    }
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/error/404.vue'),
    meta: {
      title: '页面不存在',
      hidden: true
    }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, savedPosition) {
    if (savedPosition) {
      return savedPosition
    } else {
      return { top: 0 }
    }
  }
})

// 路由守卫
router.beforeEach((to, from, next) => {
  // 设置页面标题
  if (to.meta.title) {
    document.title = `${to.meta.title} - 多渠道消息转发系统`
  }
  next()
})

export default router
