<script setup lang="ts">
import AppIcon from '../components/AppIcon.vue'
import TicketFilter from '../domains/ticket/TicketFilter.vue'
import TicketTable from '../domains/ticket/TicketTable.vue'
import { TICKET_TEXT as text } from '../domains/ticket/ticket-text'
import { useTicketList } from '../domains/ticket/use-ticket-list'

const { total, attention, rows, products, state, query, status, product, page, hasNext, filtering, load, next, previous } =
  useTicketList()
</script>

<template>
  <h1>{{ text.title }}</h1>
  <p class="muted">{{ text.subtitle }}</p>

  <div class="card">
    <p v-if="state === 'loading'" role="status">{{ text.loading }}</p>

    <div v-else-if="state === 'failed'" class="failed" role="alert">
      <span class="rejected">{{ text.failed }}</span>
      <button class="btn" type="button" @click="load">{{ text.retry }}</button>
    </div>

    <p v-else-if="!rows.length && !filtering && page === 0" role="status">
      <b>{{ text.emptyTitle }}</b><br />{{ text.emptyHint }}
    </p>

    <template v-else>
      <TicketFilter
        v-model:query="query"
        v-model:status="status"
        v-model:product="product"
        :products="products"
        :statuses="['waiting', 'in_progress', 'resolved']"
      />
      <div class="tabs">
        <button class="btn" :class="{ primary: attention }" type="button" :aria-pressed="attention" @click="attention = true">
          {{ text.attention }}
        </button>
        <button class="btn" :class="{ primary: !attention }" type="button" :aria-pressed="!attention" @click="attention = false">
          {{ text.all }}
        </button>
      </div>
      <p v-if="!rows.length" role="status">
        {{ attention && !query && !status && !product ? text.noAttention : text.noMatch }}
      </p>
      <TicketTable v-else :tickets="rows" />
      <div class="pager">
        <span class="muted">
          {{ rows.length ? `${page * 10 + 1}–${page * 10 + rows.length} dari ${total} aduan` : '0 aduan' }}
        </span>
        <div class="buttons">
          <button class="btn" type="button" :disabled="page === 0" @click="previous">
            <AppIcon name="chevron-left" />{{ text.previous }}
          </button>
          <button class="btn" type="button" :disabled="!hasNext" @click="next">
            {{ text.next }}<AppIcon name="chevron-right" />
          </button>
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
  gap: 8px;
  margin-bottom: 12px;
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