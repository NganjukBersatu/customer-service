<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, provide, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppIcon from './AppIcon.vue'
import GambarBingung from './GambarBingung.vue'
import { ApiError } from '../lib/api'
import {
  fetchHelpProduct,
  helpProductKey,
  type HelpProduct,
} from '../domains/bantuan/bantuan-api'
import { resumeHelpSession, startHelpSession, tokenFromHash } from '../domains/bantuan/bantuan-session'
import { helpExpired, helpNotFound, helpUnread, refreshHelpUnread } from '../domains/bantuan/bantuan-unread'
import { BANTUAN_TEXT as T } from '../domains/bantuan/bantuan-text'
import '../assets/bantuan.css'

const route = useRoute()
const router = useRouter()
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

const hasPrevious = window.history.length > 1

async function load() {
  state.value = 'loading'
  helpUnread.value = 0
  helpExpired.value = false
  helpNotFound.value = false
  try {
    product.value = await fetchHelpProduct(code.value)
    const token = tokenFromHash(route.hash)
    if (token) {
      try {
        await startHelpSession(code.value, token)
      } catch (e) {
        // Token ditolak: sesi lama sudah dicabut server, halaman meminta dibuka lagi dari aplikasi.
        if (!(e instanceof ApiError && e.status === 401)) throw e
      }
      // Token dihapus dari alamat supaya tidak tersimpan di riwayat atau ikut tersalin.
      // Baru sesudah dijawab server, supaya Coba lagi tetap menukar token, bukan memakai sesi lama.
      await router.replace({ path: route.path, query: route.query, hash: '' })
    }
    // Token yang ditolak mencabut sesi, jadi resume menjawab 401 dan halaman meminta dibuka lagi.
    if (!token) await resumeHelpSession(code.value)
    await refreshHelpUnread(code.value)
    state.value = 'ready'
  } catch (e) {
    state.value = e instanceof ApiError && e.status === 404 ? 'notfound' : 'failed'
    helpNotFound.value = state.value === 'notfound'
  }
}

// Cek notifikasi baru tiap 15 detik, dan begitu tab dilihat lagi.
function check() {
  if (state.value === 'ready' && !helpExpired.value && !document.hidden) {
    void refreshHelpUnread(code.value)
  }
}
let poll: ReturnType<typeof setInterval> | undefined
onMounted(() => {
  poll = setInterval(check, 15000)
  document.addEventListener('visibilitychange', check)
})
onBeforeUnmount(() => {
  clearInterval(poll)
  document.removeEventListener('visibilitychange', check)
})

watch(code, load, { immediate: true })
// Tautan baru di tab yang sama hanya mengubah bagian #, jadi dipantau terpisah.
watch(
  () => tokenFromHash(route.hash),
  (token) => {
    if (token) void load()
  },
)
</script>

