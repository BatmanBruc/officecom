<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import AppBrand from '@/components/ui/AppBrand.vue'
import AppButton from '@/components/ui/AppButton.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import { ROLE_LABELS } from '@/constants/roles'
import type { SectionKey } from '@/constants/sections'
import { useAuthStore } from '@/stores/auth'
import type { IconName } from '@/types/ui'

interface NavItem {
  label: string
  to: string
  icon: IconName
  section?: SectionKey
}

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const showSidebar = computed(() => auth.role !== null)
const contentRef = ref<HTMLElement | null>(null)
const mobileNavRef = ref<HTMLElement | null>(null)

const showMobileNavigation = true

const allNavItems = computed<NavItem[]>(() => {
  switch (auth.role) {
    case 'manager':
      return [
        { label: 'Заказы', to: '/orders', icon: 'orders', section: 'orders' },
        { label: 'Задачи', to: '/tasks', icon: 'orders', section: 'tasks' },
        { label: 'Типы задач', to: '/task-types', icon: 'orders', section: 'task_types' },
        { label: 'Оборудование', to: '/equipment', icon: 'catalog', section: 'equipment' },
        { label: 'Экземпляры', to: '/equipment-exemplars', icon: 'catalog', section: 'equipment_exemplars' },
        { label: 'Типы оборудования и товаров', to: '/equipment-types', icon: 'catalog', section: 'equipment_types' },
        { label: 'Справочники', to: '/dictionaries', icon: 'catalog', section: 'dictionaries' },
        { label: 'Товары', to: '/products', icon: 'catalog', section: 'products' },
      ]
    case 'engineer':
      return [
        { label: 'Заказы', to: '/orders', icon: 'orders', section: 'orders' },
        { label: 'Задачи', to: '/tasks', icon: 'orders', section: 'tasks' },
        { label: 'Оборудование', to: '/equipment', icon: 'catalog', section: 'equipment' },
        { label: 'Экземпляры', to: '/equipment-exemplars', icon: 'catalog', section: 'equipment_exemplars' },
      ]
    case 'admin':
      return [
        { label: 'Заказы', to: '/orders', icon: 'orders', section: 'orders' },
        { label: 'Задачи', to: '/tasks', icon: 'orders', section: 'tasks' },
        { label: 'Общие задачи', to: '/tasks?type=ordinary', icon: 'orders', section: 'tasks' },
        { label: 'Типы задач', to: '/task-types', icon: 'orders', section: 'task_types' },
        { label: 'Каталог', to: '/catalog', icon: 'catalog', section: 'catalog' },
        { label: 'Оборудование', to: '/equipment', icon: 'catalog', section: 'equipment' },
        { label: 'Экземпляры', to: '/equipment-exemplars', icon: 'catalog', section: 'equipment_exemplars' },
        { label: 'Склад', to: '/warehouse', icon: 'catalog', section: 'warehouse' },
        { label: 'Типы оборудования и товаров', to: '/equipment-types', icon: 'catalog', section: 'equipment_types' },
        { label: 'Справочники', to: '/dictionaries', icon: 'catalog', section: 'dictionaries' },
        { label: 'Товары', to: '/products', icon: 'catalog', section: 'products' },
        { label: 'Команда', to: '/team', icon: 'team', section: 'team' },
        { label: 'Пользователи', to: '/users', icon: 'shield', section: 'users' },
      ]
    case 'client':
      return [
        { label: 'Мои заказы', to: '/orders', icon: 'orders', section: 'orders' },
        { label: 'Новый заказ', to: '/orders/new', icon: 'plus', section: 'orders' },
      ]
    default:
      return []
  }
})

const navItems = computed<NavItem[]>(() =>
  allNavItems.value.filter(
    (item) => !item.section || auth.canAccessSection(item.section),
  ),
)

const mobileItems = computed<NavItem[]>(() => [
  ...navItems.value,
  { label: 'Профиль', to: '/profile', icon: 'user' },
])

function isActive(item: NavItem): boolean {
  if (item.to === '/orders') {
    const hasNewOrderItem = navItems.value.some((entry) => entry.to === '/orders/new')
    return (
      route.path === '/orders' ||
      (route.path.startsWith('/orders/') &&
        (route.path !== '/orders/new' || !hasNewOrderItem))
    )
  }
  if (item.to === '/tasks?type=ordinary') {
    return route.path === '/tasks' && String(route.query.type ?? '') === 'ordinary'
  }
  if (item.to === '/tasks') {
    return route.path.startsWith('/tasks') && String(route.query.type ?? '') !== 'ordinary'
  }
  return route.path === item.to || route.path.startsWith(`${item.to}/`)
}

async function onLogout(): Promise<void> {
  await auth.logout()
  await router.replace({ name: 'login' })
}

function goBack(): void {
  window.history.back()
}

