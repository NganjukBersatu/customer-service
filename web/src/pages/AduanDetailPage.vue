<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import { formatDate, formatDateTime } from '../foundation/format-date'
import { STATUS_META } from '../lib/status'
import {
  attachmentUrl,
  fetchTicket,
  PRIORITY_META,
  type TicketDetail,
} from '../domains/ticket/ticket-api'
import TicketFollowUp from '../domains/ticket/TicketFollowUp.vue'

const route = useRoute()
const ticket = ref<TicketDetail>()
const loading = ref(true)

const steps = computed(() => {
  const status = ticket.value?.status ?? 'waiting'
  const labels =
    status === 'rejected'
      ? ['Menunggu', 'Diproses', 'Ditolak']
      : ['Menunggu', 'Diproses', 'Selesai', 'Ditutup']
  const now = { waiting: 0, in_progress: 1, resolved: 2, rejected: 2, closed: 3 }[status]
  return labels.map((label, i) => ({
    label,
    current: i === now,
    done: i < now,
    note: i === now ? 'Saat ini' : i < now ? 'Sudah' : 'Belum',
  }))
})

async function load() {
  try {
    ticket.value = await fetchTicket(String(route.params.id))
  } catch {
    ticket.value = undefined
  }
  loading.value = false
}
onMounted(load)
</script>

<template>
  <RouterLink to="/cs/aduan">Kembali ke Daftar aduan</RouterLink>

  <div class="card">
    <p v-if="loading" role="status">Memuat aduan…</p>
    <p v-else-if="!ticket" role="alert">Aduan tidak dapat dimuat.</p>
    <template v-else>
      <p class="number">{{ ticket.ticket_number }}</p>
      <h1>{{ ticket.title }}</h1>
      <span class="st" :class="STATUS_META[ticket.status].css">
        <AppIcon :name="STATUS_META[ticket.status].icon" />{{ STATUS_META[ticket.status].label }}
      </span>
      <p class="muted">
        {{ ticket.product_name }}, {{ ticket.category }}, prioritas
        {{ PRIORITY_META[ticket.priority].label.toLowerCase() }}, {{ formatDate(ticket.created_at) }}
      </p>

      <ol class="steps">
        <li v-for="s in steps" :key="s.label" :class="{ current: s.current, done: s.done }">
          <span class="name">
            <AppIcon v-if="s.current" name="loader" />
            <AppIcon v-else-if="s.done" name="circle-check" />
            <span v-else class="ring"></span>
            {{ s.label }}
          </span>
          <small>{{ s.note }}</small>
        </li>
      </ol>

      <h2>Isi aduan</h2>
      <p>{{ ticket.description }}</p>

      <template v-if="ticket.attachments.length">
        <h2>Lampiran gambar</h2>
        <ul class="gallery">
          <li v-for="(a, i) in ticket.attachments" :key="a.id">
            <a
              :href="attachmentUrl(ticket.id, a.id)"
              target="_blank"
              rel="noopener"
              :aria-label="`Buka gambar ${i + 1} dari ${ticket.attachments.length} di tab baru`"
            >
              <img
                :src="attachmentUrl(ticket.id, a.id)"
                :alt="`Lampiran gambar ${i + 1} dari ${ticket.attachments.length}`"
                width="160"
                height="120"
                loading="lazy"
              />
            </a>
          </li>
        </ul>
      </template>

      <h2>Tanggapan tim</h2>
      <p v-if="!ticket.replies.length" class="muted">Belum ada balasan dari CS.</p>
      <p v-for="r in ticket.replies" :key="r.id">
        <span class="muted">{{ formatDateTime(r.created_at) }}</span><br />{{ r.body }}
      </p>

         <TicketFollowUp v-if="ticket.status !== 'closed'" :ticket="ticket" @saved="load" />
    </template>
  </div>
</template>

<style scoped>
.card { margin-top: 20px; padding: 20px; }
.number { font-family: ui-monospace, Consolas, monospace; }
h1 { margin: 0 0 8px; font-size: 24px; }
h2 { margin: 24px 0 12px; font-size: 16px; }
.steps { display: grid; grid-template-columns: repeat(auto-fit, minmax(110px, 1fr)); gap: 8px; margin: 16px 0; padding: 0; list-style: none; }
.steps li { display: grid; gap: 4px; padding-top: 12px; border-top: 3px solid var(--line); color: var(--muted); font-size: 12px; }
.steps li.current, .steps li.done { border-top-color: var(--action); }
.steps li.current .name { color: var(--action); font-weight: 600; }
.name { display: flex; align-items: center; gap: 6px; }
.ring { width: 14px; height: 14px; border: 2px solid currentColor; border-radius: 50%; }
.gallery { display: flex; flex-wrap: wrap; gap: 12px; margin: 0; padding: 0; list-style: none; }
.gallery a { display: block; line-height: 0; border: 1px solid var(--line); border-radius: 6px; overflow: hidden; }
.gallery a:focus-visible { outline: 2px solid var(--action); outline-offset: 2px; }
.gallery img { width: 160px; height: 120px; object-fit: cover; }
</style>