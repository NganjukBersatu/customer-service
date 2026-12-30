<script setup lang="ts">
import AppIcon from '../components/AppIcon.vue'
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import FilterSelect from '../domains/ticket/FilterSelect.vue'
import {
  createAnnouncement,
  deleteAnnouncement,
  listAnnouncements,
  listOptions,
  resolveAnnouncement,
  updateAnnouncement,
  type AdminAnnouncement,
  type AnnouncementOption,
} from '../domains/status/announcement-api'
import { formatDateTime } from '../domains/status/status-utils'
import type { Announcement, Level } from '../domains/status/types'
import { errorMessage } from '../lib/api'
import { listProducts, type Product } from '../lib/products'

const items = ref<AdminAnnouncement[]>([])
const products = ref<Product[]>([])
const editing = ref<string | null>(null)
const productId = ref('')
const type = ref('')
const level = ref('')
const title = ref('')
const body = ref('')
const error = ref('')
const busy = ref(false)
const tab = ref<'aktif' | 'update' | 'riwayat'>('aktif')

const productOptions = computed(() => [
  { value: '', label: 'Semua produk' },
  ...products.value.map((p) => ({ value: String(p.id), label: p.name })),
])
// Semua pilihan dropdown diatur di Setelan pengumuman; nilainya id pilihan.
const options = ref<AnnouncementOption[]>([])
const BUILTIN: Record<string, string> = {
  gangguan: 'Gangguan',
  update: 'Update',
  partial: 'Terganggu sebagian',
  down: 'Mati total',
}
const choices = (field: 'type' | 'level') =>
  options.value.filter((o) => o.field === field).map((o) => ({ value: o.id, label: o.label }))
const typeOptions = computed(() => choices('type'))
// label pengumuman yang sedang diubah, tetapi pilihannya sudah dihapus
const oldLevel = ref<{ base: string; label: string } | null>(null)
const levelOptions = computed(() => [
  ...choices('level'),
  ...(oldLevel.value ? [{ value: 'old', label: oldLevel.value.label }] : []),
])
const find = (id: string) =>
  id === 'old' ? oldLevel.value : options.value.find((o) => o.id === id)
const kind = computed(() => find(type.value) ?? { base: 'gangguan', label: 'Gangguan' })
// nama bawaan dikirim kosong supaya halaman publik memakai teks dan ikon bawaannya
const custom = (o: { base: string; label: string }) => (BUILTIN[o.base] === o.label ? '' : o.label)

function selectDefault() {
  const byBase = (field: string, base: string) =>
    options.value.find((o) => o.field === field && o.base === base) ??
    options.value.find((o) => o.field === field)
  type.value = byBase('type', 'gangguan')?.id ?? ''
  level.value = byBase('level', 'partial')?.id ?? ''
}

const groups = computed(() => ({
  aktif: items.value.filter((a) => a.type === 'gangguan' && !a.resolved_at),
  update: items.value.filter((a) => a.type === 'update'),
  riwayat: items.value.filter((a) => a.type === 'gangguan' && a.resolved_at),
}))
const tabs = [
  { key: 'aktif', label: 'Gangguan aktif', empty: 'Tidak ada gangguan yang sedang berlangsung.' },
  { key: 'update', label: 'Update', empty: 'Belum ada update.' },
  { key: 'riwayat', label: 'Riwayat gangguan', empty: 'Belum ada gangguan yang selesai.' },
] as const
const emptyText = computed(() => tabs.find((t) => t.key === tab.value)!.empty)

function reset() {
  editing.value = null
  title.value = ''
  body.value = ''
  oldLevel.value = null
  selectDefault()
}

async function run(action: () => Promise<unknown>) {
  busy.value = true
  error.value = ''
  try {
    await action()
    items.value = await listAnnouncements()
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    busy.value = false
  }
}

const submit = () =>
  run(async () => {
    const content = {
      level: kind.value.base === 'gangguan' ? (find(level.value)?.base as Level) : undefined,
      level_label: kind.value.base === 'gangguan' ? custom(find(level.value)!) : '',
      title: title.value,
      body: body.value,
    }
    if (editing.value) await updateAnnouncement(editing.value, content)
    else
      await createAnnouncement({
        ...content,
        type: kind.value.base as Announcement['type'],
        type_label: custom(kind.value),
        product_id: productId.value || undefined,
      })
    reset()
  })

