<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { STATUS_META, STATUS_ORDER } from '../../lib/status'
import FilterSelect from './FilterSelect.vue'
import { fetchTicket, PRIORITY_META, saveFollowUp, type TicketDetail } from './ticket-api'

const props = defineProps<{ ticket: TicketDetail }>()
const emit = defineEmits<{ saved: [] }>()
const status = ref<string>(props.ticket.status)
const reply = ref('')
const announce = ref(false)
const announcement = ref({ level: 'partial', title: '', body: '' })
const message = ref('')
const error = ref('')

const saving = ref(false)
const stale = ref(false)
const savedStatus = ref<string>(props.ticket.status)
const priority = ref<string>(props.ticket.priority)
const savedPriority = ref<string>(props.ticket.priority)
const dirty = computed(
  () =>
    status.value !== savedStatus.value ||
    priority.value !== savedPriority.value ||
    reply.value.trim() !== '' ||
    announce.value,
)

watch(
  () => props.ticket.version,
  () => {
    savedStatus.value = props.ticket.status
    status.value = props.ticket.status
    savedPriority.value = props.ticket.priority
    priority.value = props.ticket.priority
  },
)
watch([status, priority, reply, announce], () => {
  if (!dirty.value) return
  message.value = ''
  error.value = ''
})

const priorityOptions = Object.entries(PRIORITY_META).map(([value, meta]) => ({
  value,
  label: meta.label,
}))

watch([status, reply, announce], () => {
  if (!dirty.value) return
  message.value = ''
  error.value = ''
})

const statusOptions = computed(() =>
  STATUS_ORDER.filter((s) => s !== 'reopened' || savedStatus.value === 'reopened').map((s) => ({
    value: s,
    label: STATUS_META[s].label,
  })),
)

function processAgain() {
  status.value = 'in_progress'
  save()
}

async function save() {
  if (saving.value || !dirty.value) return
  message.value = ''
  error.value = ''
  stale.value = false
  const closing = status.value === 'resolved' || status.value === 'rejected'
  if (closing && !reply.value.trim()) {
    error.value = 'Tulis tanggapan untuk pelapor sebelum menyimpan status ini.'
    return
  }
  const publish = status.value === 'resolved' && announce.value
  if (publish && !announcement.value.title.trim()) {
    error.value = 'Tulis judul pengumuman.'
    return
  }
  saving.value = true
  try {
    await saveFollowUp(props.ticket.id, {
      status: status.value as TicketDetail['status'],
      version: props.ticket.version,
      priority: priority.value as TicketDetail['priority'],
      reply: reply.value,
      announce: publish ? announcement.value : undefined,
    })
    reply.value = ''
    announce.value = false
    savedStatus.value = status.value
    savedPriority.value = priority.value
    message.value = 'Perubahan disimpan.'
    emit('saved')
  } catch (e) {
        if (e instanceof Error && e.message === '409') {
      const latest = await fetchTicket(props.ticket.id).catch(() => undefined)
      if (latest?.status === 'closed') {
        error.value = 'Aduan sudah ditutup.'
      } else {
        stale.value = true
        emit('saved') // memuat ulang data aduan
      }
    } else {
      error.value = 'Perubahan tidak tersimpan. Coba lagi.'
    }
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <h2>Tindak lanjut</h2>
  <div v-if="savedStatus === 'reopened'" class="reopened-box" role="alert">
    <span>Klien menyatakan masalah belum selesai. Baca alasannya di atas, lalu pilih tindakan.</span>
    <button class="btn primary" type="button" :disabled="saving" @click="processAgain">
      Proses lagi
    </button>
  </div>
  <FilterSelect v-model="status" class="field-gap" label="Status" :options="statusOptions" />
    <FilterSelect
    v-if="status === 'waiting' || status === 'in_progress' || status === 'reopened'"
    v-model="priority"
    class="field-gap"
    label="Prioritas"
    :options="priorityOptions"
  />
  <label class="field-gap">
    Tanggapan untuk pelapor
    <textarea v-model="reply" maxlength="5000" rows="5"></textarea>
  </label>
  <template v-if="status === 'resolved'">
    <label class="check field-gap">
      <input v-model="announce" type="checkbox" /> Umumkan ke publik
    </label>
    <template v-if="announce">
      <label class="field-gap">
        Tingkat gangguan
        <select v-model="announcement.level">
          <option value="partial">Terganggu sebagian</option>
          <option value="down">Mati total</option>
        </select>
      </label>
      <label class="field-gap">
        Judul pengumuman
        <input v-model="announcement.title" maxlength="150" />
      </label>
      <label class="field-gap">
        Keterangan untuk publik
        <textarea v-model="announcement.body" maxlength="2000" rows="3"></textarea>
      </label>
    </template>
  </template>
  <p v-if="stale" class="rejected" role="alert">
  Aduan sudah berubah. Periksa status terbaru, lalu simpan lagi.
</p>
  <p v-if="error" class="rejected" role="alert">{{ error }}</p>
  <p v-if="message" class="resolved" role="status">{{ message }}</p>
  <button class="btn primary" type="button" :disabled="saving || !dirty" @click="save">
  {{ saving ? 'Menyimpan...' : 'Simpan perubahan' }}
</button>
</template>

<style scoped>
h2 { margin: 24px 0 12px; font-size: 16px; }
.reopened-box { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; margin-bottom: 16px; padding: 12px 16px; border: 2px solid #c2410c; border-radius: 8px; }
.field-gap { margin-bottom: 16px; }
.btn:disabled { opacity: 0.5; cursor: not-allowed; }
label { display: grid; gap: 4px; font-weight: 600; }
select,
input:not([type='checkbox']) {
  padding: 10px 12px;
  border: 1px solid var(--control);
  border-radius: 6px;
  font: inherit;
}
.check { display: flex; align-items: center; gap: 8px; }
textarea {
  width: 100%;
  min-height: 120px;
  padding: 8px 12px;
  border: 1px solid var(--control);
  border-radius: 6px;
  background: var(--surface);
  color: var(--text);
  font: inherit;
  resize: vertical;
}
</style>