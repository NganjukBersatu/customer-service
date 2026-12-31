<script setup lang="ts">
import { computed } from 'vue'
import FilterSelect from '../domains/ticket/FilterSelect.vue'
import { STATUS_META } from '../lib/status'
import TicketTable from '../domains/ticket/TicketTable.vue'
import { TICKET_TEXT as text } from '../domains/ticket/ticket-text'
import { useTicketList } from '../domains/ticket/use-ticket-list'

const { total, rows, products, state, query, status, product, page, hasNext, load, next, previous } =
  useTicketList(true)

const statusOptions = [
  { value: '', label: 'Semua status' },
  { value: 'closed', label: STATUS_META.closed.label },
  { value: 'rejected', label: STATUS_META.rejected.label },
]
const productOptions = computed(() => [
  { value: '', label: 'Semua produk' },
  ...products.value.map((name) => ({ value: name, label: name })),
])
</script>

<template>
  <h1>Riwayat aduan</h1>
  <p class="muted">Aduan yang sudah ditutup atau ditolak.</p>

  <div class="card">
    <p v-if="state === 'loading'" role="status">{{ text.loading }}</p>
    <div v-else-if="state === 'failed'" role="alert">
      <p class="rejected">{{ text.failed }}</p>
      <button class="btn" type="button" @click="load">{{ text.retry }}</button>
    </div>
    <template v-else>
      <div class="filters">
        <input v-model="query" class="search" type="search" :placeholder="text.search" :aria-label="text.search" />
        <FilterSelect v-model="status" class="select" label="Status" :options="statusOptions" />
        <FilterSelect v-model="product" class="select" label="Produk" :options="productOptions" />
      </div>
      <p v-if="!rows.length" role="status">Tidak ada aduan di riwayat yang bisa ditampilkan.</p>
      <TicketTable v-else :tickets="rows" />
      <div class="pager">
        <span class="muted">{{ rows.length ? `${page * 10 + 1}–${page * 10 + rows.length} dari ${total} aduan` : '0 aduan' }}</span>
        <div>
          <button class="btn" type="button" :disabled="page === 0" @click="previous">
            {{ text.previous }}
          </button>
          <button class="btn" type="button" :disabled="!hasNext" @click="next">
            {{ text.next }}
          </button>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.card { margin-top: 20px; }
.pager { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 12px; margin-top: 16px; }
.pager div { display: flex; gap: 8px; }
.btn:disabled { opacity: 0.5; cursor: not-allowed; }
.filters { display: flex; flex-wrap: wrap; gap: 12px; margin-bottom: 16px; }
.search { flex: 1 1 280px; min-height: 44px; padding: 8px 12px; border: 1px solid var(--control); border-radius: 6px; background: var(--surface); color: var(--text); font: inherit; }
.select { flex: 0 1 220px; min-width: 160px; }
.select :deep(.label) { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
</style>