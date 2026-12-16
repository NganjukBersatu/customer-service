<script setup lang="ts">
import { ref } from 'vue'
import { STATUS_META, STATUS_ORDER } from '../../lib/status'
import FilterSelect from './FilterSelect.vue'
import { saveFollowUp, type TicketDetail, type TicketPriority } from './ticket-api'

const props = defineProps<{ ticket: TicketDetail }>()
const emit = defineEmits<{ saved: [] }>()
const status = ref<string>(props.ticket.status)
const priority = ref<string>(props.ticket.priority)
const reply = ref('')
const message = ref('')
const error = ref('')

const statusOptions = STATUS_ORDER.map((s) => ({ value: s, label: STATUS_META[s].label }))
const priorityOptions = [
  { value: 'low', label: 'Rendah' },
  { value: 'medium', label: 'Sedang' },
  { value: 'urgent', label: 'Tinggi' },
]

async function save() {
  message.value = ''
  error.value = ''
  const closing = status.value === 'resolved' || status.value === 'rejected'
  if (closing && !reply.value.trim()) {
    error.value = 'Tulis tanggapan untuk pelapor sebelum menutup aduan.'
    return
  }
  try {
    await saveFollowUp(props.ticket.id, {
      status: status.value as TicketDetail['status'],
      priority: priority.value as TicketPriority,
      reply: reply.value,
    })
    reply.value = ''
    message.value = 'Perubahan disimpan.'
    emit('saved')
  } catch {
    error.value = 'Perubahan tidak tersimpan. Coba lagi.'
  }
}
</script>

<template>
  <h2>Tindak lanjut</h2>
  <FilterSelect v-model="status" class="field-gap" label="Status" :options="statusOptions" />
  <FilterSelect v-model="priority" class="field-gap" label="Prioritas" :options="priorityOptions" />
  <label class="field-gap">
    Tanggapan untuk pelapor
    <textarea v-model="reply" maxlength="5000" rows="5"></textarea>
  </label>
  <p v-if="error" class="rejected" role="alert">{{ error }}</p>
  <p v-if="message" class="resolved" role="status">{{ message }}</p>
  <button class="btn primary" type="button" @click="save">Simpan perubahan</button>
</template>

<style scoped>
h2 { margin: 24px 0 12px; font-size: 16px; }
.field-gap { margin-bottom: 16px; }
label { display: grid; gap: 4px; font-weight: 600; }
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