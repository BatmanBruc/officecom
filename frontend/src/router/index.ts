import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'

import { useAuthStore } from '@/stores/auth'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'login',
    component: () => import('@/views/LoginView.vue'),
    meta: { layout: 'auth', guestOnly: true, title: 'Вход' },
  },
  {
    path: '/register',
    name: 'register',
    component: () => import('@/views/RegisterView.vue'),
    meta: { layout: 'auth', guestOnly: true, title: 'Регистрация' },
  },
  {
    path: '/',
    name: 'home',
    redirect: () => {
      const auth = useAuthStore()
      return auth.isAuthenticated ? { name: 'orders' } : { name: 'login' }
    },
  },
  {
    path: '/orders',
    name: 'orders',
    component: () => import('@/views/OrdersView.vue'),
    meta: { layout: 'app', requiresAuth: true, title: 'Заказы' },
  },
  {
    path: '/orders/new',
    name: 'order-new',
    component: () => import('@/views/NewOrderView.vue'),
    meta: {
      layout: 'app',
      requiresAuth: true,
      roles: ['client', 'manager', 'admin'],
      title: 'Новый заказ',
    },
  },
  {
    path: '/orders/:id',
    name: 'order-detail',
    component: () => import('@/views/OrderDetailView.vue'),
    props: true,
    meta: { layout: 'app', requiresAuth: true, title: 'Заказ' },
  },
  {
    path: '/catalog',
    name: 'catalog',
    component: () => import('@/views/CatalogView.vue'),
    meta: { layout: 'app', requiresAuth: true, roles: ['manager', 'admin'], title: 'Каталог услуг' },
  },
  {
    path: '/team',
    name: 'team',
    component: () => import('@/views/TeamView.vue'),
    meta: { layout: 'app', requiresAuth: true, roles: ['manager', 'admin'], title: 'Команда' },
  },
  {
    path: '/users',
    name: 'users',
    component: () => import('@/views/UsersView.vue'),
    meta: { layout: 'app', requiresAuth: true, roles: ['manager', 'admin'], title: 'Пользователи' },
  },
  {
    path: '/profile',
    name: 'profile',
    component: () => import('@/views/ProfileView.vue'),
    meta: { layout: 'app', requiresAuth: true, title: 'Профиль' },
  },
  {
    path: '/order/:token',
    name: 'public-order',
    component: () => import('@/views/PublicOrderView.vue'),
    props: true,
    meta: { layout: 'blank', title: 'Статус заказа' },
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'not-found',
    component: () => import('@/views/NotFoundView.vue'),
    meta: { layout: 'blank', title: 'Страница не найдена' },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 }),
})

router.beforeEach((to) => {
  const auth = useAuthStore()

  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }

  if (to.meta.guestOnly && auth.isAuthenticated) {
    return { name: 'orders' }
  }

  if (to.meta.roles?.length && (!auth.role || !to.meta.roles.includes(auth.role))) {
    return { name: 'orders' }
  }

  return true
})

router.afterEach((to) => {
  document.title = to.meta.title ? `${to.meta.title} — OfficeCom` : 'OfficeCom'
})

export default router
