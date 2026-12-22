<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'

const props = defineProps<{ file: File }>()
const url = ref('')

watch(
  () => props.file,
  (file) => {
    URL.revokeObjectURL(url.value)
    url.value = URL.createObjectURL(file)
  },
  { immediate: true },
)

onBeforeUnmount(() => URL.revokeObjectURL(url.value))
</script>

<template>
  <a :href="url" target="_blank" rel="noopener" :aria-label="`Buka ${file.name}`">
    <img :src="url" :alt="`Pratinjau ${file.name}`" />
  </a>
</template>

<style scoped>
a {
  display: block;
  flex-shrink: 0;
  line-height: 0;
}

img {
  width: 96px;
  height: 72px;
  object-fit: cover;
  border: 1px solid var(--line);
  border-radius: 6px;
}
</style>