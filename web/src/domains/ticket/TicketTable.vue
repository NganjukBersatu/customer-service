<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink } from 'vue-router'
import AppIcon from '../../components/AppIcon.vue'
import { formatDate } from '../../foundation/format-date'
import { STATUS_META } from '../../lib/status'
import { PRIORITY_META, type Ticket } from './ticket-api'
import { TICKET_TEXT as text } from './ticket-text'

defineProps<{ tickets: Ticket[] }>()

// Hanya dipakai di tampilan mobile: id aduan yang rinciannya sedang dibuka.
const expanded = ref<Set<string>>(new Set())

function toggle(id: string) {
  const next = new Set(expanded.value)
  if (next.has(id)) {
    next.delete(id)
  } else {
    next.add(id)
  }
  expanded.value = next
}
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
        <tr v-for="t in tickets" :key="t.id" :class="{ open: expanded.has(t.id) }">
          <td :data-label="text.number" class="number">{{ t.ticket_number }}</td>
          <td :data-label="text.subject" class="col-subject">
            <RouterLink :to="`/cs/aduan/${t.id}`">{{ t.title }}</RouterLink>
          </td>
          <td :data-label="text.product" class="col-product detail">{{ t.product_name }}</td>
          <td :data-label="text.priority" class="col-priority detail">
            <span class="st" :class="PRIORITY_META[t.priority].css">
              {{ PRIORITY_META[t.priority].label }}
            </span>
          </td>
          <td :data-label="text.status" class="col-status">
            <span class="st" :class="STATUS_META[t.status].css">
              <AppIcon :name="STATUS_META[t.status].icon" />{{ STATUS_META[t.status].label }}
            </span>
          </td>
          <td :data-label="text.date" class="col-date detail">{{ formatDate(t.created_at) }}</td>
          <td class="toggle">
            <button
              class="btn"
              type="button"
              :aria-expanded="expanded.has(t.id)"
              @click="toggle(t.id)"
            >
              {{ expanded.has(t.id) ? text.hideDetails : text.showDetails }}
              <span class="chevron" :class="{ open: expanded.has(t.id) }">
                <AppIcon name="chevron-right" />
              </span>
            </button>
          </td>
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

/* Tombol buka-tutup hanya ada di mobile. */
.toggle {
  display: none;
}

.chevron {
  display: inline-flex;
  transform: rotate(90deg);
  transition: transform 0.2s;
}

.chevron.open {
  transform: rotate(-90deg);
}

@media (prefers-reduced-motion: reduce) {
  .chevron {
    transition: none;
  }
}

@media (max-width: 760px) {
  table,
  tbody {
    display: block;
  }

  thead {
    display: none;
  }

  tr {
    display: flex;
    flex-direction: column;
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

  /* Urutan tetap: ringkasan (nomor, judul, status) selalu di atas rincian. */
  .number {
    order: 1;
  }

  .col-subject {
    order: 2;
  }

  .col-status {
    order: 3;
  }

  .col-product {
    order: 4;
  }

  .col-priority {
    order: 5;
  }

  .col-date {
    order: 6;
  }

  tr:not(.open) .detail {
    display: none;
  }

  .toggle {
    display: flex;
    order: 7;
    padding-top: 8px;
  }

  .toggle::before {
    content: none;
  }

  .toggle .btn {
    width: 100%;
    min-height: 44px;
    justify-content: center;
    gap: 8px;
  }
}
</style>