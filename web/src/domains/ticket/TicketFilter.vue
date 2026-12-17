<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { STATUS_META, STATUS_ORDER, type TicketStatus } from '../../lib/status'
import FilterSelect from './FilterSelect.vue'
import { TICKET_TEXT as text } from './ticket-text'

const props = defineProps<{ products: string[]; statuses?: TicketStatus[] }>()
const query = defineModel<string>('query', { required: true })
const status = defineModel<string>('status', { required: true })
const product = defineModel<string>('product', { required: true })

const box = ref<HTMLDetailsElement>()
const statusOptions = [
  { value: '', label: text.allStatus },
    ...(props.statuses ?? STATUS_ORDER).map((s) => ({ value: s, label: STATUS_META[s].label, css: STATUS_META[s].css })),
]
const productOptions = computed(() => [
  { value: '', label: text.allProducts },
  ...props.products.map((p) => ({ value: p, label: p })),
])
const summary = computed(() => {
  const chosen = [STATUS_META[status.value as TicketStatus]?.label, product.value].filter(Boolean)
  return chosen.join(', ') || text.allFilters
})

function closeOutside(event: MouseEvent) {
  if (box.value && !event.composedPath().includes(box.value)) box.value.open = false
}
onMounted(() => document.addEventListener('click', closeOutside))
onBeforeUnmount(() => document.removeEventListener('click', closeOutside))
</script>

<template>
  <div class="tools">
    <input v-model="query" type="search" :placeholder="text.search" :aria-label="text.search" />
    <details ref="box" class="filter">
      <summary>{{ summary }}</summary>
      <div class="panel">
        <FilterSelect v-model="status" :label="text.status" :options="statusOptions" />
        <FilterSelect v-model="product" :label="text.product" :options="productOptions" />
      </div>
    </details>
  </div>
</template>

<style scoped>
.tools { display: flex; gap: 12px; margin-bottom: 16px; }

input,
summary {
  width: 100%;
  min-height: 44px;
  padding: 8px 12px;
  border: 1px solid var(--control);
  border-radius: 6px;
  background: var(--surface);
  color: var(--text);
  font: inherit;
}

input { flex: 2; }
.filter { flex: 1; position: relative; }

summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  cursor: pointer;
  list-style: none;
}

summary::-webkit-details-marker { display: none; }

summary::after {
  content: '';
  width: 7px;
  height: 7px;
  border: solid var(--muted);
  border-width: 0 2px 2px 0;
  transform: rotate(45deg);
}

.filter[open] summary::after { transform: rotate(225deg); }

.panel {
  position: absolute;
  z-index: 8;
  inset: calc(100% + 4px) 0 auto;
  display: grid;
  gap: 12px;
  padding: 12px;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 8px;
}

@media (max-width: 760px) {
  .tools { flex-direction: column; }
}
</style>