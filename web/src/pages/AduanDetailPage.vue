<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { refreshUnread, unreadCount } from '../domains/notification/unread'
import { markTicketRead } from '../domains/notification/notification-api'
import { RouterLink, useRoute } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import { formatDate, formatDateTime } from '../foundation/format-date'
import AduanBadge from '../components/AduanBadge.vue'
import {
  attachmentUrl,
  fetchTicket,
  PRIORITY_META,
  type TicketDetail,
} from '../domains/ticket/ticket-api'
import TicketFollowUp from '../domains/ticket/TicketFollowUp.vue'
import TicketGroup from '../domains/ticket/TicketGroup.vue'

const route = useRoute()
const ticket = ref<TicketDetail>()
const loading = ref(true)

const steps = computed(() => {
  const status = ticket.value?.status ?? 'waiting'
  const labels =
    status === 'rejected'
      ? ['Menunggu', 'Diproses', 'Ditolak']
      : ['Menunggu', status === 'reopened' ? 'Dibuka kembali' : 'Diproses', 'Selesai', 'Ditutup']
  const now = { waiting: 0, in_progress: 1, reopened: 1, resolved: 2, rejected: 2, closed: 3 }[status]
  return labels.map((label, i) => ({
    label,
    current: i === now,
    done: i < now,
    note: i === now ? 'Saat ini' : i < now ? 'Sudah' : 'Belum',
  }))
})

const thread = computed(() => {
  let round = 1
  return (ticket.value?.replies ?? []).map((r, i) => {
    const reopened = r.author === 'client' && !r.is_follow_up
    if (reopened) round++
    return { ...r, round, newRound: i === 0 || reopened }
  })
})
const round = computed(() => thread.value[thread.value.length - 1]?.round ?? 1)

// Teks kosong berarti foto awal aduan.
function imagesOf(replyId = '') {
  return (ticket.value?.attachments ?? []).filter((a) => a.reply_id === replyId)
}

const updated = ref(false)

// aduan sudah dilihat: notifikasinya ditandai terbaca
async function markSeen(id: string) {
  try {
    await markTicketRead(id)
    await refreshUnread()
  } catch {
    // gagal menandai: aduan tetap tampil, dicoba lagi saat dibuka berikutnya
  }
}

async function load() {
  try {
    ticket.value = await fetchTicket(String(route.params.id))
    updated.value = false
    markSeen(ticket.value.id)
  } catch {
    ticket.value = undefined
  }
  loading.value = false
}


// ada notifikasi baru: cek apakah aduan yang sedang dibuka ini berubah
watch(unreadCount, async (now, before) => {
  const current = ticket.value
  if (now <= before || !current) return
  try {
    const latest = await fetchTicket(current.id)
    if (latest.version !== current.version) updated.value = true
  } catch {
    // gagal mengecek: halaman dibiarkan apa adanya
  }
})
onMounted(load)
// Gambar diambil lewat authFetch karena <img> tidak bisa membawa tanda login.
import { onBeforeUnmount as beforeLeave, ref as imageRef, watch as watchImages } from 'vue'
import { authFetch } from '../lib/session'

const images = imageRef<Record<string, string>>({})
watchImages(
  () => ticket.value?.attachments,
  async (list) => {
    const ticketId = ticket.value?.id
    if (!ticketId) return
    for (const a of list ?? []) {
      if (images.value[a.id]) continue
      try {
        const res = await authFetch(attachmentUrl(ticketId, a.id))
        if (res.ok) images.value[a.id] = URL.createObjectURL(await res.blob())
      } catch {
        // gambar gagal dimuat: dicoba lagi saat aduan dimuat ulang
      }
    }
  },
  { immediate: true },
)
beforeLeave(() => Object.values(images.value).forEach((url) => URL.revokeObjectURL(url)))
</script>

