<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import FilterSelect from '../domains/ticket/FilterSelect.vue'
import TicketTable from '../domains/ticket/TicketTable.vue'
import BulkStatusBar from '../domains/ticket/BulkStatusBar.vue'
import { fetchTickets } from '../domains/ticket/ticket-api'
import { TICKET_TEXT as text } from '../domains/ticket/ticket-text'
import { useTicketList } from '../domains/ticket/use-ticket-list'

const { total, attention, rows, products, state, query, status, product, page, hasNext, load, next, previous } =
  useTicketList()

const statusOptions = [
  { value: '', label: 'Semua status' },
  { value: 'reopened', label: 'Dibuka kembali' },
  { value: 'waiting', label: 'Menunggu' },
  { value: 'in_progress', label: 'Diproses' },
  { value: 'resolved', label: 'Selesai' },
]
const productOptions = computed(() => [
  { value: '', label: 'Semua produk' },
  ...products.value.map((name) => ({ value: name, label: name })),
])

const selected = ref<string[]>([])
// aduan yang tidak lagi tampil (ganti halaman atau saringan) ikut lepas centang
watch(rows, (list) => {
  selected.value = selected.value.filter((id) => list.some((t) => t.id === id))
})

// kotak centang baru muncul setelah tombol "Pilih" diklik
const selecting = ref(false)
function toggleSelecting() {
  selecting.value = !selecting.value
  selected.value = []
}

function bulkDone() {
  selecting.value = false
  selected.value = []
  load()
}

// angka di tab: semua aduan yang perlu ditanggapi, tidak terpengaruh saringan
const attentionCount = ref<number>()
watch(rows, async () => {
  try {
    const data = await fetchTickets({
      history: '', search: '', status: '', attention: 'true', product: '', after: '',
    })
    attentionCount.value = data.total
  } catch {
    // gagal menghitung: angka lama dibiarkan
  }
})
</script>

<template>
  <h1>{{ text.title }}</h1>
  <p class="muted">
    Berisi aduan yang belum ditutup atau ditolak. Yang perlu ditanggapi ada di atas, urut prioritas
    lalu yang paling lama menunggu.
  </p>

  <div class="card">
    <p v-if="state === 'loading'" role="status">{{ text.loading }}</p>

    <div v-else-if="state === 'failed'" class="failed" role="alert">
      <span class="rejected">{{ text.failed }}</span>
      <button class="btn" type="button" @click="load">{{ text.retry }}</button>
    </div>

    <template v-else>
      <div class="tabs">
        <button class="tab" :class="{ on: attention }" type="button" :aria-pressed="attention" @click="attention = true">
          {{ text.attention }}<template v-if="attentionCount !== undefined"> ({{ attentionCount }})</template>
        </button>
        <button class="tab" :class="{ on: !attention }" type="button" :aria-pressed="!attention" @click="attention = false">
          {{ text.all }}
        </button>
        <button v-if="rows.length" class="tab select-toggle" type="button" :aria-pressed="selecting" @click="toggleSelecting">
          {{ selecting ? 'Batal' : 'Pilih aduan' }}
        </button>
      </div>

      <div class="filters">
        <input
          v-model="query"
          class="search"
          type="search"
          placeholder="Cari nomor atau judul aduan"
          aria-label="Cari nomor atau judul aduan"
        />
        <FilterSelect v-model="status" class="select" label="Status" :options="statusOptions" />
        <FilterSelect v-model="product" class="select" label="Produk" :options="productOptions" />
      </div>

      <BulkStatusBar :ids="selected" @done="bulkDone" />

      <p v-if="!rows.length" role="status">
        {{ attention && !query && !status && !product ? text.noAttention : text.noMatch }}
      </p>
      <TicketTable v-else v-model:selected="selected" :tickets="rows" :selectable="selecting" />

      <div class="pager">
        <span class="muted">
          {{ rows.length ? `${page * 10 + 1}–${page * 10 + rows.length} dari ${total} aduan` : '0 aduan' }}
        </span>
        <div class="buttons">
          <button class="btn" type="button" :disabled="page === 0" @click="previous">{{ text.previous }}</button>
          <button class="btn" type="button" :disabled="!hasNext" @click="next">{{ text.next }}</button>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.card {
  margin-top: 20px;
}

.tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 24px;
  margin-bottom: 16px;
  border-bottom: 1px solid var(--line);
}

.tab {
  padding: 12px 4px;
  border: 0;
  border-bottom: 3px solid transparent;
  background: transparent;
  color: var(--muted);
  font: inherit;
  font-weight: 600;
  cursor: pointer;
}

.tab.on {
  border-bottom-color: var(--action);
  color: var(--action);
}

.select-toggle {
  margin-left: auto;
  color: var(--action);
}

.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 16px;
}

.search {
  flex: 1 1 280px;
  min-height: 44px;
  padding: 8px 12px;
  border: 1px solid var(--control);
  border-radius: 6px;
  background: var(--surface);
  color: var(--text);
  font: inherit;
}

.select {
  flex: 0 1 220px;
  min-width: 160px;
}

/* label disembunyikan dari tampilan, tetap terbaca pembaca layar */
.select :deep(.label) {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}

.failed,
.pager,
.buttons {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.pager {
  margin-top: 16px;
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>