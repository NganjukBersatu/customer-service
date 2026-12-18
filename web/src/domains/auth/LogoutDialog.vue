<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { errorMessage } from '../../lib/api'
import { useAuthStore } from './auth-store'
import { authText } from './auth-text'

const router = useRouter()
const auth = useAuthStore()

const dialog = ref<HTMLDialogElement | null>(null)
const busy = ref(false)
const error = ref('')

function open() {
  error.value = ''
  dialog.value?.showModal()
}

function close() {
  dialog.value?.close()
}

async function confirm() {
  if (busy.value) return
  busy.value = true
  error.value = ''
  try {
    await auth.signOut()
    close()
    await router.replace({ name: 'login' })
  } catch (e) {
    // Sesi di server belum tentu tercabut, jadi tetap di halaman ini dan beri tahu pengguna.
    error.value = errorMessage(e)
  } finally {
    busy.value = false
  }
}

defineExpose({ open })
</script>

<template>
  <dialog ref="dialog" aria-labelledby="logout-title">
    <h2 id="logout-title">{{ authText.logoutTitle }}</h2>
    <p>{{ authText.logoutMessage }}</p>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <div class="actions">
      <button class="btn" type="button" @click="close">{{ authText.cancel }}</button>
      <button class="btn primary" type="button" :disabled="busy" @click="confirm">
        {{ authText.logoutConfirm }}
      </button>
    </div>
  </dialog>
</template>

<style scoped>
dialog {
  border: 1px solid var(--line);
  border-radius: 12px;
  padding: 20px;
  width: calc(100% - 32px);
  max-width: 400px;
  background: var(--surface);
  color: var(--text);
}

dialog::backdrop {
  background: color-mix(in srgb, var(--text) 50%, transparent);
}

h2 {
  margin: 0 0 12px;
  font-size: 16px;
}

p {
  margin: 0;
}

.error {
  margin-top: 8px;
  color: var(--danger);
  font-size: 12px;
}

.actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-top: 20px;
}

.actions .btn {
  width: 100%;
  min-width: 0;
  white-space: nowrap;
}
</style>