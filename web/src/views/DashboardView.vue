<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import TicketTable from '../domains/ticket/TicketTable.vue'
import { fetchTickets, type Ticket } from '../domains/ticket/ticket-api'
import { listProducts, type Product } from '../lib/products'
import { STATUS_META, STATUS_ORDER, type TicketStatus } from '../lib/status'

type LoadState = 'loading' | 'ok' | 'failed'

const PAGE_SIZE = 100
const MAX_PAGES = 10 // batas pengaman: 1.000 aduan per kelompok
const SHOWN_ROWS = 5

const state = ref<LoadState>('loading')
const openTickets = ref<Ticket[]>([]) // menunggu, diproses, selesai (belum ditutup)
const historyTickets = ref<Ticket[]>([]) // ditolak dan ditutup
const products = ref<Product[]>([])
const truncated = ref(false)
const updatedAt = ref('')
let latest = 0

// Mengambil semua halaman daftar aduan lewat cursor.
async function fetchAll(history: boolean) {
  const items: Ticket[] = []
  let after = ''
  for (let i = 0; i < MAX_PAGES; i++) {
    const res = await fetchTickets({
      history: history ? 'true' : '',
      limit: String(PAGE_SIZE),
      after,
    })
    items.push(...res.items)
    if (!res.next_cursor) return { items, cut: false }
    after = res.next_cursor
  }
  return { items, cut: true }
}

async function load() {
  const current = ++latest
  state.value = 'loading'
  try {
    const [open, history, list] = await Promise.all([fetchAll(false), fetchAll(true), listProducts()])
    if (current !== latest) return
    openTickets.value = open.items
    historyTickets.value = history.items
    products.value = list
    truncated.value = open.cut || history.cut
    updatedAt.value = new Date().toLocaleString('id-ID', { dateStyle: 'long', timeStyle: 'short' })
    state.value = 'ok'
  } catch {
    if (current === latest) state.value = 'failed'
  }
}

const allTickets = computed(() => [...openTickets.value, ...historyTickets.value])

function countOf(s: TicketStatus) {
  return allTickets.value.filter((t) => t.status === s).length
}

// "Selesai" mencakup aduan selesai yang sudah otomatis ditutup setelah 72 jam.
function statCount(s: TicketStatus) {
  return s === 'resolved' ? countOf('resolved') + countOf('closed') : countOf(s)
}

// Selesai dan Ditolak sudah masuk riwayat; sisanya ada di Daftar aduan.
const statTarget = (s: TicketStatus) => ({ name: s === 'rejected' ? 'cs-riwayat' : 'cs-aduan' })

const waitingTickets = computed(() => openTickets.value.filter((t) => t.status === 'waiting'))

// Daftar dari server sudah diurutkan prioritas lalu tanggal.
const needAttention = computed(() =>
  openTickets.value.filter(
    (t) => t.status === 'waiting' || (t.priority === 'urgent' && t.status === 'in_progress'),
  ),
)
const shownTickets = computed(() => needAttention.value.slice(0, SHOWN_ROWS))

const banner = computed(() => {
  const waiting = waitingTickets.value
  if (waiting.length > 0) {
    const high = waiting.filter((t) => t.priority === 'urgent').length
    const single = waiting.length === 1 ? waiting[0] : null
    return {
      css: STATUS_META.waiting.css,
      icon: 'circle-alert',
      text: `${waiting.length} aduan baru belum ditangani${high ? `, ${high} berprioritas tinggi` : ''}.`,
      action: single
        ? { label: 'Buka aduan', to: `/cs/aduan/${single.id}` }
        : { label: 'Lihat aduan', to: '/cs/aduan' },
    }
  }
  const active = countOf('in_progress')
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
    const waiting = openTickets.value.filter(
      (t) => t.product_name === p.name && t.status === 'waiting',
    ).length
    const active = openTickets.value.filter(
      (t) => t.product_name === p.name && t.status === 'in_progress',
    ).length
    const badge = waiting
      ? { css: STATUS_META.waiting.css, icon: STATUS_META.waiting.icon, text: `${waiting} belum ditangani` }
      : active
        ? { css: STATUS_META.in_progress.css, icon: STATUS_META.in_progress.icon, text: `${active} aduan aktif` }
        : { css: STATUS_META.resolved.css, icon: STATUS_META.resolved.icon, text: 'Normal' }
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
        <span class="st" :class="STATUS_META[s].css">
          <AppIcon :name="STATUS_META[s].icon" />{{ STATUS_META[s].label }}
        </span>
        <b>{{ statCount(s) }}</b>
        <small class="muted">Semua periode, lihat daftarnya</small>
      </RouterLink>
    </div>

    <p v-if="truncated" class="muted note">
      Jumlah dihitung dari {{ MAX_PAGES * PAGE_SIZE }} aduan pertama di tiap kelompok.
    </p>

    <section class="card">
      <h2>Perlu ditangani</h2>
      <TicketTable v-if="shownTickets.length" :tickets="shownTickets" />
      <p v-else class="empty" role="status">
        <b>Tidak ada aduan yang perlu ditangani sekarang.</b><br />
        Buka <RouterLink :to="{ name: 'cs-riwayat' }">Riwayat aduan</RouterLink> untuk melihat yang
        sudah selesai.
      </p>
      <p v-if="needAttention.length > SHOWN_ROWS" class="more">
        <RouterLink :to="{ name: 'cs-aduan' }">
          Lihat semua {{ needAttention.length }} aduan di Daftar aduan
        </RouterLink>
      </p>
    </section>

    <section class="card">
      <h2>Status produk</h2>
      <ul v-if="productRows.length" class="prod-list">
        <li v-for="p in productRows" :key="p.id">
          <span>
            <b>{{ p.name }}</b><br />
            <small class="muted">{{ p.total }} aduan seluruhnya</small>
          </span>
          <span class="st" :class="p.badge.css">
            <AppIcon :name="p.badge.icon" />{{ p.badge.text }}
          </span>
        </li>
      </ul>
      <p v-else class="empty" role="status"><b>Belum ada produk.</b></p>
    </section>
  </template>
</template>

<style scoped>
h2 {
  margin: 0 0 16px;
  font-size: 16px;
}

section.card {
  margin-top: 20px;
}

.state {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 20px;
}

.retry {
  margin-left: auto;
}

.spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

@media (prefers-reduced-motion: reduce) {
  .spin {
    animation: none;
  }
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

.banner span {
  color: var(--text);
  font-weight: 500;
}

.banner .btn {
  margin-left: auto;
}

.stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 16px;
  margin-top: 20px;
}

.stats .card {
  margin: 0;
}

.stat {
  color: var(--text);
  text-decoration: none;
}

.stat b {
  display: block;
  margin-top: 4px;
  font-size: 28px;
  line-height: 36px;
}

.stat .st {
  margin-bottom: 4px;
}

.note {
  margin: 8px 0 0;
}

.more {
  margin: 12px 0 0;
}

.prod-list {
  margin: 0;
  padding: 0;
  list-style: none;
}

.prod-list li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 12px 0;
  border-bottom: 1px solid var(--line);
}

.prod-list li:last-child {
  border-bottom: 0;
}

@media (max-width: 760px) {
  .stats {
    grid-template-columns: 1fr;
    gap: 12px;
  }
}
</style>