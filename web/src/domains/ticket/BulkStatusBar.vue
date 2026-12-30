<script setup lang="ts">
import { computed, ref } from 'vue'
import FilterSelect from './FilterSelect.vue'
import { bulkStatus, groupTickets } from './ticket-api'

const props = defineProps<{ ids: string[] }>()
const emit = defineEmits<{ done: [] }>()

const statusOptions = [
  { value: 'in_progress', label: 'Diproses' },
  { value: 'resolved', label: 'Selesai' },
]
const status = ref('in_progress')
const reply = ref('')
const saving = ref(false)
const message = ref('')
const failed = ref(false)
const incomplete = computed(() => status.value === 'resolved' && !reply.value.trim())

async function apply() {
  saving.value = true
  message.value = ''
  try {
    const total = props.ids.length
    const { updated } = await bulkStatus(props.ids, status.value as 'in_progress' | 'resolved', reply.value.trim())
    const skipped = Math.max(0, total - updated)
    message.value = `${updated} aduan diubah.` + (skipped ? ` ${skipped} dilewati.` : '')
    failed.value = false
    reply.value = ''
    emit('done')
  } catch {
    message.value = 'Gagal mengubah status. Coba lagi.'
    failed.value = true
  } finally {
    saving.value = false
  }
}

async function group() {
  saving.value = true
  message.value = ''
  try {
    await groupTickets(props.ids)
    message.value = `${props.ids.length} aduan dikelompokkan.`
    failed.value = false
    emit('done')
  } catch (error) {
    message.value = error instanceof Error ? error.message : 'Gagal mengelompokkan.'
    failed.value = true
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div v-if="ids.length" class="bar">
    <strong>{{ ids.length }} dipilih</strong>
    <FilterSelect v-model="status" class="status-select" label="Ubah status ke" :options="statusOptions" />
    <textarea
      v-model="reply"
      rows="1"
      maxlength="5000"
      aria-label="Tanggapan untuk semua aduan terpilih"
      :placeholder="status === 'resolved' ? 'Tulis tanggapan (wajib)' : 'Tulis tanggapan (boleh kosong)'"
    ></textarea>
    <button class="apply" type="button" :disabled="saving || incomplete" @click="apply">
      {{ saving ? 'Menyimpan...' : 'Terapkan' }}
    </button>
    <button class="btn" type="button" :disabled="saving || ids.length < 2" @click="group">Kelompokkan</button>
  </div>
  <p v-if="message" :class="{ rejected: failed }" role="status">{{ message }}</p>
</template>

<style scoped>
.bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
  padding: 12px;
  margin-bottom: 16px;
  border: 1px solid var(--line);
  border-radius: 8px;
}

.status-select {
  width: 160px;
}

/* label disembunyikan dari tampilan, tetap terbaca pembaca layar */
.status-select :deep(.label) {
  position: absolute;
  width: 1px;
  height: 1px;
  overflow: hidden;
  clip-path: inset(50%);
}

textarea {
  flex: 1 1 220px;
  min-height: 44px;
  box-sizing: border-box;
  padding: 10px 12px;
  resize: vertical;
  border: 1px solid var(--control);
  border-radius: 6px;
  background: var(--surface);
  color: var(--text);
  font: inherit;
}

.apply {
  min-height: 44px;
  padding: 8px 20px;
  border: 1px solid var(--action);
  border-radius: 6px;
  background: var(--action);
  color: #fff;
  font: inherit;
  font-weight: 600;
  cursor: pointer;
}

.apply:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
</style>
