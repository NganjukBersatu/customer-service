<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import ProductSecret from '../components/ProductSecret.vue'
import { errorMessage } from '../lib/api'
import { createProduct, helpUrl, listProducts, updateProduct, type Product } from '../lib/products'

type LoadState = 'loading' | 'error' | 'ready'

const route = useRoute()
const router = useRouter()

const products = ref<Product[]>([])
const state = ref<LoadState>('loading')
const loadError = ref('')
const notice = ref('')
const noticeBad = ref(false)
const busyId = ref('')
const copied = ref('')
const search = ref('')

const formDialog = ref<HTMLDialogElement | null>(null)
const confirmDialog = ref<HTMLDialogElement | null>(null)
const editing = ref<Product | null>(null) // null = tambah produk baru
const target = ref<Product | null>(null) // produk yang mau diputus
const nameInput = ref('')
const nameError = ref('')
const saving = ref(false)

const filtered = computed(() => {
  const q = search.value.trim().toLowerCase()
  if (!q) return products.value
  return products.value.filter(
    (p) => p.name.toLowerCase().includes(q) || p.code.toLowerCase().includes(q),
  )
})

const detailId = computed(() => String(route.query.produk ?? ''))
const selected = computed(() => products.value.find((p) => String(p.id) === detailId.value))

function openDetail(p: Product) {
  router.push({ query: { ...route.query, produk: p.id } })
}

function closeDetail() {
  router.push({ query: { ...route.query, produk: undefined } })
}

// Belum dipakai sampai aduan pertama masuk, setelah itu Aktif.
function connection(p: Product) {
  if (!p.active) return { css: 'rejected', icon: 'unlink', text: 'Diputus' }
  if (p.ticket_total > 0) return { css: 'resolved', icon: 'circle-check', text: 'Aktif' }
  return { css: 'waiting', icon: 'link', text: 'Belum dipakai' }
}

let noticeTimer: number | undefined
function say(text: string, bad = false) {
  notice.value = text
  noticeBad.value = bad
  window.clearTimeout(noticeTimer)
  noticeTimer = window.setTimeout(() => (notice.value = ''), 6000)
}

async function load() {
  state.value = 'loading'
  try {
    products.value = await listProducts()
    state.value = 'ready'
  } catch (e) {
    loadError.value = errorMessage(e)
    state.value = 'error'
  }
}

async function refresh() {
  try {
    products.value = await listProducts()
  } catch (e) {
    say(errorMessage(e), true)
  }
}

function openAdd() {
  editing.value = null
  nameInput.value = ''
  nameError.value = ''
  formDialog.value?.showModal()
}

function openRename(p: Product) {
  editing.value = p
  nameInput.value = p.name
  nameError.value = ''
  formDialog.value?.showModal()
}

async function submitForm() {
  if (saving.value) return
  const name = nameInput.value.trim().replace(/\s+/g, ' ')
  if (!name) {
    nameError.value = 'Isi nama produk.'
    return
  }
  saving.value = true
  nameError.value = ''
  try {
    if (editing.value) {
      if (name !== editing.value.name) {
        await updateProduct(editing.value.id, { name })
        say(`Nama produk diubah menjadi ${name}.`)
      }
    } else {
      const p = await createProduct(name)
      say(`Produk ${p.name} ditambahkan. Buka Kelola untuk menyalin tautan Bantuannya.`)
    }
    formDialog.value?.close()
    await refresh()
  } catch (e) {
    nameError.value = errorMessage(e)
  } finally {
    saving.value = false
  }
}

async function setActive(p: Product, active: boolean) {
  busyId.value = p.id
  try {
    await updateProduct(p.id, { active })
    say(active ? `${p.name} disambungkan kembali.` : `Sambungan ${p.name} diputus.`)
    await refresh()
  } catch (e) {
    say(errorMessage(e), true)
  } finally {
    busyId.value = ''
  }
}

function askDisconnect(p: Product) {
  target.value = p
  confirmDialog.value?.showModal()
}

async function confirmDisconnect() {
  const p = target.value
  confirmDialog.value?.close()
  if (p) await setActive(p, false)
}

async function copy(text: string, key: string) {
  try {
    await navigator.clipboard.writeText(text)
    copied.value = key
    say('Tersalin ke papan klip.')
    window.setTimeout(() => {
      if (copied.value === key) copied.value = ''
    }, 2000)
  } catch {
    say('Gagal menyalin. Salin secara manual.', true)
  }
}

onMounted(load)
</script>

