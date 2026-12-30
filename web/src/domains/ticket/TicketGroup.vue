<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { fetchGroupMembers, ungroupTicket } from './ticket-api'

const props = defineProps<{ ticketId: string }>()
const members = ref<Awaited<ReturnType<typeof fetchGroupMembers>>>([])
const failed = ref('')

onMounted(async () => {
  try {
    members.value = await fetchGroupMembers(props.ticketId)
  } catch {
    failed.value = 'Data kelompok gagal dimuat.'
  }
})

async function leave() {
  try {
    await ungroupTicket(props.ticketId)
    members.value = []
    failed.value = ''
  } catch {
    failed.value = 'Gagal mengeluarkan dari kelompok.'
  }
}
</script>

<template>
  <p v-if="failed" class="rejected" role="alert">{{ failed }}</p>
  <section v-if="members.length" class="group">
    <strong>Kelompok aduan kembar ({{ members.length + 1 }} aduan)</strong>
    <p class="muted">
      Tanggapan dan status Diproses atau Selesai dari sini juga dikirim ke {{ members.length }} aduan
      berikut. Jangan tulis data pribadi satu pelapor.
    </p>
    <ul>
      <li v-for="m in members" :key="m.id">
        <RouterLink :to="`/cs/aduan/${m.id}`">{{ m.ticket_number }} · {{ m.title }}</RouterLink>
        <span v-if="m.reporter_name" class="muted"> ({{ m.reporter_name }})</span>
      </li>
    </ul>
    <button class="btn" type="button" @click="leave">Keluarkan aduan ini dari kelompok</button>
  </section>
</template>

<style scoped>
.group {
  margin: 16px 0;
  padding: 12px;
  border: 1px solid var(--line);
  border-radius: 8px;
}
</style>
