<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import AduanBadge from '../components/AduanBadge.vue'
import TicketTable from '../domains/ticket/TicketTable.vue'
import { fetchTickets, type Ticket } from '../domains/ticket/ticket-api'
import { api } from '../lib/api'
import { listProducts, type Product } from '../lib/products'
import { STATUS_META, STATUS_ORDER, type TicketStatus } from '../lib/status'

interface Summary {
  statuses: Partial<Record<TicketStatus, number>>
  products: { name: string; waiting: number; in_progress: number }[]
  urgent_waiting: number
  urgent_in_progress: number
}

const SHOWN_ROWS = 5
const RANK = { urgent: 1, medium: 2, low: 3 }

const state = ref<'loading' | 'ok' | 'failed'>('loading')
const summary = ref<Summary>({
  statuses: {},
  products: [],
  urgent_waiting: 0,
  urgent_in_progress: 0,
})
const shownTickets = ref<Ticket[]>([])
const products = ref<Product[]>([])
const updatedAt = ref('')
let latest = 0

async function load() {
  const current = ++latest
  state.value = 'loading'
  try {
    const [counts, reopened, waiting, active, list] = await Promise.all([
      api<Summary>('GET', '/v1/cs/dashboard'),
      fetchTickets({ status: 'reopened', limit: String(SHOWN_ROWS) }),
      fetchTickets({ status: 'waiting', limit: String(SHOWN_ROWS) }),
      fetchTickets({ status: 'in_progress', limit: String(SHOWN_ROWS) }),
      listProducts(),
    ])
    if (current !== latest) return
    summary.value = counts
    const byPriority = (a: Ticket, b: Ticket) =>
      RANK[a.priority] - RANK[b.priority] || a.created_at.localeCompare(b.created_at)
    shownTickets.value = [
      ...reopened.items.sort(byPriority),
      ...[...waiting.items, ...active.items.filter((t) => t.priority === 'urgent')].sort(byPriority),
    ].slice(0, SHOWN_ROWS)
    products.value = list
    updatedAt.value = new Date().toLocaleString('id-ID', { dateStyle: 'long', timeStyle: 'short' })
    state.value = 'ok'
  } catch {
    if (current === latest) state.value = 'failed'
  }
}

const statCount = (s: TicketStatus) => summary.value.statuses[s] ?? 0

// Ditolak ada di Riwayat, sisanya di Daftar aduan. Filter status ikut terpasang.
const statTarget = (s: TicketStatus) => ({
  name: s === 'rejected' ? 'cs-riwayat' : 'cs-aduan',
  query: { status: s },
})

const needTotal = computed(() => statCount('reopened') + statCount('waiting') + summary.value.urgent_in_progress)

const banner = computed(() => {
  const reopened = statCount('reopened')
  if (reopened > 0) {
    return {
      css: STATUS_META.reopened.css,
      icon: 'circle-alert',
      text: reopened + ' aduan dibuka kembali oleh klien.',
      action: { label: 'Lihat aduan', to: '/cs/aduan?status=reopened' },
    }
  }
  const waiting = statCount('waiting')
  if (waiting > 0) {
    const high = summary.value.urgent_waiting
    const single = waiting === 1 ? shownTickets.value.find((t) => t.status === 'waiting') : null
    return {
      css: STATUS_META.waiting.css,
      icon: 'circle-alert',
      text: `${waiting} aduan baru belum ditangani${high ? `, ${high} berprioritas tinggi` : ''}.`,
      action: single
        ? { label: 'Buka aduan', to: `/cs/aduan/${single.id}` }
        : { label: 'Lihat aduan', to: '/cs/aduan' },
    }
  }
  const active = statCount('in_progress')
  if (active > 0) {
    return {
      css: STATUS_META.in_progress.css,
      icon: 'loader',
      text: `${active} aduan sedang diproses.`,
      action: null,
    }
  }
  return {
    css: STATUS_META.resolved.css,
    icon: 'circle-check',
    text: 'Semua aduan sudah ditangani.',
    action: null,
  }
})

