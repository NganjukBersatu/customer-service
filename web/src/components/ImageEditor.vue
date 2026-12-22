<script setup lang="ts">
import { onMounted, ref } from 'vue'

const props = defineProps<{ file: File }>()
const emit = defineEmits<{ save: [file: File]; replace: []; cancel: [] }>()

const MAX_SIDE = 2560
const COLORS = [
  { name: 'Putih', value: '#ffffff' },
  { name: 'Merah', value: '#ef4444' },
  { name: 'Kuning', value: '#facc15' },
  { name: 'Hijau', value: '#22c55e' },
  { name: 'Hitam', value: '#000000' },
]

const dlg = ref<HTMLDialogElement | null>(null)
const canvas = ref<HTMLCanvasElement | null>(null)
const mode = ref<'draw' | 'crop'>('draw')
const color = ref('#ef4444')
const box = ref<{ x: number; y: number; w: number; h: number } | null>(null)
const boxStyle = ref<Record<string, string>>({})
const ready = ref(false)
const canUndo = ref(false)
const failed = ref(false)

let history: HTMLCanvasElement[] = []
let start: { x: number; y: number } | null = null

const ctx = () => canvas.value!.getContext('2d')!

function copy() {
  const c = document.createElement('canvas')
  c.width = canvas.value!.width
  c.height = canvas.value!.height
  c.getContext('2d')!.drawImage(canvas.value!, 0, 0)
  return c
}

function snapshot() {
  history.push(copy())
  if (history.length > 10) history.shift()
  canUndo.value = true
}

function clearBox() {
  box.value = null
  start = null
}

function undo() {
  const prev = history.pop()
  if (!prev) return
  canvas.value!.width = prev.width
  canvas.value!.height = prev.height
  ctx().drawImage(prev, 0, 0)
  canUndo.value = history.length > 0
  clearBox()
}

function rotate(dir: 1 | -1) {
  snapshot()
  clearBox()
  const src = history[history.length - 1]!
  const cv = canvas.value!
  cv.width = src.height
  cv.height = src.width
  const c = ctx()
  c.save()
  c.translate(cv.width / 2, cv.height / 2)
  c.rotate((dir * Math.PI) / 2)
  c.drawImage(src, -src.width / 2, -src.height / 2)
  c.restore()
}

function setMode(m: 'draw' | 'crop') {
  mode.value = m
  clearBox()
}

function point(e: PointerEvent) {
  const cv = canvas.value!
  const r = cv.getBoundingClientRect()
  const clamp = (n: number, max: number) => Math.min(Math.max(n, 0), max)
  return {
    x: clamp(((e.clientX - r.left) * cv.width) / r.width, cv.width),
    y: clamp(((e.clientY - r.top) * cv.height) / r.height, cv.height),
  }
}

function down(e: PointerEvent) {
  if (!ready.value) return
  const cv = canvas.value!
  cv.setPointerCapture(e.pointerId)
  start = point(e)
  if (mode.value === 'crop') {
    box.value = null
    return
  }
  snapshot()
  const c = ctx()
  c.strokeStyle = color.value
  c.lineWidth = Math.max(4, Math.round(Math.max(cv.width, cv.height) / 150))
  c.lineCap = 'round'
  c.lineJoin = 'round'
  c.beginPath()
  c.moveTo(start.x, start.y)
  c.lineTo(start.x, start.y)
  c.stroke()
}

function move(e: PointerEvent) {
  if (!start) return
  const p = point(e)
  if (mode.value === 'draw') {
    ctx().lineTo(p.x, p.y)
    ctx().stroke()
    return
  }
  const cv = canvas.value!
  const b = {
    x: Math.round(Math.min(start.x, p.x)),
    y: Math.round(Math.min(start.y, p.y)),
    w: Math.round(Math.abs(p.x - start.x)),
    h: Math.round(Math.abs(p.y - start.y)),
  }
  box.value = b
  boxStyle.value = {
    left: `${(b.x / cv.width) * 100}%`,
    top: `${(b.y / cv.height) * 100}%`,
    width: `${(b.w / cv.width) * 100}%`,
    height: `${(b.h / cv.height) * 100}%`,
  }
}

function up() {
  start = null
}

