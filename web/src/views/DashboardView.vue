<script setup lang="ts">
import { computed } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import { STATUS_META, STATUS_ORDER, type TicketStatus } from '../lib/status'

// Data contoh. Nanti diganti dengan data dari GET /v1/cs/dashboard
const counts: Record<TicketStatus, number> = {
  waiting: 1,
  in_progress: 1,
  resolved: 17,
  rejected: 2,
  closed: 0,
}

const updatedAt = new Date().toLocaleString('id-ID', { dateStyle: 'long', timeStyle: 'short' })

const banner = computed(() => {
  if (counts.waiting > 0) {
    return {
      css: 'waiting',
      icon: 'circle-alert',
      text: `${counts.waiting} aduan menunggu belum ditangani.`,
    }
  }
  if (counts.in_progress > 0) {
    return {
      css: 'in-progress',
      icon: 'loader',
      text: `${counts.in_progress} aduan sedang diproses.`,
    }
  }
  return { css: 'resolved', icon: 'circle-check', text: 'Semua aduan sudah ditangani.' }
})
</script>

<template>
  <h1>Dashboard</h1>
  <p class="muted">Diperbarui {{ updatedAt }}</p>

  <div class="banner" :class="banner.css" role="status">
    <AppIcon :name="banner.icon" />
    <span>{{ banner.text }}</span>
  </div>

  <div class="stats">
    <div v-for="s in STATUS_ORDER" :key="s" class="card">
      <span class="stat-label" :class="STATUS_META[s].css">
        <AppIcon :name="STATUS_META[s].icon" />{{ STATUS_META[s].label }}
      </span>
      <b>{{ counts[s] }}</b>
      <small class="muted">Semua periode</small>
    </div>
  </div>
</template>

<style scoped>
.banner {
  display: flex;
  gap: 12px;
  align-items: center;
  margin-top: 20px;
  padding: 12px 16px;
  border: 1px solid currentColor;
  border-left-width: 4px;
  border-radius: 8px;
  background: var(--surface);
}

.banner span {
  color: var(--text);
  font-weight: 500;
}

.stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 16px;
  margin-top: 20px;
}

.stat-label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 500;
}

.stats b {
  display: block;
  font-size: 28px;
  line-height: 36px;
  margin-top: 4px;
}

@media (max-width: 760px) {
  .stats {
    grid-template-columns: 1fr;
    gap: 12px;
  }
}
</style>
