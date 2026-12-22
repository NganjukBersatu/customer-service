<script setup lang="ts">
import { onMounted, ref } from 'vue'
import {
  createAnnouncement,
  deleteAnnouncement,
  listAnnouncements,
  resolveAnnouncement,
  updateAnnouncement,
  type AdminAnnouncement,
} from '../domains/status/announcement-api'
import { formatDateTime } from '../domains/status/status-utils'
import type { Announcement, Level } from '../domains/status/types'
import { errorMessage } from '../lib/api'
import { listProducts, type Product } from '../lib/products'

const items = ref<AdminAnnouncement[]>([])
const products = ref<Product[]>([])
const editing = ref<string | null>(null)
const productId = ref('')
const type = ref<Announcement['type']>('gangguan')
const level = ref<Level>('partial')
const title = ref('')
const body = ref('')
const error = ref('')
const busy = ref(false)

function reset() {
  editing.value = null
  title.value = ''
  body.value = ''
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
      level: type.value === 'gangguan' ? level.value : undefined,
      title: title.value,
      body: body.value,
    }
    if (editing.value) await updateAnnouncement(editing.value, content)
    else
      await createAnnouncement({
        ...content,
        type: type.value,
        product_id: productId.value || undefined,
      })
    reset()
  })

function edit(a: AdminAnnouncement) {
  editing.value = a.id
  type.value = a.type
  level.value = a.level ?? 'partial'
  title.value = a.title
  body.value = a.body
  window.scrollTo(0, 0)
}

function remove(a: AdminAnnouncement) {
  if (!window.confirm(`Hapus "${a.title}"?`)) return
  if (editing.value === a.id) reset()
  void run(() => deleteAnnouncement(a.id))
}

const state = (a: AdminAnnouncement) => {
  if (!a.published) return 'Menunggu persetujuan klien'
  if (a.type === 'update') return 'Update'
  return a.resolved_at ? 'Selesai' : 'Sedang berlangsung'
}

onMounted(() =>
  run(async () => {
    products.value = await listProducts()
  }),
)
</script>

<template>
  <h1>Pengumuman</h1>
  <p class="muted">Tampil di halaman status publik.</p>

  <form class="card" @submit.prevent="submit">
    <h2>{{ editing ? 'Ubah pengumuman' : 'Buat pengumuman' }}</h2>
    <template v-if="!editing">
      <label>
        Produk
        <select v-model="productId">
          <option value="">Semua produk</option>
          <option v-for="p in products" :key="p.id" :value="p.id">{{ p.name }}</option>
        </select>
      </label>
      <label>
        Jenis
        <select v-model="type">
          <option value="gangguan">Gangguan</option>
          <option value="update">Update</option>
        </select>
      </label>
    </template>
    <label v-if="type === 'gangguan'">
      Tingkat
      <select v-model="level">
        <option value="partial">Terganggu sebagian</option>
        <option value="down">Mati total</option>
      </select>
    </label>
    <label>Judul <input v-model="title" required maxlength="150" /></label>
    <label>Keterangan <textarea v-model="body" maxlength="2000" rows="4"></textarea></label>
    <p v-if="error" class="rejected" role="alert">{{ error }}</p>
    <div class="actions">
      <button class="btn primary" type="submit" :disabled="busy">
        {{ editing ? 'Simpan' : 'Terbitkan' }}
      </button>
      <button v-if="editing" class="btn" type="button" @click="reset">Batal</button>
    </div>
  </form>

  <div class="card">
    <p v-if="!items.length" class="muted">Belum ada pengumuman.</p>
    <article v-for="a in items" :key="a.id">
      <span class="st">{{ state(a) }}</span>
      <h2>{{ a.title }}</h2>
      <p>{{ a.body }}</p>
      <p class="muted">
        {{ a.product_name || 'Semua produk' }} · {{ formatDateTime(a.started_at) }}
        <template v-if="a.from_ticket">· dari aduan</template>
      </p>
      <div class="actions">
        <button
          v-if="a.published && a.type === 'gangguan' && !a.resolved_at"
          class="btn primary"
          type="button"
          :disabled="busy"
          @click="run(() => resolveAnnouncement(a.id))"
        >
          Tandai selesai
        </button>
        <button class="btn" type="button" @click="edit(a)">Ubah</button>
        <button class="btn" type="button" :disabled="busy" @click="remove(a)">Hapus</button>
      </div>
    </article>
  </div>
</template>

<style scoped>
.card { margin-top: 20px; }
label { display: grid; gap: 4px; margin-bottom: 16px; font-weight: 600; }
input, select, textarea {
  width: 100%; padding: 10px 12px; border: 1px solid var(--control);
  border-radius: 6px; background: var(--surface); color: var(--text); font: inherit;
}
article + article { margin-top: 16px; padding-top: 16px; border-top: 1px solid var(--line); }
article h2 { margin: 8px 0 4px; }
article p { margin: 0 0 8px; }
.actions { display: flex; flex-wrap: wrap; gap: 8px; }
</style>