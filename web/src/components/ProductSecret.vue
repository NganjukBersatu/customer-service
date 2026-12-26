<script setup lang="ts">
import { ref, watch } from 'vue'
import AppIcon from './AppIcon.vue'
import { errorMessage } from '../lib/api'
import { rotateProductSecret } from '../lib/products'

const props = defineProps<{ productId: string }>()

const secret = ref('')
const error = ref('')
const busy = ref(false)
const copied = ref(false)
const confirmDialog = ref<HTMLDialogElement | null>(null)

// Pindah produk: rahasia yang tampil harus hilang.
watch(
  () => props.productId,
  () => {
    secret.value = ''
    error.value = ''
    copied.value = false
  },
)

async function rotate() {
  confirmDialog.value?.close()
  busy.value = true
  error.value = ''
  copied.value = false
  const id = props.productId
  try {
    const result = await rotateProductSecret(id)
    if (id === props.productId) secret.value = result
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    busy.value = false
  }
}

async function copy() {
  try {
    await navigator.clipboard.writeText(secret.value)
    copied.value = true
  } catch {
    error.value = 'Gagal menyalin. Salin secara manual.'
  }
}
</script>

<template>
  <section class="card">
    <h2>Rahasia sambungan</h2>
    <p class="muted">
      Dipakai server produk klien untuk menandatangani identitas pengguna. Hanya ditampilkan sekali.
    </p>

    <div v-if="secret" class="secret">
      <code>{{ secret }}</code>
      <button class="btn" type="button" @click="copy">
        <AppIcon :name="copied ? 'check' : 'copy'" />{{ copied ? 'Tersalin' : 'Salin' }}
      </button>
    </div>
    <p v-if="error" class="err" role="alert">{{ error }}</p>

    <button class="btn" type="button" :disabled="busy" @click="confirmDialog?.showModal()">
      {{ busy ? 'Membuat...' : 'Buat rahasia baru' }}
    </button>

    <dialog ref="confirmDialog" aria-labelledby="secret-title">
      <h2 id="secret-title">Buat rahasia baru?</h2>
      <p>
        Rahasia lama langsung tidak berlaku dan semua pengguna produk ini harus membuka Bantuan
        lagi. Server produk klien harus diisi rahasia yang baru.
      </p>
      <div class="actions">
        <button class="btn" type="button" @click="confirmDialog?.close()">Batal</button>
        <button class="btn primary" type="button" @click="rotate">Ya, buat baru</button>
      </div>
    </dialog>
  </section>
</template>

<style scoped>
h2 {
  margin: 0 0 8px;
  font-size: 16px;
}

.secret {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  margin: 12px 0;
  padding: 8px 12px;
  border: 1px solid var(--line);
  border-radius: 8px;
}

code {
  min-width: 0;
  overflow-wrap: anywhere;
  font-family: ui-monospace, Consolas, monospace;
}

.err {
  color: var(--danger);
}

dialog {
  width: calc(100% - 32px);
  max-width: 400px;
  padding: 20px;
  border: 1px solid var(--line);
  border-radius: 12px;
  color: var(--text);
}

dialog::backdrop {
  background: rgba(23, 36, 45, 0.5);
}

.actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-top: 20px;
}
</style>