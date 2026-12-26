<script setup lang="ts">
import { ref } from 'vue'
import AppIcon from '../../components/AppIcon.vue'
import { ApiError, errorMessage } from '../../lib/api'
import { uploadAttachment } from './bantuan-api'

const props = defineProps<{
  code: string
  ticketId: string
  // Sisa foto yang masih boleh ditambahkan.
  max: number
  // Foto yang tadi gagal, supaya bisa dicoba lagi.
  files?: File[]
}>()
const emit = defineEmits<{ uploaded: [] }>()

const failed = ref<{ file: File; reason: string }[]>(
  (props.files ?? []).map((file) => ({ file, reason: 'Gagal diunggah.' })),
)
const note = ref('')
const busy = ref(false)
const input = ref<HTMLInputElement | null>(null)

function reason(e: unknown): string {
  if (e instanceof ApiError && e.status === 400) {
    return 'Ditolak: berkas rusak, terlalu besar, atau jumlah foto sudah penuh.'
  }
  return errorMessage(e)
}

async function send(list: File[]) {
  busy.value = true
  const bad: { file: File; reason: string }[] = []
  let sent = 0
  for (const file of list) {
    try {
      await uploadAttachment(props.code, props.ticketId, file)
      sent++
    } catch (e) {
      bad.push({ file, reason: reason(e) })
    }
  }
  // Foto gagal sebelumnya yang tidak ikut dikirim tetap disimpan.
  failed.value = [...failed.value.filter((f) => !list.includes(f.file)), ...bad]
  busy.value = false
  if (sent) {
    note.value = `${sent} foto berhasil diunggah.`
    emit('uploaded')
  }
}

function onPick(e: Event) {
  const el = e.target as HTMLInputElement
  const picked = Array.from(el.files ?? [])
  el.value = ''
  if (!picked.length) return
  note.value = ''
  const images = picked.filter((f) => ['image/jpeg', 'image/png'].includes(f.type))
  if (images.length !== picked.length) note.value = 'Hanya gambar JPG atau PNG yang diterima.'
  else if (images.length > props.max) note.value = `Hanya bisa menambah ${props.max} foto lagi.`
  const list = images.slice(0, props.max)
  if (list.length) void send(list)
}
</script>

<template>
  <div class="add-photos">
    <div v-if="failed.length" class="banner rejected" role="alert">
      <AppIcon name="circle-alert" />
      <span>
        Gambar berikut belum terunggah:
        <span v-for="f in failed" :key="f.file.name" style="display: block">
          {{ f.file.name }}: {{ f.reason }}
        </span>
      </span>
    </div>

    <p v-if="note" class="muted" role="status">{{ note }}</p>

    <div class="bn-btns">
      <button
        v-if="failed.length"
        type="button"
        class="btn primary"
        :disabled="busy"
        @click="send(failed.map((f) => f.file))"
      >
        Coba unggah lagi
      </button>
      <button v-if="max > 0" type="button" class="btn" :disabled="busy" @click="input?.click()">
        <AppIcon name="plus" />{{ busy ? 'Mengunggah...' : 'Tambah foto' }}
      </button>
    </div>
    <input ref="input" type="file" accept="image/jpeg,image/png" multiple hidden @change="onPick" />
  </div>
</template>

<style scoped>
.add-photos {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 12px;
  margin: 16px 0;
}

.add-photos .banner,
.add-photos p,
.add-photos .bn-btns {
  margin: 0;
}
</style>