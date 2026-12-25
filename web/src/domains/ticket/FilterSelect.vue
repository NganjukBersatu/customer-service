<script setup lang="ts">
import { computed, ref } from 'vue'

const props = defineProps<{
  label: string
  options: { value: string; label: string; css?: string }[]
}>()
const model = defineModel<string>({ required: true })
const open = ref(false)
const selected = computed(() => props.options.find((o) => o.value === model.value))

function choose(value: string) {
  model.value = value
  open.value = false
}

function leave(event: FocusEvent) {
  const box = event.currentTarget as HTMLElement
  if (!box.contains(event.relatedTarget as Node | null)) open.value = false
}
</script>

<template>
  <div class="group" @focusout="leave" @keydown.esc="open = false">
    <span class="label">{{ label }}</span>
    <div class="box">
      <button class="field" :class="{ open }" type="button" :aria-expanded="open" @click="open = !open">
        <span v-if="selected?.css" class="dot" :class="selected.css"></span>
        {{ selected?.label }}
      </button>
      <div v-if="open" class="list">
        <button
          v-for="o in options"
          :key="o.value"
          class="option"
          :class="{ active: o.value === model }"
          type="button"
          @click="choose(o.value)"
        >
          <span v-if="o.css" class="dot" :class="o.css"></span>
          {{ o.label }}
        </button>
      </div>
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
  padding: 4px;
  background: var(--surface);
  border: 1px solid var(--action);
  border-top: 0;
  border-radius: 0 0 6px 6px;
  box-shadow: 0 8px 24px rgba(23, 36, 45, 0.14);
}

.option {
  min-height: 40px;
  padding: 8px 10px;
  border: 0;
  border-radius: 6px;
  background: transparent;
}

.option:hover { background: var(--bg); }
.option.active { background: var(--selected); font-weight: 600; }
.dot { width: 8px; height: 8px; border-radius: 50%; background: currentColor; }
.dot.closed { color: var(--muted); }
</style>