<script setup lang="ts">
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import AduanBadge from '../components/AduanBadge.vue'
import { ApiError, errorMessage } from '../lib/api'
import { PRIORITY_META } from '../domains/ticket/ticket-api'
import ReopenDialog from '../domains/bantuan/ReopenDialog.vue'
import FilterSelect from '../domains/ticket/FilterSelect.vue'
import {
  STATUS_FILTERS,
  closeTicket,
  fetchHelpTicket,
  fetchHelpTickets,
  formatDate,
  helpProductKey,
  statusView,
  type HelpTicket,
} from '../domains/bantuan/bantuan-api'
import { BANTUAN_TEXT as T } from '../domains/bantuan/bantuan-text'

// history = true kalau halaman dibuka lewat route /riwayat
const props = defineProps<{ history?: boolean }>()
const product = inject(helpProductKey)!

// Pilihan saringan status berbeda untuk Daftar dan Riwayat
const filters = STATUS_FILTERS.filter(
  (s) => !s.value || ['closed', 'rejected'].includes(s.value) === props.history,
)

const items = ref<HelpTicket[]>([])
const total = ref(0)
const perPage = ref(8)
const page = ref(1)
const query = ref('')
const status = ref('')
const loadState = ref<'loading' | 'ok' | 'failed'>('loading')
const firstLoad = ref(true)
const message = ref('')

// Dialog konfirmasi menyelesaikan aduan
const dlg = ref<HTMLDialogElement | null>(null)
const target = ref<HelpTicket | null>(null)
const closing = ref(false)
const closeError = ref('')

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

let seq = 0
let timer: ReturnType<typeof setTimeout> | undefined

const hasFilter = computed(() => !!query.value.trim() || !!status.value)
const pages = computed(() => Math.max(1, Math.ceil(total.value / perPage.value)))
const from = computed(() => (page.value - 1) * perPage.value + 1)
const to = computed(() => from.value + items.value.length - 1)
const rows = computed(() =>
  items.value.map((t) => ({ t, view: statusView(t), prio: PRIORITY_META[t.priority] })),
)

async function load() {
  const mine = ++seq
  loadState.value = 'loading'
  try {
    const res = await fetchHelpTickets(product.value.code, {
      status: status.value,
      q: query.value.trim(),
      page: page.value,
      history: props.history,
    })
    if (mine !== seq) return
    items.value = res.items
    total.value = res.total
    perPage.value = res.per_page
    // Halaman kosong padahal masih ada data: pindah ke halaman terakhir.
    if (!res.items.length && res.total > 0 && page.value > 1) {
      page.value = Math.ceil(res.total / res.per_page)
      await load()
      return
    }
    loadState.value = 'ok'
    firstLoad.value = false
  } catch {
    if (mine === seq) loadState.value = 'failed'
  }
}

function goto(p: number) {
  if (p < 1 || p > pages.value || p === page.value) return
  page.value = p
  message.value = ''
  void load()
  window.scrollTo({ top: 0 })
}

function askClose(t: HelpTicket) {
  target.value = t
  closeError.value = ''
  dlg.value?.showModal()
}

async function confirmClose() {
  const t = target.value
  if (!t || closing.value) return
  closing.value = true
  closeError.value = ''
  try {
    const updated = await closeTicket(product.value.code, t.id)
    message.value = T.closed(updated.ticket_number)
    dlg.value?.close()
    void load() // aduan yang ditutup pindah ke Riwayat
  } catch (e) {
    closeError.value = errorMessage(e)
    if (e instanceof ApiError && (e.status === 404 || e.status === 409)) void load()
  } finally {
    closing.value = false
  }
}

// "Belum selesai" langsung dari daftar, memakai dialog yang sama dengan halaman detail.
const reopenDlg = ref<InstanceType<typeof ReopenDialog> | null>(null)
const reopenTarget = ref<{ id: string; used: number } | null>(null)

async function askReopen(t: HelpTicket) {
  message.value = ''
  try {
    const detail = await fetchHelpTicket(product.value.code, t.id)
    reopenTarget.value = { id: t.id, used: detail.attachments.length }
    await nextTick()
    reopenDlg.value?.open()
  } catch (e) {
    message.value = errorMessage(e)
    void load()
  }
}

