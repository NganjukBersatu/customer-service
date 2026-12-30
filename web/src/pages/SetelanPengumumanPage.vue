<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { RouterLink } from 'vue-router'
import FilterSelect from '../domains/ticket/FilterSelect.vue'
import {
  createOption,
  deleteOption,
  listOptions,
  renameOption,
  type AnnouncementOption,
} from '../domains/status/announcement-api'
import { errorMessage } from '../lib/api'

const options = ref<AnnouncementOption[]>([])
const error = ref('')
const busy = ref(false)

const BASE_TEXT: Record<AnnouncementOption['base'], string> = {
  gangguan: 'Gangguan (bisa ditandai selesai)',
  update: 'Info update',
  partial: 'Kuning (sebagian)',
  down: 'Merah (mati total)',
}

const form = reactive({
  type: { label: '', base: 'gangguan' },
  level: { label: '', base: 'partial' },
})

const groups = computed(() =>
  (
    [
      { field: 'type', title: 'Jenis', hint: 'Pilihan di dropdown Jenis.', bases: ['gangguan', 'update'] },
      { field: 'level', title: 'Tingkat', hint: 'Pilihan di dropdown Tingkat.', bases: ['partial', 'down'] },
    ] as const
  ).map((g) => ({
    ...g,
    items: options.value.filter((o) => o.field === g.field),
    choices: g.bases.map((b) => ({ value: b as string, label: BASE_TEXT[b] })),
  })),
)

async function run(action: () => Promise<unknown>) {
  busy.value = true
  error.value = ''
  try {
    await action()
    options.value = await listOptions()
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    busy.value = false
  }
}

const add = (field: AnnouncementOption['field']) =>
  run(async () => {
    const { label, base } = form[field]
    await createOption({ field, base: base as AnnouncementOption['base'], label })
    form[field].label = ''
  })

const editing = ref('')
const editLabel = ref('')

function startEdit(o: AnnouncementOption) {
  editing.value = o.id
  editLabel.value = o.label
}

const saveEdit = () =>
  run(async () => {
    await renameOption(editing.value, editLabel.value)
    editing.value = ''
  })

const dialog = ref<HTMLDialogElement | null>(null)
const removing = ref<AnnouncementOption | null>(null)

function askRemove(o: AnnouncementOption) {
  removing.value = o
  dialog.value?.showModal()
}

function confirmRemove() {
  const o = removing.value
  dialog.value?.close()
  if (o) void run(() => deleteOption(o.id))
}

onMounted(() => run(async () => {}))
</script>

<template>
  <RouterLink to="/cs/pengumuman">Kembali ke Pengumuman</RouterLink>
  <h1>Setelan pengumuman</h1>
  <p class="muted">
    Atur pilihan dropdown di halaman Pengumuman. Pengumuman yang sudah terbit tidak ikut berubah.
  </p>
  <p v-if="error" class="rejected" role="alert">{{ error }}</p>

  <section v-for="g in groups" :key="g.field" class="card">
    <h2>{{ g.title }}</h2>
    <p class="muted">{{ g.hint }}</p>

    <form class="add" @submit.prevent="add(g.field)">
      <label class="name">
        Nama pilihan
        <input v-model="form[g.field].label" required maxlength="40" />
      </label>
      <FilterSelect v-model="form[g.field].base" class="base" label="Tampil sebagai" :options="g.choices" />
      <button class="btn primary" type="submit" :disabled="busy">Tambah</button>
    </form>

    <ul>
      <li v-for="o in g.items" :key="o.id">
        <form v-if="editing === o.id" class="row" @submit.prevent="saveEdit">
          <input v-model="editLabel" class="grow" required maxlength="40" aria-label="Nama pilihan" />
          <button class="btn primary" type="submit" :disabled="busy">Simpan</button>
          <button class="btn" type="button" @click="editing = ''">Batal</button>
        </form>
        <div v-else class="row">
          <span class="grow">
            <b>{{ o.label }}</b><br />
            <small class="muted">{{ BASE_TEXT[o.base] }}</small>
          </span>
          <button class="btn" type="button" @click="startEdit(o)">Ubah</button>
          <button class="btn" type="button" :disabled="busy || g.items.length < 2" @click="askRemove(o)">
            Hapus
          </button>
        </div>
      </li>
    </ul>
  </section>

  <dialog ref="dialog" aria-labelledby="remove-option">
    <h2 id="remove-option">Hapus pilihan?</h2>
    <p>"{{ removing?.label }}" akan dihapus dari dropdown.</p>
    <div class="row end">
      <button class="btn" type="button" @click="dialog?.close()">Batal</button>
      <button class="btn primary" type="button" @click="confirmRemove">Hapus</button>
    </div>
  </dialog>
</template>

<style scoped>
.card { margin-top: 20px; padding: 24px; }
h2 { margin: 0 0 4px; font-size: 18px; }
.add { display: flex; flex-wrap: wrap; align-items: flex-end; gap: 16px; margin: 16px 0; }
.name { display: grid; flex: 1 1 240px; gap: 4px; font-weight: 600; }
.base { flex: 1 1 260px; }
input { min-height: 44px; padding: 8px 12px; border: 1px solid var(--control); border-radius: 6px; background: var(--surface); color: var(--text); font: inherit; }
ul { margin: 0; padding: 0; list-style: none; }
li { padding: 12px 0; border-top: 1px solid var(--line); overflow-wrap: anywhere; }
.row { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; }
.grow { flex: 1 1 200px; min-width: 0; }
.btn:disabled { opacity: 0.5; cursor: not-allowed; }
.end { justify-content: flex-end; margin-top: 20px; }
dialog { width: calc(100% - 32px); max-width: 400px; padding: 20px; border: 1px solid var(--line); border-radius: 12px; background: var(--surface); color: var(--text); }
dialog::backdrop { background: color-mix(in srgb, var(--text) 50%, transparent); }
</style>
