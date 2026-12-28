<script setup lang="ts">
import { computed, nextTick, ref, useId } from 'vue'

const props = defineProps<{
  label: string
  options: { value: string; label: string; css?: string }[]
}>()
const model = defineModel<string>({ required: true })
const id = useId()
const open = ref(false)
const active = ref(0) // pilihan yang sedang disorot keyboard
const button = ref<HTMLButtonElement>()
const list = ref<HTMLUListElement>()
const selected = computed(() => props.options.find((o) => o.value === model.value))

async function show() {
  active.value = Math.max(0, props.options.findIndex((o) => o.value === model.value))
  open.value = true
  await nextTick()
  list.value?.focus()
}

function close() {
  open.value = false
  button.value?.focus()
}

function choose(value: string) {
  model.value = value
  close()
}

async function move(index: number) {
  active.value = Math.min(Math.max(index, 0), props.options.length - 1)
  await nextTick()
  document.getElementById(`${id}-${active.value}`)?.scrollIntoView({ block: 'nearest' })
}

function pick() {
  const option = props.options[active.value]
  if (option) choose(option.value)
}

function leave(event: FocusEvent) {
  const box = event.currentTarget as HTMLElement
  if (!box.contains(event.relatedTarget as Node | null)) open.value = false
}
</script>

<template>
  <div class="group" @focusout="leave">
    <span :id="`${id}-label`" class="label">{{ label }}</span>
    <div class="box">
      <button
        ref="button"
        class="field"
        :class="{ open }"
        type="button"
        aria-haspopup="listbox"
        :aria-expanded="open"
        :aria-labelledby="`${id}-label ${id}-value`"
        @click="open ? close() : show()"
        @keydown.down.prevent="show"
        @keydown.up.prevent="show"
      >
        <span v-if="selected?.css" class="dot" :class="selected.css"></span>
        <span :id="`${id}-value`">{{ selected?.label }}</span>
      </button>
      <ul
        v-if="open"
        ref="list"
        class="list"
        role="listbox"
        tabindex="-1"
        :aria-labelledby="`${id}-label`"
        :aria-activedescendant="`${id}-${active}`"
        @keydown.down.prevent="move(active + 1)"
        @keydown.up.prevent="move(active - 1)"
        @keydown.home.prevent="move(0)"
        @keydown.end.prevent="move(options.length - 1)"
        @keydown.enter.prevent="pick"
        @keydown.space.prevent="pick"
        @keydown.esc.prevent.stop="close"
      >
        <li
          v-for="(o, i) in options"
          :id="`${id}-${i}`"
          :key="o.value"
          class="option"
          :class="{ selected: o.value === model, active: i === active }"
          role="option"
          :aria-selected="o.value === model"
          @mousemove="active = i"
          @click="choose(o.value)"
        >
          <span v-if="o.css" class="dot" :class="o.css"></span>
          {{ o.label }}
        </li>
      </ul>
    </div>
  </div>
</template>

<style scoped>
.label { display: block; margin-bottom: 4px; font-weight: 600; }
.box { position: relative; }

.field,
.option {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  color: var(--text);
  font: inherit;
  text-align: left;
  cursor: pointer;
}

.field {
  min-height: 44px;
  padding: 8px 14px 8px 12px;
  border: 1px solid var(--control);
  border-radius: 6px;
  background: var(--surface);
}

.field::after {
  content: '';
  margin-left: auto;
  width: 7px;
  height: 7px;
  border: solid var(--muted);
  border-width: 0 2px 2px 0;
  transform: translateY(-2px) rotate(45deg);
}

.field.open {
  border-color: var(--action);
  border-bottom-color: var(--line);
  border-radius: 6px 6px 0 0;
}

.field.open::after { transform: translateY(2px) rotate(225deg); }

.list {
  position: absolute;
  z-index: 9;
  top: 100%;
  left: 0;
  right: 0;
  max-height: 300px;
  overflow-y: auto;
  margin: 0;
  padding: 4px;
  list-style: none;
  background: var(--surface);
  border: 1px solid var(--action);
  border-top: 0;
  border-radius: 0 0 6px 6px;
  box-shadow: 0 8px 24px rgba(23, 36, 45, 0.14);
}

.option { min-height: 40px; padding: 8px 10px; border-radius: 6px; }
.option.selected { color: var(--action); font-weight: 600; }
.option.active { background: var(--selected); box-shadow: inset 3px 0 var(--action); }
.dot { width: 8px; height: 8px; border-radius: 50%; background: currentColor; }
.dot.closed { color: var(--muted); }
</style>