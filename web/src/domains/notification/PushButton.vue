<script setup lang="ts">
import { onMounted, ref } from 'vue'

const supported = 'serviceWorker' in navigator && 'PushManager' in window
const active = ref(false)
const message = ref('')

async function enable() {
  message.value = ''
  try {
    if ((await Notification.requestPermission()) !== 'granted') {
      message.value = 'Izin notifikasi ditolak. Ubah di pengaturan situs pada browser.'
      return
    }
    await navigator.serviceWorker.register('/sw.js')
    const registration = await navigator.serviceWorker.ready
    const keyResponse = await fetch('/v1/push/key')
    if (!keyResponse.ok) throw new Error('key')
    const { public_key } = await keyResponse.json()
    const subscription = await registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: public_key,
    })
    const { endpoint, keys } = subscription.toJSON()
    const response = await fetch('/v1/push/subscriptions', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ endpoint, p256dh: keys?.p256dh, auth: keys?.auth }),
    })
    if (!response.ok) throw new Error('save')
    active.value = true
  } catch (error) {
    console.error(error)
    message.value = 'Notifikasi perangkat gagal diaktifkan.'
  }
}

onMounted(() => {
  if (supported && Notification.permission === 'granted') enable()
})
</script>

<template>
  <p v-if="!supported" class="muted">Browser ini tidak mendukung notifikasi perangkat.</p>
  <p v-else-if="active" class="muted">Notifikasi perangkat aktif.</p>
  <button v-else class="btn" type="button" @click="enable">Aktifkan notifikasi perangkat</button>
  <p v-if="message" class="rejected" role="alert">{{ message }}</p>
</template>