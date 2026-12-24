<script setup lang="ts">
import { computed, ref } from 'vue'
import AppIcon from '../../components/AppIcon.vue'
import FilePreview from '../../components/FilePreview.vue'
import ImageEditor from '../../components/ImageEditor.vue'
import { errorMessage } from '../../lib/api'
import { reopenTicket, uploadAttachment } from './bantuan-api'
import { BANTUAN_TEXT as T } from './bantuan-text'

const props = defineProps<{ code: string; ticketId: string; used: number }>()
const emit = defineEmits<{ done: [failed: string[]] }>()

const dlg = ref<HTMLDialogElement | null>(null)
const picker = ref<HTMLInputElement | null>(null)
const reason = ref('')
const files = ref<File[]>([])
const sending = ref(false)
const error = ref('')
const editIndex = ref(-1)
let replaceIndex = -1

const slots = computed(() => Math.max(0, Math.min(2, 10 - props.used)))

function open() {
  reason.value = ''
  files.value = []
  error.value = ''
  dlg.value?.showModal()
}
defineExpose({ open })

function pick(index = -1) {
  replaceIndex = index
  if (!picker.value) return
  // Saat mengganti cukup satu file, saat menambah boleh beberapa.
  picker.value.multiple = index < 0
  picker.value.click()
}

function onPick(e: Event) {
  const input = e.target as HTMLInputElement
  error.value = ''
  for (const f of Array.from(input.files ?? [])) {
    if (!['image/jpeg', 'image/png'].includes(f.type)) error.value = T.fileType(f.name)
    else if (replaceIndex >= 0) {
      files.value.splice(replaceIndex, 1, f)
      replaceIndex = -1
    } else if (files.value.length < slots.value) files.value.push(f)
  }
  input.value = ''
}

function onEdited(f: File) {
  files.value.splice(editIndex.value, 1, f)
  editIndex.value = -1
}

function onEditorReplace() {
  const index = editIndex.value
  editIndex.value = -1
  pick(index)
}

async function submit() {
  if (sending.value || !reason.value.trim()) return
  sending.value = true
  error.value = ''
  try {
    const updated = await reopenTicket(props.code, props.ticketId, reason.value.trim())
    const replyId = updated.replies.filter((r) => r.author === 'client').at(-1)?.id ?? ''
    const failed: string[] = []
    for (const f of files.value) {
      try {
        await uploadAttachment(props.code, props.ticketId, f, replyId)
      } catch (e) {
        failed.push(`${f.name}: ${errorMessage(e)}`)
      }
    }
    dlg.value?.close()
    emit('done', failed)
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    sending.value = false
  }
}
</script>

<template>
  <dialog ref="dlg" aria-labelledby="bn-reopen" @cancel="sending && $event.preventDefault()">
    <h2 id="bn-reopen">{{ T.reopenTitle }}</h2>
    <p class="muted">{{ T.reopenHint }}</p>

    <label for="bn-reason">{{ T.reopenReason }}</label>
    <textarea id="bn-reason" v-model="reason" maxlength="1000"></textarea>
    <p v-if="!reason.trim()" class="muted">Isi alasan dulu supaya bisa dikirim.</p>

    <p class="label">{{ T.reopenPhoto }}</p>
    <p class="muted">{{ slots ? T.reopenPhotoHint : T.reopenPhotoFull }}</p>
    <button
      v-if="slots"
      type="button"
      class="btn"
      :disabled="sending || files.length >= slots"
      @click="pick()"
    >
      <AppIcon name="upload" />{{ T.addImage }}
    </button>
    <input ref="picker" type="file" accept="image/jpeg,image/png" hidden @change="onPick" />

    <ul class="photos">
      <li v-for="(f, i) in files" :key="f.name + i">
        <FilePreview :file="f" />
        <span class="name">{{ f.name }}</span>
        <button type="button" class="btn" :disabled="sending" @click="editIndex = i">
          {{ T.edit }}
        </button>
        <button type="button" class="btn" :disabled="sending" @click="pick(i)">
          {{ T.replace }}
        </button>
        <button
          type="button"
          class="btn"
          :aria-label="T.removeFile(f.name)"
          :disabled="sending"
          @click="files.splice(i, 1)"
        >
          <AppIcon name="x" />
        </button>
      </li>
    </ul>

    <p v-if="error" class="err" role="alert">{{ error }}</p>
    <div class="bn-actions">
      <button type="button" class="btn" :disabled="sending" @click="dlg?.close()">
        {{ T.cancel }}
      </button>
      <button
        type="button"
        class="btn primary"
        :disabled="sending || !reason.trim()"
        @click="submit"
      >
        {{ sending ? T.reopening : T.reopenYes }}
      </button>
    </div>
  </dialog>

  <ImageEditor
    v-if="editIndex >= 0 && files[editIndex]"
    :file="files[editIndex]!"
    @save="onEdited"
    @replace="onEditorReplace"
    @cancel="editIndex = -1"
  />
</template>

<style scoped>
.label { margin: 12px 0 0; font-weight: 500; }
.photos { margin: 8px 0; padding: 0; list-style: none; }
.photos li { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin-top: 8px; }
.name { flex: 1 1 calc(100% - 104px); min-width: 0; overflow-wrap: anywhere; }
</style>