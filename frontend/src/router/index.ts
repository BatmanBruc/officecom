import { createRouter, createWebHistory } from 'vue-router'
import { handleHotUpdate, routes } from 'vue-router/auto-routes'

import { sectionForPath } from '@/constants/sections'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 }),
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()

  if (auth.isAuthenticated) {
    try {
      await auth.loadProfile()
    } catch {
      // Если профиль не обновился, используем данные текущей сессии.
    }
  }

  if (to.meta.requiresAuth && !auth.isAuthenticated) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }

  if (to.meta.guestOnly && auth.isAuthenticated) {
    return auth.homePath
  }

  if (to.meta.roles?.length && (!auth.role || !to.meta.roles.includes(auth.role))) {
    return auth.isAuthenticated ? auth.homePath : { name: 'login' }
  }

  const section = sectionForPath(to.path)
  if (
    auth.isAuthenticated &&
    auth.role !== 'client' &&
    section &&
    !auth.canAccessSection(section)
  ) {
    return auth.homePath !== to.fullPath ? auth.homePath : '/profile'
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