<template>
  <div class="bantuan">
    <header v-if="state === 'ready' && product && !helpExpired" class="bn-head">
      <div class="bn-wrap">
        <div class="bn-row">
          <div class="bn-prod">
            <div class="bn-ic" aria-hidden="true">{{ product.name.charAt(0).toUpperCase() }}</div>
            <div class="bn-prod-text">
              <small class="muted">{{ T.help }}</small>
              <b>{{ product.name }}</b>
            </div>
          </div>
          <a v-if="backUrl" class="btn bn-back" :href="backUrl" :aria-label="T.backToApp">
            <AppIcon name="arrow-left" />
            <span class="bn-back-text">{{ T.backToApp }}</span>
          </a>
        </div>

        <nav class="bn-tabs" :aria-label="T.menuLabel">
          <RouterLink class="bn-tab" :to="{ name: 'bantuan-buat', params: { code } }">
            <span class="bn-tab-ic"><AppIcon name="square-pen" /></span>
            <span class="bn-tab-label">{{ T.tabCreate }}</span>
          </RouterLink>
          <RouterLink class="bn-tab" :to="{ name: 'bantuan-daftar', params: { code } }">
            <span class="bn-tab-ic"><AppIcon name="inbox" /></span>
            <span class="bn-tab-label">{{ T.tabList }}</span>
          </RouterLink>
          <RouterLink class="bn-tab" :to="{ name: 'bantuan-riwayat', params: { code } }">
            <span class="bn-tab-ic"><AppIcon name="history" /></span>
            <span class="bn-tab-label">{{ T.tabHistory }}</span>
          </RouterLink>
          <RouterLink class="bn-tab" :to="{ name: 'bantuan-notifikasi', params: { code } }">
            <span class="bn-tab-ic">
              <AppIcon name="bell" />
              <span v-if="helpUnread" class="bn-badge">{{ helpUnread }}</span>
            </span>
            <span class="bn-tab-label">{{ T.tabNotif }}</span>
          </RouterLink>
        </nav>
      </div>
    </header>

    <main class="bn-wrap bn-main">
      <div v-if="state === 'ready' && helpExpired" class="card" role="alert">
        <p>
          <b>{{ T.noSessionTitle }}</b>
        </p>
        <p class="muted">{{ T.noSessionHint }}</p>
      </div>
      <RouterView v-else-if="state === 'ready'" :key="String(route.name)" />
      <div v-else-if="state === 'loading'" class="banner in-progress" role="status">
        <span class="spin"><AppIcon name="loader" /></span>
        <span>{{ T.loadingProduct }}</span>
      </div>
      <div v-else-if="state === 'notfound'" class="bn-notfound">
        <GambarBingung />
        <h1>Waduh!</h1>
        <p>
          <b>{{ T.notFoundTitle }}</b>
        </p>
        <p class="muted">{{ T.notFoundHint }}</p>
                <button v-if="hasPrevious" type="button" class="btn primary" @click="router.back()">
          Kembali
        </button>
      </div>
      <div v-else class="banner rejected" role="alert">
        <AppIcon name="circle-alert" />
        <span>{{ T.productFailed }}</span>
        <button type="button" class="btn" @click="load">{{ T.retry }}</button>
      </div>
    </main>
  </div>
</template>

<style scoped>

.bn-notfound {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 48px 0;
  text-align: center;
}

.bn-notfound p {
  margin: 0;
}

.bn-notfound .btn {
  margin-top: 16px;
}

.bn-head {
  position: sticky;
  top: 0;
  z-index: 20;
  background: #fff;
  border-bottom: 1px solid #e5e7eb;
}

.bn-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 0 8px;
}

.bn-prod {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.bn-ic {
  flex: 0 0 auto;
  width: 36px;
  height: 36px;
  display: grid;
  place-items: center;
  border-radius: 10px;
  background: #2f5f9e;
  color: #fff;
  font-weight: 700;
}

.bn-prod-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
  line-height: 1.25;
}

.bn-prod-text b {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.bn-back {
  flex: 0 0 auto;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  font-size: 13px;
  white-space: nowrap;
}

/* Tab: 4 kolom sama lebar, ikon di atas, label di bawah */
.bn-tabs {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 4px;
}

.bn-tab {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-start;
  gap: 4px;
  padding: 8px 2px 10px;
  border-bottom: 2px solid transparent;
  border-radius: 8px 8px 0 0;
  color: #475569;
  font-size: 12px;
  line-height: 1.2;
  text-align: center;
  text-decoration: none;
}

.bn-tab.router-link-active {
  background: #eef4fb;
  border-bottom-color: #2f5f9e;
  color: #2f5f9e;
  font-weight: 600;
}

.bn-tab-ic {
  position: relative;
  display: inline-flex;
}

.bn-tab-label {
  display: block;
  overflow-wrap: anywhere;
}

/* Badge menempel di pojok kanan atas ikon */
.bn-tab-ic .bn-badge {
  position: absolute;
  top: -10px;
  left: calc(100% - 5px);
  min-width: 16px;
  height: 16px;
  padding: 0 4px;
  display: grid;
  place-items: center;
  border-radius: 999px;
  background: #c0392b;
  color: #fff;
  font-size: 10px;
  font-weight: 700;
  line-height: 1;
}

/* HP kecil: tombol kembali jadi ikon saja */
@media (max-width: 420px) {
  .bn-back-text {
    display: none;
  }
  .bn-back {
    padding: 8px;
  }
}

/* Layar lebar: tab satu baris, ikon di samping label */
@media (min-width: 640px) {
  .bn-tabs {
    display: flex;
  }
  .bn-tab {
    flex-direction: row;
    gap: 8px;
    padding: 10px 14px;
    font-size: 14px;
  }
}
</style>