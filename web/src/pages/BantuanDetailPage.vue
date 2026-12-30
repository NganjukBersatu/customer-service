<script setup lang="ts">
import { computed, inject, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import AduanBadge from '../components/AduanBadge.vue'
import AddPhotos from '../domains/bantuan/AddPhotos.vue'
import ReopenDialog from '../domains/bantuan/ReopenDialog.vue'
import { errorMessage } from '../lib/api'
import { PRIORITY_META } from '../domains/ticket/ticket-api'
import {
  closeTicket,
  attachmentUrl,
  fetchHelpTicket,
  formatDate,
  helpProductKey,
  statusView,
  type HelpTicketDetail,
  CATEGORY_LABELS,
} from '../domains/bantuan/bantuan-api'
import { BANTUAN_TEXT as T } from '../domains/bantuan/bantuan-text'
import { formatDateTime } from '../foundation/format-date'
import ReplyBox from '../domains/bantuan/ReplyBox.vue'
import { helpUnread } from '../domains/bantuan/bantuan-unread'

const product = inject(helpProductKey)!
const route = useRoute()

const ticket = ref<HelpTicketDetail | null>(null)
const failed = ref('')
const closing = ref(false)
const closeError = ref('')
const dlg = ref<HTMLDialogElement | null>(null)
const inHistory = computed(
  () => ticket.value?.status === 'closed' || ticket.value?.status === 'rejected',
)

const steps = computed(() => {
  const s = ticket.value?.status
  const list =
    s === 'rejected'
      ? [
          { key: 'waiting', label: 'Menunggu' },
          { key: 'rejected', label: 'Ditolak' },
        ]
      : [
          { key: 'waiting', label: 'Menunggu' },
          s === 'reopened'
            ? { key: 'reopened', label: 'Dibuka kembali' }
            : { key: 'in_progress', label: 'Diproses' },
          { key: 'resolved', label: 'Perlu konfirmasi Anda' },
          { key: 'closed', label: 'Ditutup' },
        ]
  const now = list.findIndex((x) => x.key === s)
  return list.map((x, i) => ({ ...x, done: i <= now, current: i === now }))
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

async function load() {
  failed.value = ''
  ticket.value = null
  try {
    ticket.value = await fetchHelpTicket(product.value.code, String(route.params.id))
  } catch (e) {
    failed.value = errorMessage(e)
  }
}

// Berapa foto aduan yang masih boleh ditambahkan (5 per aduan, 10 dengan foto balasan).
const photosLeft = computed(() =>
  Math.min(5 - imagesOf().length, 10 - (ticket.value?.attachments.length ?? 0)),
)

// Muat ulang tanpa mengosongkan halaman, supaya pesan unggahan tidak hilang.
// silent: muat ulang otomatis; kalau gagal, halaman yang sedang dibaca dibiarkan.
async function refresh(silent = false) {
  const id = String(route.params.id)
  try {
    const fresh = await fetchHelpTicket(product.value.code, id)
    if (id === String(route.params.id)) ticket.value = fresh
  } catch (e) {
    if (!silent) failed.value = errorMessage(e)
  }
}

// Ada notifikasi baru (angka dicek layout tiap 15 detik): ambil balasan dan status terbaru.
watch(helpUnread, (now, before) => {
  if (now > before && ticket.value) void refresh(true)
})

async function confirmClose() {
  if (!ticket.value || closing.value) return
  closing.value = true
  closeError.value = ''
  try {
    await closeTicket(product.value.code, ticket.value.id)
    dlg.value?.close()
    await load()
  } catch (e) {
    closeError.value = errorMessage(e)
  } finally {
    closing.value = false
  }
}

const reopenDlg = ref<InstanceType<typeof ReopenDialog> | null>(null)
const uploadFailed = ref<string[]>([])

function imagesOf(replyId?: string) {
  return (ticket.value?.attachments ?? []).filter((a) => a.reply_id === replyId)
}

async function onReopened(failedFiles: string[]) {
  uploadFailed.value = failedFiles
  await load()
}

watch(() => route.params.id, load, { immediate: true })
</script>

<template>
  <div>
    <RouterLink
      class="bn-back"
      :to="{ name: inHistory ? 'bantuan-riwayat' : 'bantuan-daftar', params: { code: product.code } }"
    >
      {{ inHistory ? T.backToHistory : T.backToList }}
    </RouterLink>

    <div v-if="failed" class="banner rejected" role="alert">
      <AppIcon name="circle-alert" />
      <span>{{ failed }}</span>
      <button type="button" class="btn" @click="load">{{ T.retry }}</button>
    </div>

    <p v-else-if="!ticket" class="muted" role="status">Memuat aduan...</p>

    <article v-else class="card bn-detail">
      <span class="tkt muted">{{ ticket.ticket_number }}</span>
      <h1>{{ ticket.title }}</h1>
      <div class="bn-btns">
        <AduanBadge :value="PRIORITY_META[ticket.priority].label.toLowerCase()" />
        <AduanBadge
          :value="ticket.status"
          :label="
            ticket.status === 'resolved' || ticket.status === 'closed'
              ? statusView(ticket).label
              : ''
          "
        />
        <strong v-if="round > 1" style="align-self: center">Pengerjaan ke-{{ round }}</strong>
      </div>
      <p class="muted">{{ CATEGORY_LABELS[ticket.category] ?? ticket.category }}, {{ formatDate(ticket.created_at) }}</p>

      <ol class="bn-steps">
        <li
          v-for="s in steps"
          :key="s.key"
          :class="{ done: s.done }"
          :aria-current="s.current ? 'step' : undefined"
        >
          {{ s.label }}
        </li>
      </ol>

      <h2>Isi aduan</h2>
      <p class="bn-text">{{ ticket.description }}</p>

      <div v-if="imagesOf().length" class="bn-imgs">
        <a
          v-for="(img, i) in imagesOf()"
          :key="img.id"
          :href="attachmentUrl(product.code, ticket.id, img.id)"
          target="_blank"
          rel="noopener"
        >
          <img :src="attachmentUrl(product.code, ticket.id, img.id)" :alt="`Lampiran ${i + 1}`" />
        </a>
      </div>

      <AddPhotos
        v-if="!inHistory"
        :key="ticket.id"
        :code="product.code"
        :ticket-id="ticket.id"
        :max="photosLeft"
        @uploaded="refresh()"
      />

      <h2>Tanggapan tim</h2>
      <p v-if="!ticket.replies.length" class="muted">Belum ada balasan dari CS.</p>
      <template v-for="r in thread" :key="r.id">
        <p v-if="r.newRound && r.round > 1"><strong>Pengerjaan ke-{{ r.round }}</strong></p>
        <div class="bn-reply">
          <small class="muted">
            {{ r.author === 'cs' ? 'Tim CS' : r.is_follow_up ? 'Balasan Anda' : 'Anda (belum selesai)' }}, {{ formatDateTime(r.created_at) }}
          </small>
          <p class="bn-text">{{ r.body }}</p>
          <div v-if="imagesOf(r.id).length" class="bn-imgs">
            <a
              v-for="(img, i) in imagesOf(r.id)"
              :key="img.id"
              :href="attachmentUrl(product.code, ticket.id, img.id)"
              target="_blank"
              rel="noopener"
            >
              <img :src="attachmentUrl(product.code, ticket.id, img.id)" :alt="`Foto ${i + 1}`" />
            </a>
          </div>
        </div>
      </template>

      <ReplyBox
        v-if="ticket.status === 'waiting' || ticket.status === 'in_progress' || ticket.status === 'reopened'"
        :key="ticket.id"
        :code="product.code"
        :ticket-id="ticket.id"
        :used="ticket.attachments.length"
        @done="(failed) => { uploadFailed = failed; refresh() }"
      />

      <p v-if="ticket.status === 'resolved' && ticket.auto_close_at" class="muted">
        {{ T.autoClose(formatDate(ticket.auto_close_at)) }}
      </p>
      <div v-if="ticket.status === 'resolved'" class="bn-btns bn-finish">
        <button type="button" class="btn primary" @click="dlg?.showModal()">{{ T.finish }}</button>
        <button type="button" class="btn" @click="reopenDlg?.open()">{{ T.notFixed }}</button>
      </div>
    </article>

    <dialog ref="dlg" aria-labelledby="bn-detail-close">
      <h2 id="bn-detail-close">{{ T.closeTitle }}</h2>
      <p class="muted">{{ T.closeWarning }}</p>
      <p v-if="closeError" class="err" role="alert">{{ closeError }}</p>
      <div class="bn-actions">
        <button type="button" class="btn" @click="dlg?.close()">{{ T.cancel }}</button>
        <button type="button" class="btn primary" :disabled="closing" @click="confirmClose">
          {{ closing ? T.closing : T.closeYes }}
        </button>
      </div>
    </dialog>

    <p v-if="uploadFailed.length" class="err" role="alert">
      {{ T.uploadFailed }} {{ uploadFailed.join(', ') }}
    </p>
    <ReopenDialog
      v-if="ticket"
      ref="reopenDlg"
      :code="product.code"
      :ticket-id="ticket.id"
      :used="ticket.attachments.length"
      @done="onReopened"
    />
  </div>
</template>