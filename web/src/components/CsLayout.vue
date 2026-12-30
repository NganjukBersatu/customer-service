<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, RouterView, useRoute } from 'vue-router'
import PushButton from '../domains/notification/PushButton.vue'
import { refreshUnread, unreadCount } from '../domains/notification/unread'
import AppIcon from './AppIcon.vue'
import LogoutDialog from '../domains/auth/LogoutDialog.vue'

const STORAGE_KEY = 'cs_sidebar'

function readSaved() {
  try {
    return sessionStorage.getItem(STORAGE_KEY) === '1'
  } catch {
    return false
  }
}

const menuOpen = ref(false) // menu di layar HP
const route = useRoute()
const collapsed = ref(readSaved()) // sidebar ringkas di layar lebar
const logoutDialog = ref<InstanceType<typeof LogoutDialog> | null>(null)
let timer: number | undefined
let ready = false // angka pertama saat halaman dibuka tidak dibunyikan

function toggleCollapsed() {
  collapsed.value = !collapsed.value
  try {
    sessionStorage.setItem(STORAGE_KEY, collapsed.value ? '1' : '0')
  } catch {
    // penyimpanan browser tidak tersedia: pilihan tidak diingat
  }
}

watch(
  unreadCount,
  (count) => {
    document.title = count ? `(${count}) Customer Service` : 'Customer Service'
  },
  { immediate: true },
)

// "Bel lembut": [frekuensi, mulai (detik), durasi (detik)]
const BELL = [[1047, 0, 0.9], [784, 0.18, 1.1]] as const

function beep() {
  try {
    const audio = new AudioContext()
    BELL.forEach(([pitch, start, length]) => {
      // nada utama, ditambah harmonik kedua yang pelan
      ;[[1, 0.6], [2, 0.15]].forEach(([multiple, loudness]) => {
        const tone = audio.createOscillator()
        const volume = audio.createGain()
        const at = audio.currentTime + start
        tone.type = 'sine'
        tone.frequency.value = pitch * multiple!
        volume.gain.setValueAtTime(0.001, at)
        volume.gain.exponentialRampToValueAtTime(loudness!, at + 0.01)
        volume.gain.exponentialRampToValueAtTime(0.001, at + length)
        tone.connect(volume).connect(audio.destination)
        tone.start(at)
        tone.stop(at + length)
      })
    })
    window.setTimeout(() => audio.close(), 1500)
  } catch {
    // browser tidak mendukung suara: angka di judul tab tetap berjalan
  }
}

watch(unreadCount, (now, before) => {
  if (ready && now > before) beep()
})

onMounted(async () => {
  navigator.serviceWorker?.addEventListener('message', refreshUnread)
  timer = window.setInterval(refreshUnread, 15000)
  await refreshUnread()
  ready = true
})
onBeforeUnmount(() => {
  window.clearInterval(timer)
  navigator.serviceWorker?.removeEventListener('message', refreshUnread)
})

const groups = [
  {
    label: 'Ringkasan',
    items: [{ label: 'Dashboard', icon: 'layout-dashboard', to: '/cs/dashboard' }],
  },
  {
    label: 'Aduan',
    items: [
      { label: 'Aduan', icon: 'inbox', to: '/cs/aduan' },
      { label: 'Riwayat aduan', icon: 'history', to: '/cs/riwayat' },
    ],
  },
  {
    label: 'Kelola',
    items: [
      { label: 'Produk', icon: 'package', to: '/cs/products' },
      { label: 'Pengumuman', icon: 'circle-alert', to: '/cs/pengumuman' },
      { label: 'Notifikasi', icon: 'bell', to: '/cs/notifikasi' },
      { label: 'Profil', icon: 'user', to: '/cs/profil' },
    ],
  },
]

// Notifikasi diklik: buka aduannya di tab ini.
import { onBeforeUnmount as lepasBuka } from 'vue'
import { useRouter as pakaiRouter } from 'vue-router'

const routerBuka = pakaiRouter()
function bukaDariNotifikasi(e: MessageEvent) {
  if (e.data?.type === 'buka') void routerBuka.push(e.data.path)
}
navigator.serviceWorker?.addEventListener('message', bukaDariNotifikasi)
lepasBuka(() => navigator.serviceWorker?.removeEventListener('message', bukaDariNotifikasi))
</script>

