import { createRouter, createWebHistory } from 'vue-router'
import { handleHotUpdate, routes } from 'vue-router/auto-routes'

import { useAuthStore } from '@/stores/auth'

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
    return auth.role === 'engineer' ? { name: 'tasks' } : { name: 'orders' }
  }

  if (to.meta.roles?.length && (!auth.role || !to.meta.roles.includes(auth.role))) {
    return auth.role === 'engineer' ? { name: 'tasks' } : { name: 'orders' }
  }

  return true
})

router.afterEach((to) => {
  const title =
    to.name === 'tasks' && to.query.type === 'ordinary'
      ? 'Общие задачи'
      : to.meta.title
  document.title = title ? `${title} — OfficeCom` : 'OfficeCom'
})

if (import.meta.hot) {
  handleHotUpdate(router)
}

export default router
