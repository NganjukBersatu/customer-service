<script setup lang="ts">
import { computed, inject, nextTick, reactive, ref, watch } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import FilePreview from '../components/FilePreview.vue'
import ImageEditor from '../components/ImageEditor.vue'
import { ApiError, errorMessage } from '../lib/api'
import AddPhotos from '../domains/bantuan/AddPhotos.vue'
import FilterSelect from '../domains/ticket/FilterSelect.vue'
import {
  CATEGORIES,
  CATEGORY_LABELS,
  DESC_MAX,
  MAX_FILES,
  PRIORITIES,
  TITLE_MAX,
  createTicket,
  helpProductKey,
  newKey,
  uploadAttachment,
  type TicketPriority,
} from '../domains/bantuan/bantuan-api'
import { BANTUAN_TEXT as T } from '../domains/bantuan/bantuan-text'

type FieldKey = 'category' | 'title' | 'description' | 'priority'

const FIELD_ID: Record<FieldKey, string> = {
  category: 'bn-category',
  title: 'bn-title',
  description: 'bn-desc',
  priority: 'bn-priority',
}

const product = inject(helpProductKey)!

const categoryOptions = [
  { value: '', label: T.categoryPlaceholder },
  ...CATEGORIES.map((c) => ({ value: c, label: CATEGORY_LABELS[c]! })),
]

const form = reactive({
  category: '',
  title: '',
  description: '',
  priority: '' as TicketPriority | '',
})
const errors = reactive<Record<FieldKey, string>>({
  category: '',
  title: '',
  description: '',
  priority: '',
})
const files = ref<File[]>([])
const fileNotes = ref<string[]>([])
const fileInput = ref<HTMLInputElement | null>(null)
const replaceInput = ref<HTMLInputElement | null>(null)
const replaceIndex = ref(-1)
const editIndex = ref(-1)
const dragging = ref(false)
const showSummary = ref(false)
const summaryEl = ref<HTMLElement | null>(null)
const doneHeading = ref<HTMLElement | null>(null)
const sendError = ref('')
const busy = ref(false)
const idemKey = ref(newKey())
const done = ref<{ id: string; number: string; failed: File[]; left: number } | null>(null)

// Isian disimpan sementara di tab ini supaya tidak hilang saat halaman dimuat ulang.
// Foto tidak ikut disimpan. Kunci kirim ikut disimpan supaya aduan tidak terkirim dobel.
const DRAFT_KEY = `bantuan-draft-${product.value.code}`

function restoreDraft() {
  try {
    const d = JSON.parse(sessionStorage.getItem(DRAFT_KEY) ?? 'null')
    if (!d) return
    form.category = String(d.category ?? '')
    form.title = String(d.title ?? '')
    form.description = String(d.description ?? '')
    form.priority = PRIORITIES.some((p) => p.value === d.priority) ? d.priority : ''
    if (d.key) idemKey.value = String(d.key)
  } catch {
    // Penyimpanan diblokir atau rusak: form mulai dari kosong.
  }
}

function saveDraft() {
  try {
    if (form.category || form.title || form.description || form.priority) {
      sessionStorage.setItem(DRAFT_KEY, JSON.stringify({ ...form, key: idemKey.value }))
    } else {
      sessionStorage.removeItem(DRAFT_KEY)
    }
  } catch {
    // Penyimpanan diblokir: form tetap bisa dipakai tanpa simpanan.
  }
}

restoreDraft()
watch([form, idemKey], saveDraft)

const copyNote = ref('')

async function copyNumber() {
  if (!done.value) return
  try {
    await navigator.clipboard.writeText(done.value.number)
    copyNote.value = T.copied
  } catch {
    copyNote.value = T.copyFailed
  }
}

const errorList = computed(() => (Object.keys(errors) as FieldKey[]).filter((k) => errors[k]))

function validate(): FieldKey[] {
  errors.category = (CATEGORIES as readonly string[]).includes(form.category) ? '' : T.errCategory
  errors.title = form.title.trim() ? '' : T.errTitle
  errors.description = form.description.trim() ? '' : T.errDescription
  errors.priority = form.priority ? '' : T.errPriority
  return errorList.value
}