<template>
  <header class="topbar">
    <button
      class="btn"
      type="button"
      aria-label="Buka menu"
      :aria-expanded="menuOpen"
      @click="menuOpen = !menuOpen"
    >
      <AppIcon name="menu" />
    </button>
    <b>Customer Service</b>
  </header>

  <aside class="side" :class="{ open: menuOpen, collapsed }">
    <div class="brand">
      <span class="brand-mini" aria-hidden="true">CS</span>
      <span class="brand-full">Customer Service<small>Panel CS</small></span>
      <button
        class="btn toggle"
        type="button"
        :aria-label="collapsed ? 'Perluas sidebar' : 'Ciutkan sidebar'"
        :aria-expanded="!collapsed"
        @click="toggleCollapsed"
      >
        <AppIcon :name="collapsed ? 'chevron-right' : 'chevron-left'" />
      </button>
    </div>

    <nav aria-label="Menu utama">
      <div v-for="group in groups" :key="group.label" class="group">
        <span class="group-label">{{ group.label }}</span>
        <RouterLink
          v-for="item in group.items"
          :key="item.to"
          :to="item.to"
          class="nav-link"
          :title="collapsed ? item.label : undefined"
          @click="menuOpen = false"
        >
          <AppIcon :name="item.icon" />
          <span class="label">{{ item.label }}</span>
          <span v-if="item.to === '/cs/notifikasi' && unreadCount" class="badge">
            {{ unreadCount }}<span class="sr"> belum dibaca</span>
          </span>
        </RouterLink>
      </div>
    </nav>

    <div class="out">
      <button
        class="btn"
        type="button"
        :title="collapsed ? 'Keluar' : undefined"
        @click="logoutDialog?.open()"
      >
        <AppIcon name="log-out" /><span class="label">Keluar</span>
      </button>
    </div>
  </aside>

  <main :class="{ wide: collapsed }">
    <PushButton v-if="route.path !== '/cs/notifikasi'" banner />
    <RouterView />
  </main>
  <LogoutDialog ref="logoutDialog" />
</template>

<style scoped>
.side {
  position: fixed;
  inset: 0 auto 0 0;
  width: 232px;
  background: var(--surface);
  border-right: 1px solid var(--line);
  padding: 16px 16px 0;
  z-index: 5;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
  transition: width 0.15s ease;
}

.brand {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 8px 0 16px 8px;
  border-bottom: 3px solid var(--accent);
  margin-bottom: 8px;
}

.brand-full {
  flex: 1;
  min-width: 0;
  font-size: 16px;
  font-weight: 600;
}

.brand-full small {
  display: block;
  font-weight: 400;
  color: var(--muted);
  font-size: 12px;
}

.brand-mini {
  display: none;
  width: 40px;
  height: 40px;
  border-radius: 8px;
  background: var(--action);
  color: var(--surface);
  font-weight: 600;
  align-items: center;
  justify-content: center;
}

.toggle {
  flex: none;
  min-height: 32px;
  width: 32px;
  padding: 0;
  justify-content: center;
}

.group + .group {
  margin-top: 4px;
}

.group-label {
  display: block;
  padding: 12px 12px 4px;
  font-size: 12px;
  color: var(--muted);
}

.nav-link {
  position: relative;
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 44px;
  padding: 0 12px;
  border-radius: 6px;
  color: var(--text);
  text-decoration: none;
}

.nav-link.router-link-active {
  background: var(--selected);
  font-weight: 600;
  box-shadow: inset 3px 0 var(--action);
}

.badge {
  margin-left: auto;
  min-width: 20px;
  padding: 0 6px;
  border-radius: 10px;
  background: var(--action);
  color: var(--surface);
  font-size: 12px;
  line-height: 20px;
  text-align: center;
}

.sr {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
}

.out {
  position: sticky;
  bottom: 0;
  margin-top: auto;
  background: var(--surface);
  border-top: 1px solid var(--line);
  padding: 12px 0 16px;
}

.out .btn {
  width: 100%;
  justify-content: flex-start;
}

main {
  margin-left: 232px;
  padding: 32px;
  transition: margin-left 0.15s ease;
}

main.wide {
  margin-left: 64px;
}

.topbar {
  display: none;
}

/* Sidebar ringkas (desain B): hanya di layar lebar */
@media (min-width: 761px) {
  .side.collapsed {
    width: 64px;
    padding: 16px 12px 0;
    align-items: center;
  }

  .side.collapsed .brand {
    flex-direction: column;
    align-items: center;
    padding: 0 0 12px;
    width: 100%;
  }

  .side.collapsed .brand-mini {
    display: flex;
  }

  .side.collapsed .brand-full,
  .side.collapsed .group-label {
    display: none;
  }

  .side.collapsed nav {
    width: 100%;
  }

  .side.collapsed .group + .group {
    margin-top: 12px;
    padding-top: 12px;
    border-top: 1px solid var(--line);
  }

  .side.collapsed .nav-link {
    width: 40px;
    height: 40px;
    min-height: 40px;
    margin: 0 auto 4px;
    padding: 0;
    justify-content: center;
  }

  .side.collapsed .label {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip: rect(0 0 0 0);
    white-space: nowrap;
  }

  .side.collapsed .badge {
    position: absolute;
    top: 0;
    right: -4px;
    min-width: 16px;
    padding: 0 4px;
    font-size: 10px;
    line-height: 16px;
  }

  .side.collapsed .out {
    width: 100%;
    display: flex;
    justify-content: center;
  }

  .side.collapsed .out .btn {
    width: 40px;
    padding: 0;
    justify-content: center;
  }
}

@media (prefers-reduced-motion: reduce) {
  .side,
  main {
    transition: none;
  }
}

@media (max-width: 760px) {
  .topbar {
    display: flex;
    position: sticky;
    top: 0;
    z-index: 10;
    height: 61px;
    align-items: center;
    gap: 12px;
    padding: 8px 16px;
    background: var(--surface);
    border-bottom: 1px solid var(--line);
  }

  .side {
    display: none;
  }

  .side.open {
    display: flex;
    top: 61px;
    width: 100%;
  }

  .toggle {
    display: none;
  }

  main,
  main.wide {
    margin: 0;
    padding: 16px;
  }
}
</style>