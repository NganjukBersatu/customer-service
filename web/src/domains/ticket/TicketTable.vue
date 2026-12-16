<script setup lang="ts">
import { RouterLink } from 'vue-router'
import AppIcon from '../../components/AppIcon.vue'
import { formatDate } from '../../foundation/format-date'
import { STATUS_META } from '../../lib/status'
import { PRIORITY_META, type Ticket } from './ticket-api'
import { TICKET_TEXT as text } from './ticket-text'

defineProps<{ tickets: Ticket[] }>()
</script>

<template>
  <div class="scroll">
    <table>
      <thead>
        <tr>
          <th>{{ text.number }}</th>
          <th>{{ text.subject }}</th>
          <th>{{ text.product }}</th>
          <th>{{ text.priority }}</th>
          <th>{{ text.status }}</th>
          <th>{{ text.date }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="t in tickets" :key="t.id">
          <td :data-label="text.number" class="number">{{ t.ticket_number }}</td>
          <td :data-label="text.subject">
            <RouterLink :to="`/cs/aduan/${t.id}`">{{ t.title }}</RouterLink>
          </td>
          <td :data-label="text.product">{{ t.product_name }}</td>
          <td :data-label="text.priority">
            <span class="st" :class="PRIORITY_META[t.priority].css">
              {{ PRIORITY_META[t.priority].label }}
            </span>
          </td>
          <td :data-label="text.status">
            <span class="st" :class="STATUS_META[t.status].css">
              <AppIcon :name="STATUS_META[t.status].icon" />{{ STATUS_META[t.status].label }}
            </span>
          </td>
          <td :data-label="text.date">{{ formatDate(t.created_at) }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.scroll {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
}

th,
td {
  text-align: left;
  padding: 0 8px;
  height: 44px;
  border-bottom: 1px solid var(--line);
}

th {
  font-size: 12px;
  color: var(--muted);
}

.number {
  font-family: ui-monospace, Consolas, monospace;
  white-space: nowrap;
}

@media (max-width: 760px) {
  table,
  tbody,
  tr {
    display: block;
  }

  thead {
    display: none;
  }

  tr {
    border: 1px solid var(--line);
    border-radius: 8px;
    padding: 8px 12px;
    margin-bottom: 12px;
  }

  td {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    height: auto;
    min-height: 32px;
    border: 0;
    padding: 4px 0;
    text-align: right;
  }

  td::before {
    content: attr(data-label);
    color: var(--muted);
    font-size: 12px;
  }
}
</style>