<script setup lang="ts">
import TicketFilter from '../domains/ticket/TicketFilter.vue'
import TicketTable from '../domains/ticket/TicketTable.vue'
import { TICKET_TEXT as text } from '../domains/ticket/ticket-text'
import { useTicketList } from '../domains/ticket/use-ticket-list'

const { rows, products, state, query, status, product, page, hasNext, load, next, previous } =
  useTicketList(true)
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
      <TicketFilter
        v-model:query="query"
        v-model:status="status"
        v-model:product="product"
        :products="products"
        :statuses="['closed', 'rejected']"
      />
      <p v-if="!rows.length" role="status">Tidak ada aduan di riwayat yang bisa ditampilkan.</p>
      <TicketTable v-else :tickets="rows" />
      <div class="pager">
        <span class="muted">{{ text.showing(rows.length) }}</span>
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
</style>