function edit(a: AdminAnnouncement) {
  editing.value = a.id
  type.value = options.value.find((o) => o.field === 'type' && o.base === a.type)?.id ?? ''
  const base = a.level ?? 'partial'
  const label = a.level_label || BUILTIN[base] || ''
  const match = options.value.find((o) => o.field === 'level' && o.base === base && o.label === label)
  oldLevel.value = match ? null : { base, label }
  level.value = match?.id ?? 'old'
  title.value = a.title
  body.value = a.body
  window.scrollTo(0, 0)
}

const dialog = ref<HTMLDialogElement | null>(null)
const removing = ref<AdminAnnouncement | null>(null)

// tombol Hapus: hanya membuka dialog konfirmasi
function remove(a: AdminAnnouncement) {
  removing.value = a
  dialog.value?.showModal()
}

// tombol Hapus di dalam dialog: baru benar-benar menghapus
function confirmRemove() {
  const a = removing.value
  dialog.value?.close()
  if (!a) return
  if (editing.value === a.id) reset()
  void run(() => deleteAnnouncement(a.id))
}

const state = (a: AdminAnnouncement) => {
  if (!a.published) return 'Menunggu persetujuan klien'
  if (a.type === 'update') return 'Update'
  return a.resolved_at ? 'Selesai' : 'Sedang berlangsung'
}

const stateClass = (a: AdminAnnouncement) => {
  if (!a.published) return 'wait'
  if (a.type === 'update') return 'info'
  return a.resolved_at ? 'done' : 'wait'
}

onMounted(() =>
  run(async () => {
    products.value = await listProducts()
    options.value = await listOptions()
    selectDefault()
  }),
)
</script>

<template>
  <div class="head">
    <div>
      <h1>Pengumuman</h1>
      <p class="muted">Buat pengumuman gangguan atau update yang tampil di halaman status publik. Jika gangguan sudah teratasi, klik Tandai selesai.</p>
    </div>
    <RouterLink class="btn primary" to="/cs/pengumuman/setelan">
      <AppIcon name="settings" />Setelan pengumuman
    </RouterLink>
  </div>

  <form class="card form" @submit.prevent="submit">
    <header>
      <h2>{{ editing ? 'Ubah pengumuman' : 'Buat pengumuman' }}</h2>
      <p class="muted">Tulis singkat dan jelas agar mudah dipahami klien.</p>
    </header>

    <div class="row">
      <template v-if="!editing">
        <FilterSelect v-model="productId" class="gap" label="Produk" :options="productOptions" />
        <FilterSelect v-model="type" class="gap" label="Jenis" :options="typeOptions" />
      </template>
      <FilterSelect
        v-if="kind.base === 'gangguan'"
        v-model="level"
        class="gap"
        label="Tingkat"
        :options="levelOptions"
      />
    </div>

    <div class="field">
      <label for="ann-title">Judul</label>
      <input
        id="ann-title"
        v-model="title"
        required
        maxlength="150"
        placeholder="Contoh: Fitur cetak struk terganggu"
      />
    </div>
    <div class="field">
      <label for="ann-body">Keterangan</label>
      <textarea
        id="ann-body"
        v-model="body"
        maxlength="2000"
        rows="5"
        placeholder="Jelaskan apa yang terjadi dan dampaknya."
      ></textarea>
      <small class="muted count">{{ body.length }}/2000</small>
    </div>

    <p v-if="error" class="rejected" role="alert">{{ error }}</p>
    <div class="submit">
      <button v-if="editing" class="btn" type="button" @click="reset">Batal</button>
      <button class="btn primary" type="submit" :disabled="busy">
        {{ editing ? 'Simpan' : 'Terbitkan' }}
      </button>
    </div>
  </form>

  <div class="card">
    <div class="tabs">
      <button
        v-for="t in tabs"
        :key="t.key"
        type="button"
        :class="{ active: tab === t.key }"
        :aria-pressed="tab === t.key"
        @click="tab = t.key"
      >
        {{ t.label }} ({{ groups[t.key].length }})
      </button>
    </div>

    <p v-if="!groups[tab].length" class="muted empty">{{ emptyText }}</p>
    <div v-else class="list">
      <article v-for="a in groups[tab]" :key="a.id">
        <div class="info-side">
          <div class="chips">
            <span class="chip" :class="stateClass(a)">{{ state(a) }}</span>
            <span v-if="a.type_label" class="chip info">{{ a.type_label }}</span>
            <span v-if="a.type === 'gangguan'" class="chip info">
              {{ a.level_label || (a.level === 'down' ? 'Mati total' : 'Terganggu sebagian') }}
            </span>
          </div>
          <h2>{{ a.title }}</h2>
          <p>{{ a.body }}</p>
        </div>

        <div class="action-side">
          <small class="muted">
            {{ a.product_name || 'Semua produk' }} · {{ formatDateTime(a.started_at) }}
            <template v-if="a.from_ticket">· dari aduan</template>
          </small>
          <div class="buttons">
            <button
              v-if="a.published && a.type === 'gangguan' && !a.resolved_at"
              class="solid green"
              type="button"
              :disabled="busy"
              @click="run(() => resolveAnnouncement(a.id))"
            >
              Tandai selesai
            </button>
            <button class="solid blue" type="button" @click="edit(a)">Ubah</button>
            <button class="solid red" type="button" :disabled="busy" @click="remove(a)">
              Hapus
            </button>
          </div>
        </div>
      </article>
    </div>
  </div>
    <dialog ref="dialog" aria-labelledby="remove-title">
    <h2 id="remove-title">Hapus pengumuman?</h2>
    <p>"{{ removing?.title }}" akan dihapus.</p>
    <div class="dialog-actions">
      <button class="btn" type="button" @click="dialog?.close()">Batal</button>
      <button class="solid red" type="button" @click="confirmRemove">Hapus</button>
    </div>
  </dialog>