function scrollActiveMobileItem(): void {
  const container = mobileNavRef.value
  const active = container?.querySelector<HTMLElement>('[data-active="true"]')
  if (!container || !active) return
  const containerRect = container.getBoundingClientRect()
  const activeRect = active.getBoundingClientRect()
  const target =
    container.scrollLeft +
    activeRect.left -
    containerRect.left -
    (container.clientWidth - activeRect.width) / 2
  container.scrollTo({ left: Math.max(0, target), behavior: 'smooth' })
}

watch(
  () => route.fullPath,
  async () => {
    contentRef.value?.scrollTo({ top: 0 })
    await nextTick()
    scrollActiveMobileItem()
  },
)

onMounted(() => {
  void nextTick().then(scrollActiveMobileItem)
})
</script>

<template>
  <div class="flex h-dvh flex-col overflow-hidden bg-slate-50 lg:block lg:h-auto lg:min-h-dvh lg:overflow-visible">
    <!-- Десктопная навигация -->
    <aside
      v-if="showSidebar"
      class="fixed inset-y-0 left-0 z-30 hidden w-64 flex-col border-r border-slate-200 bg-white lg:flex"
    >
      <div class="flex h-20 items-center px-6">
        <AppBrand />
      </div>

      <nav class="flex-1 space-y-1 px-3 py-4" aria-label="Основная навигация">
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition"
          :class="
            isActive(item)
              ? '!bg-transparent !text-brand-600 font-semibold !no-underline'
              : 'text-slate-600 hover:bg-slate-50 hover:text-slate-900'
          "
        >
          <AppIcon :name="item.icon" class="size-5" />
          {{ item.label }}
        </RouterLink>
      </nav>

      <div class="border-t border-slate-200 p-3">
        <RouterLink
          to="/profile"
          class="flex items-center gap-3 rounded-xl p-2 transition hover:bg-slate-50"
        >
          <span
            class="flex size-9 shrink-0 items-center justify-center rounded-full bg-brand-100 text-xs font-semibold text-brand-700"
          >
            {{ auth.initials }}
          </span>
          <span class="min-w-0 flex-1">
            <span class="block truncate text-sm font-medium text-slate-900">
              {{ auth.displayName }}
            </span>
            <span class="mt-0.5 flex items-center gap-1.5 text-xs text-slate-500">
              {{ auth.role ? ROLE_LABELS[auth.role] : 'Гость' }}
            </span>
          </span>
        </RouterLink>

        <a-button
          type="text"
          block
          class="!mt-1 !flex !h-auto !items-center !justify-start !gap-3 !px-3 !py-2 !text-sm !font-medium !text-slate-500 hover:!bg-slate-50 hover:!text-slate-900"
          @click="onLogout"
        >
        <template #icon><AppIcon name="logout" class="size-5" /></template>
          Выйти
        </a-button>
      </div>
    </aside>

    <div
      ref="contentRef"
      class="min-h-0 flex-1 overflow-y-auto overscroll-y-contain lg:overflow-visible"
      :class="showSidebar ? 'lg:pl-64' : ''"
    >
      <main
        class="mx-auto w-full max-w-6xl px-4 pb-6 pt-3 sm:px-6 lg:px-8 lg:pb-12 lg:pt-10"
      >
        <div class="mb-3">
          <AppButton size="sm" variant="ghost" @click="goBack">
            <template #icon><AppIcon name="arrow-left" class="size-4" /></template>
            Назад
          </AppButton>
        </div>
        <slot />
      </main>
    </div>

    <!-- Нижняя мобильная навигация -->
    <nav
      v-if="showMobileNavigation"
      class="safe-bottom z-30 shrink-0 overflow-hidden border-t border-slate-200 bg-white/95 backdrop-blur lg:hidden"
      aria-label="Нижняя навигация"
    >
      <div
        ref="mobileNavRef"
        class="no-scrollbar flex touch-pan-x overflow-x-auto overflow-y-hidden"
      >
        <RouterLink
          v-for="item in mobileItems"
          :key="item.to"
          :to="item.to"
          class="flex min-w-[4.5rem] flex-1 flex-col items-center gap-1 rounded-xl px-2 py-2.5 text-[11px] font-medium leading-tight transition"
          :class="
            isActive(item)
              ? '!bg-transparent !text-brand-600 font-semibold !no-underline'
              : 'text-slate-500 hover:bg-slate-50 hover:text-slate-900'
          "
          :data-active="isActive(item) ? 'true' : undefined"
          :aria-current="isActive(item) ? 'page' : undefined"
        >
          <AppIcon :name="item.icon" class="size-5 shrink-0" />
          <span class="line-clamp-2 text-center">{{ item.label }}</span>
        </RouterLink>
      </div>
    </nav>
  </div>
</template>
