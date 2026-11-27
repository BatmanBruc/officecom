import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { authApi } from '@/api/auth'
import {
  clearSession,
  getAccessToken,
  getRefreshToken,
  getStoredUser,
  saveSession,
} from '@/api/session'
import type { AuthSession, LoginPayload, RegisterPayload, Role, User } from '@/types'
import { formatPersonName, personInitials } from '@/utils/format'

const storedUser = getStoredUser()
const storedToken = getAccessToken()
const initialUser = storedUser && storedToken ? storedUser : null

if (!initialUser) {
  clearSession()
}

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(initialUser)
  const accessToken = ref<string | null>(initialUser ? storedToken : null)
  const loading = ref(false)

  const isAuthenticated = computed(() => Boolean(user.value && accessToken.value))
  const role = computed<Role | null>(() => user.value?.role ?? null)
  const displayName = computed(() => formatPersonName(user.value) || 'Гость')
  const initials = computed(() => personInitials(user.value))

  function applySession(session: AuthSession): void {
    accessToken.value = session.access_token
    user.value = session.user
    saveSession(session)
  }

  async function login(payload: LoginPayload): Promise<void> {
    loading.value = true
    try {
      applySession(await authApi.login(payload))
    } finally {
      loading.value = false
    }
  }

  async function register(payload: RegisterPayload): Promise<void> {
    loading.value = true
    try {
      applySession(await authApi.register(payload))
    } finally {
      loading.value = false
    }
  }

  async function refreshSession(): Promise<void> {
    const refreshToken = getRefreshToken()
    if (!refreshToken) throw new Error('Нет refresh-токена')
    applySession(await authApi.refresh(refreshToken))
  }

  async function logout(): Promise<void> {
    const refreshToken = getRefreshToken()

    accessToken.value = null
    user.value = null
    clearSession()

    if (refreshToken) {
      // Отзыв refresh-токена не должен мешать выйти локально.
      void authApi.logout(refreshToken).catch(() => undefined)
    }
  }

  return {
    user,
    accessToken,
    loading,
    isAuthenticated,
    role,
    displayName,
    initials,
    login,
    register,
    refreshSession,
    logout,
  }
})