<template>
  <RouterLink to="/cs/aduan">Kembali ke Daftar aduan</RouterLink>

  <div class="card">
    <p v-if="loading" role="status">Memuat aduan…</p>
    <div v-else-if="!ticket" role="alert">
      <p>Aduan tidak dapat dimuat.</p>
      <button class="btn" type="button" @click="loading = true; load()">Coba lagi</button>
    </div>
    <template v-else>
      <p class="number">{{ ticket.ticket_number }}</p>
      <h1>{{ ticket.title }}</h1>
      <p class="muted">
        Ubah status aduan dan tulis tanggapan untuk pelapor. Tanggapan wajib diisi untuk status
        Selesai atau Ditolak. Saat memilih Selesai, kamu bisa sekaligus membuat pengumuman publik.
      </p>
      <div class="badges">
        <AduanBadge :value="PRIORITY_META[ticket.priority].label.toLowerCase()" />
        <AduanBadge :value="ticket.status" />
        <strong v-if="round > 1" style="align-self: center">Aduan ke-{{ round }}</strong>
      </div>
      <p class="muted">
        {{ ticket.product_name }}, {{ ticket.category }}, {{ formatDate(ticket.created_at) }}
      </p>
      <p class="muted">
        Pelapor: <strong>{{ ticket.reporter_name || ticket.reporter_id || 'tidak tercatat' }}</strong>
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

      <template v-if="imagesOf().length">
        <h2>Lampiran gambar</h2>
        <ul class="gallery">
          <li v-for="(a, i) in imagesOf()" :key="a.id">
            <a :href="images[a.id]" target="_blank" rel="noopener">
              <img :src="images[a.id]" :alt="`Lampiran gambar ${i + 1}`" />
            </a>
          </li>
        </ul>
      </template>

      <h2>Tanggapan tim</h2>
      <p v-if="!ticket.replies.length" class="muted">Belum ada balasan dari CS.</p>
      <template v-for="r in thread" :key="r.id">
        <p v-if="r.newRound && round > 1"><strong>Aduan ke-{{ r.round }}</strong></p>
        <div class="reply">
          <span class="muted">
            {{ r.author === 'cs' ? r.cs_name || 'CS' : r.is_follow_up ? 'Balasan klien' : 'Klien (belum selesai)' }},            {{ formatDateTime(r.created_at) }}
          </span>
          <p>{{ r.body }}</p>
          <ul v-if="imagesOf(r.id).length" class="gallery">
            <li v-for="(a, i) in imagesOf(r.id)" :key="a.id">
              <a :href="images[a.id]" target="_blank" rel="noopener">
                <img :src="images[a.id]" :alt="`Foto dari klien ${i + 1}`" />
              </a>
            </li>
          </ul>
        </div>
      </template>

      <TicketGroup :key="`${ticket.id}-${ticket.version}`" :ticket-id="ticket.id" />
      <TicketFollowUp v-if="ticket.status !== 'closed'" :ticket="ticket" @saved="load" />
      <div v-if="updated" class="updated" role="status">
        <span>Ada pembaruan pada aduan ini.</span>
        <button class="btn primary" type="button" @click="load">Muat ulang</button>
      </div>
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
.reply { margin-bottom: 16px; padding-left: 12px; border-left: 3px solid var(--line); }
.reply p { margin: 4px 0 8px; }
.gallery { display: flex; flex-wrap: wrap; gap: 12px; margin: 0; padding: 0; list-style: none; }
.gallery a { display: block; line-height: 0; border: 1px solid var(--line); border-radius: 6px; overflow: hidden; }
.gallery a:focus-visible { outline: 2px solid var(--action); outline-offset: 2px; }
.gallery img { width: 160px; height: 120px; object-fit: cover; }
.updated { position: sticky; bottom: 16px; display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; margin-top: 16px; padding: 12px 16px; background: var(--selected); border: 1px solid var(--action); border-radius: 8px; }
.badges { display: flex; flex-wrap: wrap; gap: 12px; }
</style>