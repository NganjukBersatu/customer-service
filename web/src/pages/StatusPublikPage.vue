<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import UptimeBar from '@/domains/status/UptimeBar.vue'
import { getPublicStatus } from '@/domains/status/status-api'
import { formatDate, formatDateTime, HEALTH_LABEL, worstHealth } from '@/domains/status/status-utils'
import type { Announcement, PublicStatus } from '@/domains/status/types'

const route = useRoute()
const data = ref<PublicStatus | null>(null)
const loading = ref(true)
const failed = ref(false)
const checkedAt = ref('')

async function load() {
  loading.value = true
  failed.value = false
  data.value = null
  try {
    data.value = await getPublicStatus(String(route.params.product))
    checkedAt.value = new Date().toISOString()
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}
watch(() => route.params.product, load, { immediate: true })

const all = computed(() => data.value?.announcements ?? [])
const active = computed(() => all.value.filter((a) => a.type === 'gangguan' && !a.resolved_at))
const history = computed(() =>
  all.value
    .filter((a) => a.type === 'update' || a.resolved_at)
    .filter((a) => Date.parse(a.resolved_at ?? a.started_at) > Date.now() - 31 * 864e5)
    .sort((a, b) => Date.parse(b.started_at) - Date.parse(a.started_at)),
)
const health = computed(() => worstHealth(active.value))

function tag(a: Announcement) {
  if (a.type === 'update') return { kind: 'update', text: a.type_label || 'Update' }
  if (a.resolved_at) return { kind: 'done', text: '✓ Selesai' }
  if (a.level === 'down') return { kind: 'down', text: a.level_label || '✕ Tidak bisa dipakai' }
  return { kind: 'partial', text: a.level_label || '! Sebagian terganggu' }
}

function duration(start: string, end: string) {
  const total = Math.round((Date.parse(end) - Date.parse(start)) / 60000)
  if (total < 1) return 'kurang dari 1 menit'
  const days = Math.floor(total / 1440)
  const hours = Math.floor((total % 1440) / 60)
  const minutes = total % 60
  return [days && `${days} hari`, hours && `${hours} jam`, minutes && `${minutes} menit`]
    .filter(Boolean)
    .join(' ')
}
</script>

<template>
  <div class="page">
    <header class="top">
      <div class="brand">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 12h4l3-7 4 14 3-7h4" /></svg>
        <span>{{ data?.product.name ?? 'Status layanan' }}</span>
      </div>
    </header>

    <main class="wrap">
      <p v-if="loading" class="message" role="status">Memuat status...</p>

      <div v-else-if="failed" class="message" role="alert">
        <p>Gagal memuat status. Periksa internet, lalu coba lagi.</p>
        <button type="button" class="btn primary" @click="load">Coba lagi</button>
      </div>

      <p v-else-if="!data" class="message">Produk tidak ditemukan.</p>

      <template v-else>
        <div class="hero">
          <svg viewBox="0 0 16 16" class="icon" :class="health" aria-hidden="true">
            <circle cx="8" cy="8" r="8" />
            <path v-if="health === 'ok'" d="M4.5 8.2l2.3 2.3 4.7-4.8" />
            <path v-else-if="health === 'partial'" d="M8 3.8v5M8 10.8v1.6" />
            <path v-else d="M5.2 5.2l5.6 5.6M10.8 5.2l-5.6 5.6" />
          </svg>
          <div>
            <h1>{{ HEALTH_LABEL[health] }}</h1>
            <p class="checked">Diperiksa {{ formatDateTime(checkedAt) }}</p>
          </div>

          <svg viewBox="0 0 200 120" class="art" aria-hidden="true">
            <circle cx="112" cy="60" r="58" fill="#fff" opacity="0.55" />
            <rect x="34" y="20" width="130" height="82" rx="10" fill="#fff" stroke="#66a3bf" stroke-width="2" />
            <path d="M34 38h130" stroke="#66a3bf" stroke-width="2" />
            <g fill="#66a3bf">
              <circle cx="45" cy="29" r="3" />
              <circle cx="55" cy="29" r="3" />
              <circle cx="65" cy="29" r="3" />
            </g>
            <path d="M46 68h22l9-18 13 36 11-26 7 8h42" fill="none" stroke="#3368a0" stroke-width="4" stroke-linecap="round" stroke-linejoin="round" />
            <rect x="142" y="58" width="36" height="58" rx="8" fill="#244b78" />
            <rect x="147" y="66" width="26" height="40" rx="3" fill="#e3f0f5" />
            <path d="M152 76h16M152 85h16M152 94h10" stroke="#3368a0" stroke-width="3" stroke-linecap="round" />
            <circle cx="24" cy="86" r="9" fill="#66a3bf" />
            <circle cx="180" cy="26" r="6" fill="#c98a00" />
          </svg>
        </div>

        <section v-if="active.length">
          <h2>Gangguan saat ini</h2>
          <article v-for="a in active" :key="a.id" class="card">
            <span class="tag" :class="tag(a).kind">{{ tag(a).text }}</span>
            <h3>{{ a.title }}</h3>
            <p class="body">{{ a.body }}</p>
            <p class="time">Mulai {{ formatDateTime(a.started_at) }}</p>
          </article>
        </section>

        <section>
          <h2>31 hari terakhir</h2>
          <div class="card"><UptimeBar :announcements="all" /></div>
        </section>

        <section>
          <h2>Pengumuman dan riwayat</h2>
          <p v-if="!history.length" class="card">Belum ada pengumuman.</p>
          <div v-else class="card list">
            <details v-for="(a, i) in history" :key="a.id" :open="i === 0">
              <summary>
                <span class="head">
                  <span class="tag" :class="tag(a).kind">{{ tag(a).text }}</span>
                  <span class="title">{{ a.title }}</span>
                  <span class="time">{{ formatDate(a.started_at) }}</span>
                </span>
                <svg viewBox="0 0 16 16" class="chevron" aria-hidden="true"><path d="M3 6l5 5 5-5" /></svg>
              </summary>
              <div class="detail">
                <p class="body">{{ a.body }}</p>
                <template v-if="a.resolved_at">
                  <p class="time">Mulai {{ formatDateTime(a.started_at) }}</p>
                  <p class="time">Selesai {{ formatDateTime(a.resolved_at) }}</p>
                  <p class="time">Lama gangguan: {{ duration(a.started_at, a.resolved_at) }}</p>
                </template>
                <p v-else class="time">Diumumkan {{ formatDateTime(a.started_at) }}</p>
              </div>
            </details>
          </div>
        </section>
      </template>
    </main>
  </div>
</template>

<style scoped>
.page { min-height: 100vh; text-align: left; font-size: 16px; line-height: 24px; overflow-wrap: anywhere; }
.wrap { width: 100%; max-width: 768px; margin: 0 auto; padding: 0 16px; }
main.wrap { padding-bottom: 32px; }
.top { background: var(--surface); border-bottom: 1px solid var(--line); }
.brand { display: flex; align-items: center; gap: 8px; min-height: 64px; padding: 0 24px; font-size: 20px; font-weight: 600; color: var(--blue-800); }
.brand svg { width: 28px; height: 28px; flex: none; fill: none; stroke: currentColor; stroke-width: 2.5; stroke-linecap: round; stroke-linejoin: round; }
.message { padding-top: 24px; }
.hero { display: flex; align-items: center; gap: 16px; padding: 28px 20px; background: var(--blue-100); border-radius: 0 0 24px 24px; }
.icon { width: 48px; height: 48px; flex: none; }
.icon circle { fill: #1e8a4a; }
.icon.partial circle { fill: #c98a00; }
.icon.down circle { fill: var(--red); }
.icon path { fill: none; stroke: #fff; stroke-width: 2; }
.art { width: 200px; height: 120px; margin-left: auto; flex: none; }
h1 { color: var(--blue-800); }
.checked, .time { font-size: 14px; color: var(--muted); }
.checked { margin: 0; }
h2 { margin: 28px 8px 12px; font-size: 20px; line-height: 28px; }
h3 { margin: 8px 0 4px; font-size: 17px; }
.card { margin: 0 0 12px; padding: 16px; border-radius: 12px; }
.body { margin: 0; white-space: pre-line; }
.time { margin: 4px 0 0; }
.tag { display: inline-block; padding: 2px 12px; border-radius: 99px; font-size: 14px; font-weight: 600; }
.tag.update { background: var(--blue-100); color: var(--blue-800); }
.tag.done { background: #e2f3e8; color: var(--green); }
.tag.partial { background: #fdf1d3; color: var(--yellow); }
.tag.down { background: #fbe9e7; color: var(--red); }
.card.list { padding: 0; overflow: hidden; }
details + details { border-top: 1px solid var(--line); }
summary { display: flex; align-items: center; gap: 12px; padding: 16px; list-style: none; cursor: pointer; }
summary::-webkit-details-marker { display: none; }
summary:hover, details[open] summary { background: var(--bg); }
summary:focus-visible { outline-offset: -4px; }
.head { display: flex; flex: 1; min-width: 0; flex-direction: column; align-items: flex-start; }
.title { margin-top: 8px; font-size: 17px; font-weight: 600; }
.chevron { width: 20px; height: 20px; flex: none; fill: none; stroke: var(--action); stroke-width: 1.8; }
details[open] .chevron { transform: rotate(180deg); }
.detail { padding: 12px 16px 16px; }
@media (max-width: 700px) {
  .art { display: none; }
}
</style>