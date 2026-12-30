<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps({
  value: { type: String, required: true },
  label: { type: String, default: '' },
})

const ICON = {
  alert: 'M12 3 2 21h20L12 3zM12 10v5M12 18h.01',
  clock: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM12 7v5l3 2',
  sync: 'M20 11a8 8 0 0 0-14-4L4 9M4 4v5h5M4 13a8 8 0 0 0 14 4l2-2M20 20v-5h-5',
  ok: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM8 12l3 3 5-6',
  no: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM9 9l6 6M15 9l-6 6',
}

const MAP: Record<string, { label: string; icon?: string; kotak?: boolean }> = {
  tinggi: { label: 'Tinggi', icon: ICON.alert, kotak: true },
  sedang: { label: 'Sedang', kotak: true },
  rendah: { label: 'Rendah', kotak: true },
  waiting: { label: 'Menunggu', icon: ICON.clock },
  in_progress: { label: 'Diproses', icon: ICON.sync },
  reopened: { label: 'Dibuka kembali', icon: ICON.alert },
  resolved: { label: 'Selesai', icon: ICON.ok },
  rejected: { label: 'Ditolak', icon: ICON.no },
  closed: { label: 'Ditutup', icon: ICON.ok },
}

const key = computed(() => props.value.toLowerCase())
const item = computed(() => MAP[key.value] ?? { label: props.value })
</script>

<template>
  <span class="badge" :class="[key, { kotak: item.kotak }]">
    <svg v-if="item.icon" aria-hidden="true" viewBox="0 0 24 24">
      <path :d="item.icon" />
    </svg>
    {{ label || item.label }}
  </span>
</template>

<style scoped>
.badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-width: 112px;
  height: 32px;
  padding: 0 14px;
  box-sizing: border-box;
  white-space: nowrap;
  border-radius: 16px;
  font-size: 13px;
  font-weight: 600;
  color: #475569;
  background: #f1f5f9;
}
.badge.kotak { border-radius: 6px; }
svg {
  width: 15px;
  height: 15px;
  fill: none;
  stroke: currentColor;
  stroke-width: 2.2;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.badge.sedang, .badge.waiting { color: #92400e; background: #fef3c7; }
.badge.in_progress { color: #1d4ed8; background: #dbeafe; }
.badge.reopened { color: #fff; background: #c2410c; }
.badge.resolved { color: #166534; background: #dcfce7; }
.badge.rejected, .badge.closed { color: #475569; background: #e2e8f0; }
.badge.rendah { color: #1e293b; background: #cbd5e1; }
.badge.tinggi {
  color: #fff;
  background: #b91c1c;
  font-weight: 700;
  box-shadow: 0 0 0 3px #fecaca;
}
</style>