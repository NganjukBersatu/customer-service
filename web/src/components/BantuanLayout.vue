<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from './AppIcon.vue'
import { ApiError } from '../lib/api'
import {
  fetchHelpProduct,
  helpProductKey,
  type HelpProduct,
} from '../domains/bantuan/bantuan-api'
import { helpUnread, refreshHelpUnread } from '../domains/bantuan/bantuan-unread'
import { BANTUAN_TEXT as T } from '../domains/bantuan/bantuan-text'
import '../assets/bantuan.css'

const route = useRoute()
const code = computed(() => String(route.params.code))
const product = ref<HelpProduct | null>(null)
const state = ref<'loading' | 'ready' | 'notfound' | 'failed'>('loading')

// Anak halaman hanya dirender setelah produk siap, jadi nilainya pasti ada.
provide(helpProductKey, product as unknown as typeof product & { value: HelpProduct })

// Tombol "Kembali ke aplikasi" hanya muncul bila halaman dibuka dari aplikasi lain.
const backUrl =
  document.referrer && !document.referrer.startsWith(window.location.origin)
    ? document.referrer
    : ''

async function load() {
  state.value = 'loading'
  helpUnread.value = 0
  try {
    product.value = await fetchHelpProduct(code.value)
    state.value = 'ready'
    void refreshHelpUnread(code.value)
  } catch (e) {
    state.value = e instanceof ApiError && e.status === 404 ? 'notfound' : 'failed'
  }
}

// Cek notifikasi baru tiap 15 detik.
let poll: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  poll = setInterval(() => {
    if (state.value === 'ready') void refreshHelpUnread(code.value)
  }, 15000)
})
onBeforeUnmount(() => clearInterval(poll))

watch(code, load, { immediate: true })
</script>

<template>
  <div class="bantuan">
    <header v-if="state === 'ready' && product" class="bn-head">
      <div class="bn-wrap">
        <div class="bn-row">
          <div class="bn-prod">
            <div class="bn-ic" aria-hidden="true">{{ product.name.charAt(0).toUpperCase() }}</div>
            <div>
              <small class="muted">{{ T.help }}</small>
              <b>{{ product.name }}</b>
            </div>
          </div>
          <a v-if="backUrl" class="btn" :href="backUrl">
            <AppIcon name="arrow-left" />{{ T.backToApp }}
          </a>
        </div>
        <nav class="bn-tabs" :aria-label="T.menuLabel">
          <RouterLink :to="{ name: 'bantuan-buat', params: { code } }">
            <AppIcon name="square-pen" /><span>{{ T.tabCreate }}</span>
          </RouterLink>
          <RouterLink :to="{ name: 'bantuan-daftar', params: { code } }">
            <AppIcon name="history" /><span>{{ T.tabList }}</span>
          </RouterLink>
          <RouterLink :to="{ name: 'bantuan-riwayat', params: { code } }">
            <AppIcon name="inbox" /><span>{{ T.tabHistory }}</span>
          </RouterLink>
          <RouterLink :to="{ name: 'bantuan-notifikasi', params: { code } }">
            <AppIcon name="bell" /><span>{{ T.tabNotif }}</span>
            <span v-if="helpUnread" class="bn-badge">{{ helpUnread }}</span>
          </RouterLink>
        </nav>
      </div>
    </header>

    <main class="bn-wrap bn-main">
      <RouterView v-if="state === 'ready'" :key="String(route.name)" />
      <div v-else-if="state === 'loading'" class="banner in-progress" role="status">
        <span class="spin"><AppIcon name="loader" /></span>
        <span>{{ T.loadingProduct }}</span>
      </div>
      <div v-else-if="state === 'notfound'" class="card">
        <p>
          <b>{{ T.notFoundTitle }}</b>
        </p>
        <p class="muted">{{ T.notFoundHint }}</p>
      </div>
      <div v-else class="banner rejected" role="alert">
        <AppIcon name="circle-alert" />
        <span>{{ T.productFailed }}</span>
        <button type="button" class="btn" @click="load">{{ T.retry }}</button>
      </div>
    </main>
  </div>
</template>