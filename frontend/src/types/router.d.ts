import 'vue-router'
import type { Role } from '@/types'

export {}

declare module 'vue-router' {
  interface RouteMeta {
    layout?: 'app' | 'auth' | 'blank'
    requiresAuth?: boolean
    guestOnly?: boolean
    roles?: Role[]
    title?: string
  }
}
