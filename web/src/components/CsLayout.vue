<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink, RouterView } from 'vue-router'
import { refreshUnread, unreadCount } from '../domains/notification/unread'
import AppIcon from './AppIcon.vue'
import LogoutDialog from '../domains/auth/LogoutDialog.vue'

const menuOpen = ref(false)
const logoutDialog = ref<InstanceType<typeof LogoutDialog> | null>(null)
let timer: number | undefined

onMounted(() => {
  refreshUnread()
  timer = window.setInterval(refreshUnread, 15000)
})
onBeforeUnmount(() => window.clearInterval(timer))

// to: null artinya halamannya belum dibuat
const items = [
  { label: 'Dashboard', icon: 'layout-dashboard', to: '/cs/dashboard' },
  { label: 'Aduan', icon: 'inbox', to: '/cs/aduan' },
  { label: 'Riwayat aduan', icon: 'history', to: '/cs/riwayat' },
  { label: 'Produk', icon: 'layout-grid', to: '/cs/products' },
  { label: 'Notifikasi', icon: 'bell', to: '/cs/notifikasi' },
  { label: 'Profil', icon: 'user', to: '/cs/profil' },
]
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

  <aside class="side" :class="{ open: menuOpen }">
    <span class="brand">Customer Service<small>Panel Mentor</small></span>

    <nav aria-label="Menu utama">
      <template v-for="item in items" :key="item.label">
        <RouterLink v-if="item.to" :to="item.to" class="nav-link" @click="menuOpen = false">
          <AppIcon :name="item.icon" />{{ item.label }}
          <span v-if="item.to === '/cs/notifikasi' && unreadCount" class="badge">{{
            unreadCount
          }}</span>
        </RouterLink>
        <span v-else class="nav-link disabled" aria-disabled="true">
          <AppIcon :name="item.icon" />{{ item.label }}
        </span>
      </template>
    </nav>

    <!-- Tombol Keluar belum berfungsi, dikerjakan saat login dibuat -->
    <div class="out">
      <button class="btn" type="button" @click="logoutDialog?.open()">
        <AppIcon name="log-out" />Keluar
      </button>
    </div>
  </aside>

  <main>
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
}

.brand {
  font-size: 16px;
  font-weight: 600;
  display: block;
  padding: 8px 8px 16px;
  border-bottom: 3px solid var(--accent);
  margin-bottom: 16px;
}

.brand small {
  display: block;
  font-weight: 400;
  color: var(--muted);
  font-size: 12px;
}

.nav-link {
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

.nav-link.disabled {
  opacity: 0.5;
  cursor: not-allowed;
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
}

.topbar {
  display: none;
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

  main {
    margin: 0;
    padding: 16px;
  }
}
</style>