function onReopened(failedFiles: string[]) {
  message.value = failedFiles.length
    ? `Aduan dikirim kembali ke CS, tetapi foto gagal: ${failedFiles.join(', ')}. Tambahkan lewat detail aduan.`
    : 'Aduan dikirim kembali ke CS.'
  void load()
}

watch(query, () => {
  clearTimeout(timer)
  timer = setTimeout(() => {
    page.value = 1
    message.value = ''
    void load()
  }, 300)
})
watch(status, () => {
  page.value = 1
  message.value = ''
  void load()
})

onMounted(load)
onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <div>
    <div class="bn-bar">
      <div>
        <h1>{{ history ? T.tabHistory : T.listTitle }}</h1>
        <p class="muted">
          {{ history ? T.historySubtitle(product.name) : T.listSubtitle(product.name) }}
        </p>
      </div>
      <RouterLink
        class="btn primary"
        :to="{ name: 'bantuan-buat', params: { code: product.code } }"
      >
        <AppIcon name="plus" />{{ T.newTicket }}
      </RouterLink>
    </div>

    <p v-if="message" class="msg" role="status">{{ message }}</p>

    <section class="card" style="margin-top: 20px" :aria-busy="loadState === 'loading'">
      <div v-if="loadState !== 'failed' && (hasFilter || total > 0)" class="bn-tools">
        <input v-model="query" type="search" :aria-label="T.search" :placeholder="T.search" />
        <FilterSelect
          v-model="status"
          class="status-filter"
          :label="T.filterStatus"
          :options="filters"
        />
      </div>

      <div v-if="loadState === 'failed'" class="banner rejected" role="alert">
        <AppIcon name="circle-alert" />
        <span>{{ T.failed }}</span>
        <button type="button" class="btn" @click="load">{{ T.retry }}</button>
      </div>

      <div
        v-else-if="loadState === 'loading' && firstLoad"
        class="banner in-progress"
        role="status"
      >
        <span class="spin"><AppIcon name="loader" /></span>
        <span>{{ T.loading }}</span>
      </div>

      <template v-else>
        <p v-if="!rows.length && !hasFilter" class="empty" role="status">
          <b>{{ history ? T.emptyHistory(product.name) : T.emptyActive(product.name) }}</b><br />
          {{ history ? T.emptyHistoryHint : T.emptyHint }}
        </p>
        <p v-else-if="!rows.length" class="empty" role="status">{{ T.noMatch }}</p>

        <div v-else class="scroll">
          <table>
            <thead>
              <tr>
                <th>{{ T.colNumber }}</th>
                <th>{{ T.colTitle }}</th>
                <th>{{ T.colPriority }}</th>
                <th>{{ T.colStatus }}</th>
                <th>{{ T.colDate }}</th>
                <th v-if="!history">{{ T.colAction }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="r in rows" :key="r.t.id" :class="{ open: expanded.has(r.t.id) }">
                <td :data-label="T.colNumber" class="col-number">
                  <span class="tkt">{{ r.t.ticket_number }}</span>
                </td>
                <td :data-label="T.colTitle" class="col-title">
                  <span class="bn-cell">
                    <RouterLink
                      :to="{ name: 'bantuan-detail', params: { code: product.code, id: r.t.id } }"
                    >
                      {{ r.t.title }}
                    </RouterLink>
                    <small
                      v-if="r.t.status === 'resolved' && r.t.auto_close_at"
                      class="muted detail"
                    >
                      {{ T.autoClose(formatDate(r.t.auto_close_at)) }}
                    </small>
                  </span>
                </td>
                <td :data-label="T.colPriority" class="col-priority detail">
                  <AduanBadge :value="r.prio.label.toLowerCase()" />
                </td>
                <td :data-label="T.colStatus" class="col-status">
                  <AduanBadge
                    :value="r.t.status"
                    :label="r.t.status === 'resolved' || r.t.status === 'closed' ? r.view.label : ''"
                  />
                </td>
                <td :data-label="T.colDate" class="col-date detail">
                  {{ formatDate(r.t.created_at) }}
                </td>
                <td
                  v-if="!history"
                  :data-label="T.colAction"
                  class="col-action"
                  :class="{ 'no-action': r.t.status !== 'resolved' }"
                >
                  <div v-if="r.t.status === 'resolved'" class="row-actions">
                    <button type="button" class="btn primary" @click="askClose(r.t)">
                      {{ T.finish }}
                    </button>
                    <button type="button" class="btn" @click="askReopen(r.t)">
                      {{ T.notFixed }}
                    </button>
                  </div>
                </td>
                <td class="toggle">
                  <button
                    type="button"
                    class="btn"
                    :aria-expanded="expanded.has(r.t.id)"
                    @click="toggle(r.t.id)"
                  >
                    {{ expanded.has(r.t.id) ? T.hideDetails : T.showDetails }}
                    <span class="chevron" :class="{ open: expanded.has(r.t.id) }">
                      <AppIcon name="chevron-right" />
                    </span>
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <div v-if="rows.length" class="bn-pgn">
          <span>{{ T.showing(from, to, total) }}</span>
          <div class="bn-pb">
            <button type="button" class="btn" :disabled="page <= 1" @click="goto(page - 1)">
              <AppIcon name="chevron-left" />{{ T.previous }}
            </button>
            <span>{{ T.pageOf(page, pages) }}</span>
            <button type="button" class="btn" :disabled="page >= pages" @click="goto(page + 1)">
              {{ T.next }}<AppIcon name="chevron-right" />
            </button>
          </div>
        </div>
      </template>
    </section>

    <dialog ref="dlg" aria-labelledby="bn-close-title" @close="target = null">
      <h2 id="bn-close-title">{{ T.closeTitle }}</h2>
      <p v-if="target">
        <b class="tkt">{{ target.ticket_number }}</b>: {{ target.title }}
      </p>
      <p class="muted">{{ T.closeWarning }}</p>
      <p v-if="closeError" class="err" role="alert">
        <AppIcon name="circle-alert" />{{ closeError }}
      </p>
      <div class="bn-actions">
        <button type="button" class="btn" @click="dlg?.close()">{{ T.cancel }}</button>
        <button type="button" class="btn primary" :disabled="closing" @click="confirmClose">
          {{ closing ? T.closing : T.closeYes }}
        </button>
      </div>
    </dialog>

    <ReopenDialog
      v-if="reopenTarget"
      :key="reopenTarget.id"
      ref="reopenDlg"
      :code="product.code"
      :ticket-id="reopenTarget.id"
      :used="reopenTarget.used"
      @done="onReopened"
    />
  </div>
</template>

<style scoped>
/* Tombol buka-tutup hanya ada di mobile. */
.toggle { display: none; }
.chevron { display: inline-flex; transform: rotate(90deg); transition: transform 0.2s; }
.chevron.open { transform: rotate(-90deg); }

.row-actions { display: flex; flex-wrap: wrap; gap: 8px; }
.status-filter { min-width: 230px; }
/* Label disembunyikan supaya sejajar dengan kotak pencarian, tetapi tetap terbaca pembaca layar. */
.status-filter :deep(.label) { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }

input,
.status-filter :deep(button.field) {
  box-sizing: border-box;
  height: 44px;
  min-height: 44px;
}

@media (prefers-reduced-motion: reduce) {
  .chevron { transition: none; }
}

@media (max-width: 760px) {
  .bantuan tr { display: flex; flex-direction: column; }

  /* Urutan tetap: ringkasan dan aksi selalu di atas rincian. */
  .col-number { order: 1; }
  .col-title { order: 2; }
  .col-status { order: 3; }
  .col-action { order: 4; }
  .col-priority { order: 5; }
  .col-date { order: 6; }

  /* Di HP tombol tindakan selebar kartu, tanpa label "Aksi". */
  .col-action::before { content: none; }
  .row-actions { width: 100%; }
  .row-actions .btn { flex: 1; min-height: 44px; justify-content: center; }

  tr:not(.open) .detail { display: none; }

  /* Baris Aksi yang kosong tidak perlu tampil. */
  tr .no-action { display: none; }

  .toggle { display: flex; order: 7; padding-top: 8px; }
  .toggle::before { content: none; }
  .toggle .btn { width: 100%; min-height: 44px; justify-content: center; gap: 8px; }
}
</style>