</template>

<style scoped>
.head { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: flex-start; gap: 12px; }
.card { margin-top: 20px; padding: 24px; }
.form header { margin-bottom: 20px; padding-bottom: 12px; border-bottom: 1px solid var(--line); }
.form header h2, .form header p { margin: 0 0 4px; }
.row { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 0 16px; }
.gap { margin-bottom: 16px; }
.field { display: grid; gap: 6px; margin-bottom: 16px; }
.field label { font-weight: 600; }
input, textarea {
  width: 100%; padding: 10px 12px; border: 1px solid var(--control);
  border-radius: 6px; background: var(--surface); color: var(--text); font: inherit;
}
textarea { resize: vertical; }
.count { justify-self: end; }
.submit { display: flex; justify-content: flex-end; gap: 8px; }

.tabs { display: grid; grid-template-columns: repeat(3, 1fr); margin-bottom: 24px; border-bottom: 1px solid var(--line); }
.tabs button {
  min-height: 48px; border: 0; border-bottom: 3px solid transparent;
  background: none; color: var(--muted); font: inherit; cursor: pointer;
}
.tabs button.active { border-bottom-color: var(--action); color: var(--action); font-weight: 600; }
.empty { text-align: center; }

.list { display: grid; gap: 16px; }
article {
  display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center;
  gap: 20px; padding: 20px 24px; border: 1px solid var(--line); border-radius: 10px;
}
.info-side { flex: 1 1 360px; min-width: 0; max-width: 640px; line-height: 1.6; overflow-wrap: anywhere; }
.info-side h2 { margin: 8px 0 4px; font-size: 18px; }
.info-side p { margin: 0; white-space: pre-line; }
.chips { display: flex; flex-wrap: wrap; gap: 8px; }
.chip { padding: 3px 12px; border-radius: 99px; font-size: 12px; }
.done { background: #e4f3e8; color: #1d5b32; }
.info { background: #e3f0f7; color: #1f4e79; }
.wait { background: #fff1c7; color: #6b4a00; }

.action-side { display: flex; flex-direction: column; align-items: flex-end; gap: 16px; margin-left: auto; }
.buttons { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 12px; }
.solid {
  min-width: 110px; min-height: 44px; padding: 0 16px; border: 0; border-radius: 6px;
  color: #fff; font: inherit; font-weight: 600; cursor: pointer;
}
.solid:disabled { opacity: 0.6; cursor: default; }
.blue { background: var(--action); }
.red { background: #b3261e; }
.green { background: #1d6b3a; }
dialog {
  width: calc(100% - 32px); max-width: 400px; padding: 20px;
  border: 1px solid var(--line); border-radius: 12px;
  background: var(--surface); color: var(--text);
}
dialog::backdrop { background: color-mix(in srgb, var(--text) 50%, transparent); }
dialog h2 { margin: 0 0 12px; font-size: 16px; }
dialog p { margin: 0; overflow-wrap: anywhere; }
.dialog-actions { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-top: 20px; }
</style>