<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import AppIcon from '../../components/AppIcon.vue'
import AduanBadge from '../../components/AduanBadge.vue'
import { formatDate } from '../../foundation/format-date'
import { fetchGroupMarks, PRIORITY_META, type Ticket } from './ticket-api'
import { TICKET_TEXT as text } from './ticket-text'

const props = defineProps<{ tickets: Ticket[]; selectable?: boolean }>()
// id aduan yang dicentang untuk diubah sekaligus
const selected = defineModel<string[]>('selected', { default: () => [] })
const allSelected = computed(
  () => props.tickets.length > 0 && props.tickets.every((t) => selected.value.includes(t.id)),
)
function selectAll(e: Event) {
  selected.value = (e.target as HTMLInputElement).checked ? props.tickets.map((t) => t.id) : []
}
const showFlag = computed(() =>
  props.tickets.some((t) => t.status !== 'closed' && t.status !== 'rejected'),
)

// id aduan -> jumlah anggota kelompoknya
const groups = ref<Record<string, number>>({})
watch(
  () => props.tickets,
  async () => {
    try {
      groups.value = Object.fromEntries((await fetchGroupMarks()).map((g) => [g.ticket_id, g.size]))
    } catch {
      // penanda kelompok gagal dimuat: daftar tetap tampil
    }
  },
  { immediate: true },
)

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

// Disorot hanya kalau prioritas tinggi dan aduannya belum selesai.
function isUrgent(t: Ticket) {
  return (
    PRIORITY_META[t.priority].label === 'Tinggi' &&
    (t.status === 'waiting' || t.status === 'in_progress' || t.status === 'reopened')
  )
}

function ago(t: Ticket) {
  let time = new Date(t.last_activity_at).getTime()
  if (!(time > Date.UTC(2000, 0))) time = new Date(t.created_at).getTime()
  const minutes = Math.floor((Date.now() - time) / 60000)
  if (minutes < 1) return 'Baru saja'
  if (minutes < 60) return `${minutes} menit lalu`
  if (minutes < 1440) return `${Math.floor(minutes / 60)} jam lalu`
  return `${Math.floor(minutes / 1440)} hari lalu`
}
</script>

<template>
  <label v-if="selectable" class="select-all-mobile">
    <input type="checkbox" :checked="allSelected" @change="selectAll" /> Pilih semua
  </label>
  <div class="scroll">
    <table>
      <thead>
        <tr>
          <th v-if="selectable">
            <input type="checkbox" aria-label="Pilih semua aduan" :checked="allSelected" @change="selectAll" />
          </th>
          <th>{{ text.number }}</th>
          <th>{{ text.subject }}</th>
          <th v-if="showFlag">{{ text.flag }}</th>
          <th>{{ text.product }}</th>
          <th>{{ text.priority }}</th>
          <th>{{ text.status }}</th>
          <th>{{ text.lastActivity }}</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="t in tickets"
          :key="t.id"
          :class="{ open: expanded.has(t.id), urgent: isUrgent(t) }"
        >
          <td v-if="selectable" data-label="Pilih" class="col-check">
            <input v-model="selected" type="checkbox" :value="t.id" :aria-label="`Pilih ${t.ticket_number}`" />
          </td>
          <td :data-label="text.number" class="number">{{ t.ticket_number }}</td>
          <td :data-label="text.subject" class="col-subject">
            <RouterLink :to="`/cs/aduan/${t.id}`">{{ t.title }}</RouterLink>
            <span v-if="groups[t.id]" class="flag group">Kelompok · {{ groups[t.id] }}</span>
          </td>
          <td v-if="showFlag" :data-label="text.flag" class="col-flag">
            <span v-if="t.flag" class="flag">{{ t.flag === 'new' ? text.flagNew : text.flagClient }}</span>
            <span v-else class="muted">Sudah ditangani</span>
          </td>
          <td :data-label="text.product" class="col-product detail">{{ t.product_name }}</td>
          <td :data-label="text.priority" class="col-priority detail">
            <AduanBadge :value="PRIORITY_META[t.priority].label.toLowerCase()" />
          </td>
          <td :data-label="text.status" class="col-status">
            <AduanBadge :value="t.status" />
          </td>
          <td :data-label="text.lastActivity" class="col-date detail">{{ ago(t) }}</td>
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

.flag {
  border: 1px solid var(--control);
  border-radius: 999px;
  padding: 2px 10px;
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
}

.group {
  margin-left: 8px;
}

.number {
  font-family: ui-monospace, Consolas, monospace;
  white-space: nowrap;
}

input[type='checkbox'] {
  width: 18px;
  height: 18px;
}

.select-all-mobile {
  display: none;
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

/* Sorotan aduan prioritas tinggi yang belum selesai. */
.urgent td {
  background: #fef2f2;
}

.urgent td:first-child {
  box-shadow: inset 4px 0 0 #b91c1c;
}

.urgent .col-subject a {
  font-weight: 700;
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

  .select-all-mobile {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;
  }

  tr {
    display: flex;
    flex-direction: column;
    border: 1px solid var(--line);
    border-radius: 8px;
    padding: 8px 12px;
    margin-bottom: 12px;
  }

  tr.urgent {
    background: #fef2f2;
    border-left: 4px solid #b91c1c;
  }

  .urgent td:first-child {
    box-shadow: none;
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

    .col-flag {
    order: 2;
  }

  td.none {
    display: none;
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