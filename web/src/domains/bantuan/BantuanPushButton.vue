<script setup lang="ts">
import { inject, onMounted, ref } from 'vue'
import { helpProductKey } from './bantuan-api'

const product = inject(helpProductKey)!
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
    const response = await fetch(
      `/v1/help/${encodeURIComponent(product.value.code)}/push/subscriptions`,
      {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ endpoint, p256dh: keys?.p256dh, auth: keys?.auth }),
      },
    )
    if (!response.ok) throw new Error('save')
    active.value = true
  } catch (error) {
    console.error(error)
    message.value = 'Notifikasi perangkat gagal diaktifkan.'
  }
}

onMounted(() => {
  if (supported && Notification.permission === 'granted') void enable()
})
</script>

<template>
  <div class="bn-push-wrap">
    <p v-if="!supported" class="bn-push-note">Browser ini tidak mendukung notifikasi perangkat.</p>
    <p v-else-if="active" class="bn-push-note">Notifikasi perangkat aktif.</p>
    <button v-else class="bn-push-btn" type="button" @click="enable">
      Aktifkan notifikasi perangkat
    </button>
    <p v-if="message" class="bn-push-err" role="alert">{{ message }}</p>
  </div>
</template>

<style scoped>
.bn-push-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 40px;
  padding: 0 16px;
  border: 1px solid #2f5f9e;
  border-radius: 8px;
  background: #fff;
  color: #2f5f9e;
  font: inherit;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.2;
  white-space: nowrap;
  cursor: pointer;
}

.bn-push-btn:hover {
  background: #eef4fb;
}

.bn-push-note {
  margin: 0;
  font-size: 14px;
  color: #475569;
}

.bn-push-err {
  margin: 8px 0 0;
  font-size: 13px;
  color: #c0392b;
}
</style>