<template>
  <button v-if="detailId" class="btn small back" type="button" @click="closeDetail">
    ← Kembali ke Produk
  </button>

  <div v-else class="head">
    <div>
      <h1>Produk</h1>
      <p class="muted">Daftar produk yang sudah diserahkan kepada klien. Tambahkan produk baru lewat Tambah produk, atau klik Kelola untuk melihat tautan Bantuan dan aksi lainnya.</p>
    </div>
    <button class="btn primary" type="button" @click="openAdd">
      <AppIcon name="plus" />Tambah produk
    </button>
  </div>

  <p class="notice" :class="{ bad: noticeBad }" role="status">{{ notice }}</p>

  <div v-if="state === 'loading'" class="card state" role="status">
    <AppIcon name="loader" class="spin" /><span>Memuat produk…</span>
  </div>

  <div v-else-if="state === 'error'" class="card state" role="alert">
    <AppIcon name="circle-alert" />
    <span>{{ loadError }}</span>
    <button class="btn small retry" type="button" @click="load">
      <AppIcon name="rotate-cw" />Coba lagi
    </button>
  </div>

  <!-- Halaman detail -->
  <template v-else-if="detailId">
    <p v-if="!selected" class="card empty">Produk tidak ditemukan.</p>

       <div v-else class="detail">
      <div class="card hero">
        <div class="top">
          <span class="avatar" aria-hidden="true">{{ selected.name.charAt(0).toUpperCase() }}</span>
          <div>
            <h1>{{ selected.name }}</h1>
            <span class="st" :class="connection(selected).css">
              <AppIcon :name="connection(selected).icon" />
              {{ connection(selected).text }}
            </span>
          </div>
        </div>

        <div class="acts">
          <button
            class="btn"
            type="button"
            :disabled="busyId === selected.id"
            @click="openRename(selected)"
          >
            <AppIcon name="pencil" />Ubah nama
          </button>
          <button
            v-if="selected.active && selected.ticket_total > 0"
            class="btn"
            type="button"
            :disabled="busyId === selected.id"
            @click="askDisconnect(selected)"
          >
            <AppIcon name="unlink" />Putuskan
          </button>
          <button
            v-else-if="!selected.active"
            class="btn primary"
            type="button"
            :disabled="busyId === selected.id"
            @click="setActive(selected, true)"
          >
            <AppIcon name="link" />Sambungkan
          </button>
        </div>
      </div>

      <ProductSecret :product-id="selected.id" />
      <div class="columns">
        <section class="card">
          <h2>Informasi produk</h2>

          <div class="row">
            <span class="label">Kode produk</span>
            <div class="box">
              <code>{{ selected.code }}</code>
              <button
                class="btn small"
                type="button"
                aria-label="Salin kode produk"
                @click="copy(selected.code, 'code')"
              >
                <AppIcon :name="copied === 'code' ? 'check' : 'copy'" />
                {{ copied === 'code' ? 'Tersalin' : 'Salin' }}
              </button>
            </div>
          </div>

          <div class="row">
            <span class="label">Tautan Bantuan</span>
            <div class="box">
              <a class="lnk" :href="helpUrl(selected.code)" target="_blank" rel="noopener">
                {{ helpUrl(selected.code) }}
              </a>
              <button
                class="btn small"
                type="button"
                aria-label="Salin tautan Bantuan"
                @click="copy(helpUrl(selected.code), 'url')"
              >
                <AppIcon :name="copied === 'url' ? 'check' : 'copy'" />
                {{ copied === 'url' ? 'Tersalin' : 'Salin' }}
              </button>
            </div>
            <small class="muted">Pasang tautan ini di produk klien.</small>
          </div>
        </section>

        <section class="card">
          <h2>Ringkasan aduan</h2>
          <div class="summary">
            <div>
              <b>{{ selected.ticket_total }}</b>
              <span class="label">Total aduan</span>
            </div>
            <div>
              <b>{{ selected.ticket_open }}</b>
              <span class="label">Belum selesai</span>
            </div>
          </div>
        </section>
      </div>
    </div>
  </template>

  <!-- Daftar kartu -->
  <p v-else-if="products.length === 0" class="card empty" role="status">
    <b>Belum ada produk.</b><br />
    Pilih Tambah produk untuk membuat kode dan tautan Bantuan pertama.
  </p>

  <template v-else>
    <input v-model="search" type="search" placeholder="Cari produk" aria-label="Cari produk" />

    <p v-if="filtered.length === 0" class="card empty" role="status">Produk tidak ditemukan.</p>

    <div v-else class="grid">
      <article v-for="p in filtered" :key="p.id" class="card item">
        <div class="top">
          <span class="avatar" aria-hidden="true">{{ p.name.charAt(0).toUpperCase() }}</span>
          <div>
            <h2>{{ p.name }}</h2>
            <span class="st" :class="connection(p).css">
              <AppIcon :name="connection(p).icon" />
              {{ connection(p).text }}
            </span>
          </div>
        </div>

        <div class="stats">
          <div><b>{{ p.ticket_total }}</b><span>Aduan</span></div>
          <div><b>{{ p.ticket_open }}</b><span>Belum selesai</span></div>
          <div><b>{{ p.code }}</b><span>Kode produk</span></div>
        </div>

        <button
          class="btn primary manage"
          type="button"
          :aria-label="`Kelola ${p.name}`"
          @click="openDetail(p)"
        >
          Kelola
        </button>
      </article>
    </div>
  </template>

  <dialog ref="formDialog" aria-labelledby="form-title">
    <form novalidate @submit.prevent="submitForm">
      <h2 id="form-title">{{ editing ? 'Ubah nama produk' : 'Tambah produk' }}</h2>
      <div class="field">
        <label for="product-name">Nama produk</label>
        <input
          id="product-name"
          v-model="nameInput"
          maxlength="100"
          autocomplete="off"
          :aria-invalid="nameError ? 'true' : undefined"
          :aria-describedby="nameError ? 'product-name-err' : undefined"
        />
        <small v-if="!editing" class="muted">Kode produk dan tautan Bantuan dibuat otomatis.</small>
        <p v-if="nameError" id="product-name-err" class="err" role="alert">
          <AppIcon name="circle-alert" />{{ nameError }}
        </p>
      </div>
      <div class="actions">
        <button class="btn" type="button" @click="formDialog?.close()">Batal</button>
        <button class="btn primary" :disabled="saving">
          {{ saving ? 'Menyimpan…' : 'Simpan' }}
        </button>
      </div>
    </form>
  </dialog>

  <dialog ref="confirmDialog" aria-labelledby="confirm-title">
    <h2 id="confirm-title">Putuskan sambungan?</h2>
    <p>
      {{ target?.name }} tidak akan bisa mengirim aduan baru sampai disambungkan lagi. Aduan yang
      sudah masuk tetap tersimpan.
    </p>
    <div class="actions">
      <button class="btn" type="button" @click="confirmDialog?.close()">Batal</button>
      <button class="btn primary" type="button" @click="confirmDisconnect">Ya, putuskan</button>
    </div>
  </dialog>
