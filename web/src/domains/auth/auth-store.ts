import { defineStore } from 'pinia'
import { ref } from 'vue'
import { changePassword, fetchMe, login, logout, updateUsername, type AuthUser } from './auth-api'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<AuthUser | null>(null)
  const checked = ref(false)

  // Dipanggil sekali saat halaman dibuka: cek apakah cookie sesi masih berlaku.
  async function restore(): Promise<void> {
    if (checked.value) return
    try {
      user.value = (await fetchMe()).user
    } catch {
      user.value = null
    } finally {
      checked.value = true
    }
  }

  async function signIn(username: string, password: string): Promise<void> {
    user.value = (await login(username, password)).user
    checked.value = true
  }

  async function signOut(): Promise<void> {
    await logout()
    clear()
  }

  async function saveUsername(username: string): Promise<void> {
    user.value = (await updateUsername(username)).user
  }

  async function savePassword(currentPassword: string, newPassword: string): Promise<void> {
    await changePassword(currentPassword, newPassword)
  }

  function clear(): void {
    user.value = null
    checked.value = true
  }

  return { user, restore, signIn, signOut, saveUsername, savePassword, clear }
})
