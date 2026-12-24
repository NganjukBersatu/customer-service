<script setup lang="ts">
import { computed, inject, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import AduanBadge from '../components/AduanBadge.vue'
import { errorMessage } from '../lib/api'
import { PRIORITY_META } from '../domains/ticket/ticket-api'
import {
  closeTicket,
  attachmentUrl,
  fetchHelpTicket,
  formatDate,
  helpProductKey,
  reopenTicket,
  statusView,
  type HelpTicketDetail,
} from '../domains/bantuan/bantuan-api'
import { BANTUAN_TEXT as T } from '../domains/bantuan/bantuan-text'
import { formatDateTime } from '../foundation/format-date'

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
          { key: 'in_progress', label: 'Diproses' },
          { key: 'resolved', label: 'Selesai' },
          { key: 'closed', label: 'Ditutup' },
        ]
  const now = list.findIndex((x) => x.key === s)
  return list.map((x, i) => ({ ...x, done: i <= now, current: i === now }))
})

const thread = computed(() => {
  let round = 1
  return (ticket.value?.replies ?? []).map((r, i) => {
    const reopened = !!r.author && r.author !== 'cs'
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

const reopenDlg = ref<HTMLDialogElement | null>(null)
const reason = ref('')
const reopening = ref(false)
const reopenError = ref('')

function openReopen() {
  reason.value = ''
  reopenError.value = ''
  reopenDlg.value?.showModal()
}

async function confirmReopen() {
  if (!ticket.value || reopening.value || !reason.value.trim()) return
  reopening.value = true
  reopenError.value = ''
  try {
    ticket.value = await reopenTicket(product.value.code, ticket.value.id, reason.value.trim())
    reopenDlg.value?.close()
  } catch (e) {
    reopenError.value = errorMessage(e)
  } finally {
    reopening.value = false
  }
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
        <strong style="align-self: center">Aduan ke-{{ round }}</strong>
      </div>
      <p class="muted">{{ ticket.category }}, {{ formatDate(ticket.created_at) }}</p>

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

      <div v-if="ticket.attachments.length" class="bn-imgs">
        <a
          v-for="(img, i) in ticket.attachments"
          :key="img.id"
          :href="attachmentUrl(product.code, ticket.id, img.id)"
          target="_blank"
          rel="noopener"
        >
          <img
            :src="attachmentUrl(product.code, ticket.id, img.id)"
            :alt="`Lampiran ${i + 1}`"
            loading="lazy"
          />
        </a>
      </div>

      <h2>Tanggapan tim</h2>
      <p v-if="!ticket.replies.length" class="muted">Belum ada balasan dari CS.</p>
      <template v-for="r in thread" :key="r.id">
        <p v-if="r.newRound"><strong>Aduan ke-{{ r.round }}</strong></p>
        <div class="bn-reply">
          <small class="muted">
            {{ r.author === 'cs' ? 'Tim CS' : 'Anda (belum selesai)' }}, {{ formatDateTime(r.created_at) }}
          </small>
          <p class="bn-text">{{ r.body }}</p>
        </div>
      </template>

      <div v-if="ticket.status === 'resolved'" class="bn-btns bn-finish">
        <button type="button" class="btn primary" @click="dlg?.showModal()">{{ T.finish }}</button>
        <button type="button" class="btn" @click="openReopen">{{ T.notFixed }}</button>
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

    <dialog ref="reopenDlg" aria-labelledby="bn-reopen">
      <h2 id="bn-reopen">{{ T.reopenTitle }}</h2>
      <p class="muted">{{ T.reopenHint }}</p>
      <label for="bn-reason">{{ T.reopenReason }}</label>
      <textarea id="bn-reason" v-model="reason" maxlength="1000"></textarea>
      <p v-if="reopenError" class="err" role="alert">{{ reopenError }}</p>
      <div class="bn-actions">
        <button type="button" class="btn" @click="reopenDlg?.close()">{{ T.cancel }}</button>
        <button
          type="button"
          class="btn primary"
          :disabled="reopening || !reason.trim()"
          @click="confirmReopen"
        >
          {{ reopening ? T.reopening : T.reopenYes }}
        </button>
      </div>
    </dialog>
  </div>
</template>