</template>

<style scoped>
.head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
  flex-wrap: wrap;
}

.notice {
  min-height: 20px;
  margin: 8px 0;
  color: var(--success);
  font-weight: 500;
}

.notice.bad {
  color: var(--danger);
}

.state {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.retry {
  margin-left: auto;
}

.spin {
  animation: spin 1s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

@media (prefers-reduced-motion: reduce) {
  .spin {
    animation: none;
  }
}

.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(280px, 100%), 1fr));
  gap: 16px;
  margin-top: 20px;
}

.item {
  display: flex;
  flex-direction: column;
  gap: 16px;
  margin: 0;
  min-width: 0;
}

.top {
  display: flex;
  gap: 12px;
  align-items: flex-start;
}

.top h1,
.top h2 {
  margin: 0 0 6px;
  overflow-wrap: anywhere;
}

.top h2 {
  font-size: 16px;
}

.avatar {
  flex: none;
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  border-radius: 8px;
  background: #33669e;
  color: #fff;
  font-size: 18px;
  font-weight: 700;
}

.stats {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
  padding: 12px 0;
  border-block: 1px solid var(--line);
}

.stats b {
  display: block;
  overflow-wrap: anywhere;
}

.stats span {
  font-size: 12px;
  color: var(--muted);
}

.manage {
  width: 100%;
  justify-content: center;
  margin-top: auto;
}

.back {
  margin-bottom: 8px;
}

.detail {
  display: grid;
  gap: 16px;
}

.detail .card {
  margin: 0;
  min-width: 0;
}

.hero {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 16px;
}

.acts {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.columns {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
  gap: 16px;
}

.columns h2 {
  margin: 0 0 16px;
  font-size: 16px;
}

.row + .row {
  margin-top: 16px;
}

.label {
  display: block;
  font-size: 12px;
  color: var(--muted);
}

.box {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  margin: 4px 0;
  padding: 8px 8px 8px 12px;
  border: 1px solid var(--line);
  border-radius: 8px;
}

.summary {
  display: grid;
  gap: 12px;
}

.summary > div {
  padding: 12px 16px;
  border: 1px solid var(--line);
  border-radius: 8px;
}

.summary b {
  display: block;
  font-size: 28px;
}

@media (max-width: 900px) {
  .columns {
    grid-template-columns: minmax(0, 1fr);
  }
}

code {
  font-family: ui-monospace, Consolas, monospace;
}

.lnk {
  min-width: 0;
  overflow-wrap: anywhere;
}

.btn.small {
  min-height: 32px;
  padding: 0 12px;
}

.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

dialog {
  border: 1px solid var(--line);
  border-radius: 12px;
  padding: 20px;
  width: calc(100% - 32px);
  max-width: 400px;
  color: var(--text);
}

dialog::backdrop {
  background: rgba(23, 36, 45, 0.5);
}

dialog p {
  margin: 0;
}

.field {
  margin-bottom: 16px;
}

label {
  display: block;
  font-weight: 500;
  margin-bottom: 4px;
}

input {
  width: 100%;
  min-height: 44px;
  padding: 8px 12px;
  border: 1px solid var(--control);
  border-radius: 6px;
  background: var(--surface);
  color: var(--text);
  font: 14px system-ui, 'Segoe UI', sans-serif;
}

input[aria-invalid='true'] {
  border: 2px solid var(--danger);
}

.err {
  display: flex;
  gap: 4px;
  margin: 4px 0 0;
  color: var(--danger);
  font-size: 12px;
}

.actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-top: 20px;
}
</style>