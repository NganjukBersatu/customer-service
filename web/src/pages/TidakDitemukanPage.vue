<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import GambarBingung from '../components/GambarBingung.vue'
import { useAuthStore } from '../domains/auth/auth-store'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const hasPrevious = window.history.length > 1
const code = /^\/bantuan\/([^/]+)/.exec(route.path)?.[1]

// Tujuan bila tidak ada halaman sebelumnya. Klien tidak diarahkan ke login CS.
const target = auth.user
  ? { label: 'Ke Dashboard', to: '/cs/dashboard' }
  : code
    ? { label: 'Ke daftar aduan', to: `/bantuan/${code}/daftar` }
    : null
</script>

<template>
  <main class="nf">
    <GambarBingung />

    <h1>Waduh!</h1>
    <p><b>Halaman tidak ditemukan</b></p>
    <p class="nf-hint">
      Alamat yang dibuka salah atau sudah tidak ada.
      <template v-if="!hasPrevious && !target">Silakan buka lagi dari aplikasi Anda.</template>
    </p>

    <button v-if="hasPrevious" type="button" class="btn primary" @click="router.back()">
      Kembali
    </button>
    <RouterLink v-else-if="target" class="btn primary" :to="target.to">{{ target.label }}</RouterLink>
  </main>
</template>

<style scoped>
.nf {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 24px 16px;
  text-align: center;
}

.nf p {
  margin: 0;
}

.nf-hint {
  max-width: 360px;
  color: var(--muted);
}

.nf .btn {
  margin-top: 16px;
  text-decoration: none;
}
</style>