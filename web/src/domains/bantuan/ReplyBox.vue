<script setup lang="ts">
import { computed, ref } from 'vue'
import AppIcon from '../../components/AppIcon.vue'
import FilePreview from '../../components/FilePreview.vue'
import { errorMessage } from '../../lib/api'
import { replyTicket, uploadAttachment } from './bantuan-api'

const props = defineProps<{ code: string; ticketId: string; used: number }>()
const emit = defineEmits<{ done: [failed: string[]] }>()

const text = ref('')
const files = ref<File[]>([])
const picker = ref<HTMLInputElement>()
const sending = ref(false)
const error = ref('')
const slots = computed(() => Math.max(0, Math.min(2, 10 - props.used)))

function onPick(e: Event) {
  const input = e.target as HTMLInputElement
  const picked = Array.from(input.files ?? [])
  const valid = picked.filter((f) => ['image/jpeg', 'image/png'].includes(f.type))
  files.value = valid.slice(0, slots.value)
  error.value =
    files.value.length < picked.length ? `Hanya ${slots.value} foto JPG atau PNG yang dipakai.` : ''
  input.value = ''
}

async function send() {
  if (sending.value || !text.value.trim()) return
  sending.value = true
  error.value = ''
  try {
    const reply = await replyTicket(props.code, props.ticketId, text.value.trim())
    const failed: string[] = []
    for (const f of files.value) {
      try {
        await uploadAttachment(props.code, props.ticketId, f, reply.id)
      } catch (e) {
        failed.push(`${f.name}: ${errorMessage(e)}`)
      }
    }
    text.value = ''
    files.value = []
    emit('done', failed)
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <section>
    <h2><label for="bn-reply-text">Balas</label></h2>
    <textarea id="bn-reply-text" v-model="text" maxlength="1000" :disabled="sending"></textarea>

    <div v-if="slots" style="margin-bottom: 20px">
      <p>Foto (opsional, maksimal {{ slots }})</p>
      <input ref="picker" type="file" accept="image/jpeg,image/png" multiple hidden @change="onPick" />
      <button type="button" class="btn" :disabled="sending" @click="picker?.click()">
        <AppIcon name="upload" />Pilih gambar
      </button>
    </div>
    <ul v-if="files.length" class="bn-files">
      <li v-for="(f, i) in files" :key="f.name + i">
        <span class="name"><FilePreview :file="f" />{{ f.name }}</span>
        <button type="button" class="btn" :disabled="sending" @click="files.splice(i, 1)">Hapus</button>
      </li>
    </ul>
    <p v-if="error" class="err" role="alert">{{ error }}</p>

    <button type="button" class="btn primary" :disabled="sending || !text.trim()" @click="send">
      {{ sending ? 'Mengirim...' : 'Kirim balasan' }}
    </button>
  </section>
</template>

<style scoped>
textarea { width: 100%; min-height: 96px; }
</style>