function focusField(key: FieldKey) {
  document.getElementById(FIELD_ID[key])?.focus()
}

function sizeText(bytes: number): string {
  return `${(bytes / 1048576).toFixed(1).replace('.', ',')} MB`
}

// Mengembalikan pesan penolakan, atau teks kosong kalau file diterima.
function fileProblem(f: File): string {
  if (!['image/jpeg', 'image/png'].includes(f.type)) return T.fileType(f.name)
  return ''
}

function addFiles(list: ArrayLike<File>) {
  fileNotes.value = []
  for (const f of Array.from(list)) {
    const problem = fileProblem(f)
    if (problem) {
      fileNotes.value.push(problem)
    } else if (files.value.length >= MAX_FILES) {
      fileNotes.value.push(T.fileLimit)
      break
    } else {
      files.value.push(f)
    }
  }
}

// Mengganti satu gambar di posisi yang sama.
function setFile(index: number, f: File) {
  const problem = fileProblem(f)
  fileNotes.value = problem ? [problem] : []
  if (!problem) files.value.splice(index, 1, f)
}

function onPick(e: Event) {
  const input = e.target as HTMLInputElement
  addFiles(input.files ?? [])
  input.value = ''
}

function askReplace(index: number) {
  replaceIndex.value = index
  replaceInput.value?.click()
}

function onReplace(e: Event) {
  const input = e.target as HTMLInputElement
  const f = input.files?.[0]
  if (f && replaceIndex.value >= 0) setFile(replaceIndex.value, f)
  input.value = ''
}

function onEdited(f: File) {
  setFile(editIndex.value, f)
  editIndex.value = -1
}

function onEditorReplace() {
  const index = editIndex.value
  editIndex.value = -1
  askReplace(index)
}

function onDrop(e: DragEvent) {
  dragging.value = false
  addFiles(e.dataTransfer?.files ?? [])
}

function removeFile(index: number) {
  files.value.splice(index, 1)
  fileNotes.value = []
}

function resetForm() {
  form.category = ''
  form.title = ''
  form.description = ''
  form.priority = ''
  for (const k of Object.keys(errors) as FieldKey[]) errors[k] = ''
  files.value = []
  fileNotes.value = []
  sendError.value = ''
  showSummary.value = false
  idemKey.value = newKey()
}

async function submit() {
  if (busy.value) return
  const bad = validate()
  showSummary.value = bad.length > 1
  if (bad.length) {
    await nextTick()
    if (bad.length === 1) focusField(bad[0]!)
    else summaryEl.value?.focus()
    return
  }

  busy.value = true
  sendError.value = ''
  try {
    const created = await createTicket(product.value.code, idemKey.value, {
      category: form.category,
      title: form.title.trim(),
      description: form.description.trim(),
      priority: form.priority as TicketPriority,
    })
    // Gambar diunggah satu per satu. Kegagalan satu gambar tidak membatalkan aduan.
    const failed: File[] = []
    for (const f of files.value) {
      try {
        await uploadAttachment(product.value.code, created.id, f)
      } catch {
        failed.push(f)
      }
    }
    done.value = {
      id: created.id,
      number: created.ticket_number,
      failed,
      left: MAX_FILES - (files.value.length - failed.length),
    }
    copyNote.value = ''
    resetForm()
    await nextTick()
    doneHeading.value?.focus()
  } catch (e) {
    if (e instanceof ApiError && e.status === 403) {
      // Diputus saat klien sedang mengisi: tampilkan kotak info. Isian tetap tersimpan.
      product.value = { ...product.value, active: false }
    } else if (e instanceof ApiError && e.status === 409) {
      sendError.value = T.alreadySent
      idemKey.value = newKey()
    } else {
      sendError.value = errorMessage(e)
    }
  } finally {
    busy.value = false
  }
}

function startOver() {
  done.value = null
}
</script>