function applyCrop() {
  const b = box.value
  if (!b || b.w < 10 || b.h < 10) return
  snapshot()
  const src = history[history.length - 1]!
  canvas.value!.width = b.w
  canvas.value!.height = b.h
  ctx().drawImage(src, b.x, b.y, b.w, b.h, 0, 0, b.w, b.h)
  clearBox()
}

function save() {
  if (!ready.value) return
  applyCrop()
  const type = props.file.type
  canvas.value!.toBlob(
    (blob) => {
      if (blob) emit('save', new File([blob], props.file.name, { type }))
      else failed.value = true
    },
    type,
    0.9,
  )
}

onMounted(async () => {
  dlg.value?.showModal()
  try {
    const img = await createImageBitmap(props.file)
    const scale = Math.min(1, MAX_SIDE / Math.max(img.width, img.height))
    const cv = canvas.value!
    cv.width = Math.round(img.width * scale)
    cv.height = Math.round(img.height * scale)
    ctx().drawImage(img, 0, 0, cv.width, cv.height)
    img.close()
    history = []
    ready.value = true
  } catch {
    failed.value = true
  }
})
</script>

<template>
  <dialog ref="dlg" class="editor" aria-label="Edit gambar" @cancel.prevent="emit('cancel')">
    <div class="bar">
      <button type="button" @click="emit('cancel')">Batal</button>
      <span class="space"></span>
      <button type="button" :aria-pressed="mode === 'crop'" @click="setMode('crop')">Potong</button>
      <button type="button" aria-label="Putar ke kiri" @click="rotate(-1)">↺</button>
      <button type="button" aria-label="Putar ke kanan" @click="rotate(1)">↻</button>
      <button type="button" :aria-pressed="mode === 'draw'" @click="setMode('draw')">Coret</button>
      <button type="button" :disabled="!canUndo" @click="undo">Urungkan</button>
      <button type="button" @click="emit('replace')">Ganti</button>
    </div>

    <p v-if="failed" role="alert">Gambar tidak dapat diproses.</p>

    <div class="stage">
      <div class="wrap">
        <canvas
          ref="canvas"
          @pointerdown="down"
          @pointermove="move"
          @pointerup="up"
          @pointercancel="up"
        ></canvas>
        <div v-if="box" class="crop" :style="boxStyle"></div>
      </div>
    </div>

    <div class="bar">
      <template v-if="mode === 'draw'">
        <button
          v-for="c in COLORS"
          :key="c.value"
          type="button"
          class="dot"
          :style="{ background: c.value }"
          :aria-label="`Warna ${c.name}`"
          :aria-pressed="color === c.value"
          @click="color = c.value"
        ></button>
      </template>
      <button v-else type="button" :disabled="!box" @click="applyCrop">Terapkan potongan</button>
      <span class="space"></span>
      <button type="button" class="save" :disabled="!ready" @click="save">Simpan</button>
    </div>
  </dialog>
</template>

<style scoped>
dialog.editor {
  width: 100vw;
  height: 100dvh;
  max-width: 100vw;
  max-height: 100dvh;
  box-sizing: border-box;
  margin: 0;
  padding: 12px;
  border: 0;
  border-radius: 0;
  background: #111827;
  color: #fff;
}
dialog.editor[open] { display: flex; flex-direction: column; gap: 12px; }
.bar { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.space { flex: 1; }
.bar button {
  min-width: 44px;
  height: 44px;
  padding: 0 14px;
  border: 0;
  border-radius: 8px;
  background: #374151;
  color: #fff;
  font: inherit;
  cursor: pointer;
}
.bar button[aria-pressed='true'] { background: #2563eb; }
.bar button:disabled { opacity: 0.4; cursor: not-allowed; }
.bar button.save { background: #33669f; font-weight: 600; }
.bar button.dot { border: 2px solid #9ca3af; border-radius: 50%; padding: 0; }
.bar button.dot[aria-pressed='true'] { outline: 3px solid #60a5fa; outline-offset: 2px; }
.stage { flex: 1; min-height: 0; display: flex; align-items: center; justify-content: center; }
.wrap { position: relative; line-height: 0; overflow: hidden; }
canvas { max-width: 100%; max-height: calc(100dvh - 220px); touch-action: none; cursor: crosshair; }
.crop {
  position: absolute;
  border: 2px dashed #fff;
  box-shadow: 0 0 0 9999px rgb(0 0 0 / 55%);
  pointer-events: none;
}
</style>