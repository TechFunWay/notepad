import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { checkSetupRequired } from '@/utils/setupStatus'
import { homePathFor, readHomePage } from '@/stores/preferences-storage'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/LoginView.vue')
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/RegisterView.vue')
  },
  {
    path: '/forgot-password',
    name: 'ForgotPassword',
    component: () => import('@/views/ForgotPasswordView.vue')
  },
  {
    path: '/fnos-auth-callback',
    name: 'FnOSAuthCallback',
    component: () => import('@/views/FnOSAuthCallbackView.vue')
  },
  {
    path: '/',
    component: () => import('@/layouts/MainLayout.vue'),
    meta: { requiresAuth: true },
    children: [
      {
        path: '',
        // 根路径按个人偏好进入「全部笔记」（默认）或「写作工作台」。
        // 旧版带 note_id 的链接仍可直接打开对应笔记。
        redirect: to => {
          if (to.query.note_id) return { path: '/workspace', query: to.query }
          return { path: homePathFor(readHomePage(localStorage)), query: to.query }
        }
      },
      {
        path: 'workspace',
        name: 'Workspace',
        component: () => import('@/views/NotesView.vue')
      },
      {
        path: 'notes-list',
        name: 'NotesList',
        component: () => import('@/views/NotesListView.vue')
      },
      {
        path: 'profile',
        name: 'Profile',
        component: () => import('@/views/ProfileView.vue')
      },
      {
        path: 'admin/users',
        name: 'AdminUsers',
        component: () => import('@/views/admin/UsersView.vue'),
        meta: { requiresAdmin: true }
      },
      {
        path: 'admin/configs',
        name: 'AdminConfigs',
        component: () => import('@/views/admin/ConfigView.vue'),
        meta: { requiresAdmin: true }
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  const requiresAuth = to.matched.some(record => record.meta.requiresAuth)
  const shouldCheckSetup =
    requiresAuth ||
    to.path === '/login' ||
    to.path === '/register'

  if (shouldCheckSetup) {
    try {
      const needsSetup = await checkSetupRequired()
      if (needsSetup) {
        // 新数据库与浏览器中残留的旧令牌不能同时成立，否则会在 / 和
        // /register 之间循环跳转。初始化模式下以服务端状态为准。
        auth.clearAuth()
        if (to.path !== '/register' || to.query.setup !== 'true') {
          return {
            path: '/register',
            query: { setup: 'true' },
            replace: true
          }
        }
        return true
      }
    } catch (e) {
      // API 暂时不可用时交给目标页面展示，不制造重定向循环。
    }
  }

  if (requiresAuth && !auth.isAuthenticated) return '/login'
  if (to.meta.requiresAdmin && !auth.isAdmin) return '/'
  if ((to.path === '/login' || to.path === '/register') && auth.isAuthenticated) return '/'

  return true
})

export default router
