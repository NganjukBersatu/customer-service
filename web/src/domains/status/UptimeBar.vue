<script setup lang="ts">
import { computed, ref } from 'vue'
import { HEALTH_LABEL, lastDays } from './status-utils'
import type { Announcement } from './types'

const props = defineProps<{ announcements: Announcement[] }>()

const days = computed(() => lastDays(props.announcements))
const picked = ref<string | null>(null)
const index = computed(() => {
  const found = days.value.findIndex((d) => d.key === picked.value)
  return found === -1 ? days.value.length - 1 : found
})
const selected = computed(() => days.value[index.value])
const firstDate = computed(() =>
  new Date(days.value[0]?.key ?? Date.now()).toLocaleDateString('id-ID', {
    timeZone: 'Asia/Jakarta',
    day: 'numeric',
    month: 'short',
  }),
)

function move(step: number) {
  picked.value = days.value[index.value + step]?.key ?? picked.value
}
</script>

<template>
  <div class="bars">
    <button
      v-for="day in days"
      :key="day.key"
      type="button"
      :class="day.health"
      :aria-label="`${day.date}: ${day.health === 'ok' ? 'tidak ada gangguan tercatat' : HEALTH_LABEL[day.health]}`"
      :aria-pressed="day.key === selected?.key"
      @click="picked = day.key"
    />
  </div>
  <div class="range"><span>{{ firstDate }}</span><span>Hari ini</span></div>

  <ul class="legend">
    <li><i class="ok" />Normal</li>
    <li><i class="partial" />Sebagian terganggu</li>
    <li><i class="down" />Tidak bisa dipakai</li>
  </ul>

  <div v-if="selected" class="detail" aria-live="polite">
    <b>{{ selected.date }}</b>
    <p v-if="!selected.issues.length">Tidak ada gangguan tercatat</p>
<p v-for="issue in selected.issues" :key="issue.id">
  {{ issue.title }}: {{ HEALTH_LABEL[issue.level ?? 'partial'] }}
  ({{ issue.resolved_at ? 'sudah selesai' : 'masih berlangsung' }})
</p>  </div>

  <div class="nav">
    <button type="button" class="btn" :disabled="index === 0" @click="move(-1)">‹ Sebelumnya</button>
    <button type="button" class="btn" :disabled="index === days.length - 1" @click="move(1)">Berikutnya ›</button>
  </div>
</template>

<style scoped>
.bars { display: flex; gap: 3px; }
.bars button { flex: 1; min-width: 0; height: 40px; padding: 0; border: 0; background: none; cursor: pointer; }
.bars button::before { content: ''; display: block; height: 10px; border-radius: 2px; background: #1e8a4a; }
.bars button.partial::before { height: 14px; background: #c98a00; }
.bars button.down::before { height: 18px; background: var(--red); }
.bars button[aria-pressed='true']::before { outline: 2px solid var(--action); outline-offset: 2px; }
.range { display: flex; justify-content: space-between; font-size: 14px; color: var(--muted); }
.legend { display: flex; flex-wrap: wrap; gap: 8px 16px; margin: 14px 0; padding: 0; list-style: none; font-size: 14px; }
.legend li { display: flex; align-items: center; gap: 6px; }
.legend i { width: 16px; height: 10px; border-radius: 2px; background: #1e8a4a; }
.legend i.partial { height: 14px; background: #c98a00; }
.legend i.down { height: 18px; background: var(--red); }
.detail { padding: 12px 16px; border-radius: 8px; background: var(--bg); }
.detail p { margin: 4px 0 0; }
.nav { display: none; gap: 8px; margin-top: 8px; }
.nav button { flex: 1; font-size: 15px; }
.nav button:disabled { opacity: 0.4; cursor: default; }
@media (max-width: 600px) {
  .nav { display: flex; }
}
</style>