<template>
  <div>
    <section v-if="done" class="card bn-ok" aria-live="polite">
      <span class="resolved bn-big"><AppIcon name="circle-check" /></span>
      <h1 ref="doneHeading" tabindex="-1">{{ T.doneTitle }}</h1>
      <p>{{ T.doneNumber }}</p>
      <p class="bn-num">{{ done.number }}</p>
      <button type="button" class="btn" @click="copyNumber">{{ T.copyNumber }}</button>
      <p v-if="copyNote" class="muted" role="status">{{ copyNote }}</p>
      <p class="muted">{{ T.doneHint }}</p>
      <AddPhotos
        v-if="done.failed.length"
        :code="product.code"
        :ticket-id="done.id"
        :max="done.left"
        :files="done.failed"
      />
      <div class="bn-btns">
        <RouterLink
          class="btn primary"
          :to="{ name: 'bantuan-detail', params: { code: product.code, id: done.id } }"
        >
          {{ T.seeThis }}
        </RouterLink>
        <RouterLink class="btn" :to="{ name: 'bantuan-daftar', params: { code: product.code } }">
          {{ T.seeList }}
        </RouterLink>
        <button type="button" class="btn" @click="startOver">{{ T.createAnother }}</button>
      </div>
    </section>

    <section v-else-if="!product.active" class="card bn-ok" role="status">
      <span class="waiting bn-big"><AppIcon name="circle-alert" /></span>
      <h1>Aduan baru sedang tidak bisa dikirim</h1>
      <p>
        Layanan aduan untuk {{ product.name }} sedang dinonaktifkan. Aduan yang sudah Anda kirim
        tetap bisa dipantau.
      </p>
      <div class="bn-btns">
        <RouterLink class="btn primary" :to="{ name: 'bantuan-daftar', params: { code: product.code } }">
          Lihat daftar aduan
        </RouterLink>
      </div>
    </section>

    <template v-else>
      <h1>{{ T.createTitle }}</h1>
      <p class="muted">Isi formulir untuk melaporkan masalah pada aplikasi.</p>

      <form class="card bn-form" novalidate @submit.prevent="submit">
        <p class="bn-note">{{ T.notice }}</p>

        <div v-if="showSummary && errorList.length" ref="summaryEl" class="bn-summary" role="alert" tabindex="-1">
          <p>{{ T.summaryTitle(errorList.length) }}</p>
          <a v-for="k in errorList" :key="k" href="#" @click.prevent="focusField(k)">{{ errors[k] }}</a>
        </div>

        <div class="field half">
          <label for="bn-product">{{ T.product }}</label>
          <div class="bn-lock">
            <input id="bn-product" :value="product.name" readonly aria-describedby="bn-product-hint" />
            <AppIcon name="lock" />
          </div>
          <small id="bn-product-hint" class="muted">{{ T.productHint }}</small>
        </div>

        <div
          id="bn-category"
          class="field half category"
          :class="{ invalid: errors.category }"
          tabindex="-1"
        >
          <FilterSelect
            v-model="form.category"
            :label="T.category"
            :options="categoryOptions"
            @update:model-value="errors.category = ''"
          />
          <p v-if="errors.category" class="err" role="alert">
            <AppIcon name="circle-alert" />{{ errors.category }}
          </p>
        </div>

        <div class="field">
          <label for="bn-title">{{ T.title }}</label>
          <input
            id="bn-title"
            v-model="form.title"
            :maxlength="TITLE_MAX"
            :aria-invalid="!!errors.title"
            :aria-describedby="errors.title ? 'bn-title-err' : undefined"
            @input="errors.title = ''"
          />
          <p v-if="errors.title" id="bn-title-err" class="err">
            <AppIcon name="circle-alert" />{{ errors.title }}
          </p>
        </div>

        <div class="field">
          <label for="bn-desc">{{ T.description }}</label>
          <textarea
            id="bn-desc"
            v-model="form.description"
            :maxlength="DESC_MAX"
            :aria-invalid="!!errors.description"
            :aria-describedby="errors.description ? 'bn-desc-err' : undefined"
            @input="errors.description = ''"
          ></textarea>
          <small class="muted">{{ T.counter(form.description.length) }}</small>
          <p v-if="errors.description" id="bn-desc-err" class="err">
            <AppIcon name="circle-alert" />{{ errors.description }}
          </p>
        </div>

        <fieldset
          id="bn-priority"
          class="field"
          tabindex="-1"
          :aria-describedby="errors.priority ? 'bn-priority-err' : undefined"
        >
          <legend>{{ T.priority }}</legend>
          <small class="muted">{{ T.priorityHint }}</small>
          <label v-for="p in PRIORITIES" :key="p.value" class="bn-radio">
            <input v-model="form.priority" type="radio" name="priority" :value="p.value" @change="errors.priority = ''" />
            <span>
              {{ p.label }}
              <small>{{ p.hint }}</small>
            </span>
          </label>
          <p v-if="errors.priority" id="bn-priority-err" class="err">
            <AppIcon name="circle-alert" />{{ errors.priority }}
          </p>
        </fieldset>

        <div class="field">
          <label for="bn-file">{{ T.attachment }}</label>
          <div
            class="bn-drop"
            :class="{ over: dragging }"
            @dragover.prevent="dragging = true"
            @dragleave="dragging = false"
            @drop.prevent="onDrop"
          >
            <p><span class="drag-hint">{{ T.dragHint }} </span>{{ T.dropHint }}</p>
            <button type="button" class="btn" :disabled="files.length >= MAX_FILES" @click="fileInput?.click()">
              <AppIcon name="upload" />{{ T.addImage }}
            </button>
            <input id="bn-file" ref="fileInput" type="file" accept="image/jpeg,image/png" multiple hidden @change="onPick" />
            <input ref="replaceInput" type="file" accept="image/jpeg,image/png" hidden @change="onReplace" />
          </div>
          <ul class="bn-files" aria-live="polite">
            <li v-for="(f, i) in files" :key="f.name + i" class="file-row">
              <span class="name">
                <FilePreview :file="f" />{{ f.name }}
                <small class="muted">{{ sizeText(f.size) }}</small>
              </span>
              <span class="file-actions">
                <button type="button" class="btn" :aria-label="`Edit ${f.name}`" @click="editIndex = i">
                  Edit
                </button>
                <button type="button" class="btn" :aria-label="`Ganti ${f.name}`" @click="askReplace(i)">
                  Ganti
                </button>
                <button type="button" class="btn" :aria-label="T.removeFile(f.name)" @click="removeFile(i)">
                  <AppIcon name="x" />
                </button>
              </span>
            </li>
            <li v-for="n in fileNotes" :key="n" class="err">
              <AppIcon name="circle-alert" />{{ n }}
            </li>
          </ul>
        </div>

        <div v-if="sendError" class="banner rejected" role="alert" style="margin-bottom: 16px">
          <AppIcon name="circle-alert" />
          <span>{{ sendError }}</span>
        </div>

        <div class="bn-btns">
          <button class="btn primary" :disabled="busy" :aria-disabled="busy">
            {{ busy ? T.sending : T.send }}
          </button>
          <RouterLink class="btn" :to="{ name: 'bantuan-daftar', params: { code: product.code } }">
            {{ T.cancel }}
          </RouterLink>
        </div>
      </form>

      <ImageEditor
        v-if="editIndex >= 0 && files[editIndex]"
        :file="files[editIndex]!"
        @save="onEdited"
        @replace="onEditorReplace"
        @cancel="editIndex = -1"
      />
    </template>
  </div>
</template>

<style scoped>
.file-actions { display: flex; gap: 8px; }
.category.invalid :deep(button.field) { border: 2px solid #b3261e; }

/* Layar sentuh tidak bisa menyeret gambar. */
@media (pointer: coarse) {
  .drag-hint { display: none; }
}

@media (max-width: 760px) {
  .file-row { flex-wrap: wrap; }
  .file-actions { width: 100%; justify-content: flex-end; }
}
</style>