const productRows = computed(() =>
  products.value.map((p) => {
    const count = summary.value.products.find((x) => x.name === p.name)
    const badge = count?.waiting
      ? { value: 'waiting', text: `${count.waiting} belum ditangani` }
      : count?.in_progress
        ? { value: 'in_progress', text: `${count.in_progress} aduan aktif` }
        : { value: 'resolved', text: 'Tidak ada aduan aktif' }
    return { id: p.id, name: p.name, total: p.ticket_total, badge }
  }),
)

onMounted(load)
</script>

<template>
  <h1>Dashboard</h1>

  <div v-if="state === 'loading'" class="card state" role="status">
    <AppIcon name="loader" class="spin" /><span>Memuat dashboard…</span>
  </div>

  <div v-else-if="state === 'failed'" class="card state" role="alert">
    <AppIcon name="circle-alert" />
    <span class="rejected">Dashboard tidak dapat dimuat. Periksa koneksi Anda, lalu coba lagi.</span>
    <button class="btn retry" type="button" @click="load">
      <AppIcon name="rotate-cw" />Coba lagi
    </button>
  </div>

  <template v-else>
    <p class="muted">Diperbarui {{ updatedAt }}</p>

    <div class="banner" :class="banner.css" role="status">
      <AppIcon :name="banner.icon" />
      <span>{{ banner.text }}</span>
      <RouterLink v-if="banner.action" class="btn" :to="banner.action.to">
        {{ banner.action.label }}
      </RouterLink>
    </div>

    <div class="stats">
      <RouterLink v-for="s in STATUS_ORDER" :key="s" class="card stat" :to="statTarget(s)">
        <AduanBadge :value="s" />
        <b>{{ statCount(s) }}</b>
        <small class="muted">Semua periode, lihat daftarnya</small>
      </RouterLink>
    </div>

    <section class="card">
      <h2>Perlu ditangani</h2>
      <TicketTable v-if="shownTickets.length" :tickets="shownTickets" />
      <p v-else class="empty" role="status">
        <b>Tidak ada aduan yang perlu ditangani sekarang.</b><br />
        Buka <RouterLink :to="{ name: 'cs-riwayat' }">Riwayat aduan</RouterLink> untuk melihat yang
        sudah selesai.
      </p>
      <p v-if="needTotal > SHOWN_ROWS" class="more">
        <RouterLink :to="{ name: 'cs-aduan' }">
          Lihat semua {{ needTotal }} aduan di Daftar aduan
        </RouterLink>
      </p>
    </section>

    <section class="card">
      <h2>Aduan per produk</h2>
      <ul v-if="productRows.length" class="prod-list">
        <li v-for="p in productRows" :key="p.id">
          <span>
            <b>{{ p.name }}</b><br />
            <small class="muted">{{ p.total }} aduan seluruhnya</small>
          </span>
          <AduanBadge :value="p.badge.value" :label="p.badge.text" />
        </li>
      </ul>
      <p v-else class="empty" role="status"><b>Belum ada produk.</b></p>
    </section>
  </template>
</template>

<style scoped>
h2 { margin: 0 0 16px; font-size: 16px; }
section.card { margin-top: 20px; }
.state { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; margin-top: 20px; }
.retry { margin-left: auto; }
.spin { animation: spin 1s linear infinite; }
@keyframes spin { to { transform: rotate(360deg); } }
@media (prefers-reduced-motion: reduce) {
  .spin { animation: none; }
}
.banner {
  display: flex;
  gap: 12px;
  align-items: center;
  flex-wrap: wrap;
  margin-top: 20px;
  padding: 12px 16px;
  border: 1px solid currentColor;
  border-left-width: 4px;
  border-radius: 8px;
  background: var(--surface);
}
.banner span { color: var(--text); font-weight: 500; }
.banner .btn { margin-left: auto; }
.stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 16px;
  margin-top: 20px;
}
.stats .card { margin: 0; }
.stat { color: var(--text); text-decoration: none; }
.stat b { display: block; margin-top: 4px; font-size: 28px; line-height: 36px; }
.stat .badge { margin-bottom: 4px; }
.more { margin: 12px 0 0; }
.prod-list { margin: 0; padding: 0; list-style: none; }
.prod-list li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 12px 0;
  border-bottom: 1px solid var(--line);
}
.prod-list li:last-child { border-bottom: 0; }
@media (max-width: 760px) {
  .stats { grid-template-columns: 1fr; gap: 12px; }
}
</style>