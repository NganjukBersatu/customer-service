<script setup lang="ts">
import { inject, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import { formatDateTime } from '../foundation/format-date'
import {
  fetchHelpNotifications,
  helpProductKey,
  markAllHelpNotificationsRead,
  markHelpNotificationRead,
  type HelpNotification,
} from '../domains/bantuan/bantuan-api'
import { helpUnread, refreshHelpUnread } from '../domains/bantuan/bantuan-unread'
import { BANTUAN_TEXT as T } from '../domains/bantuan/bantuan-text'
import BantuanPushButton from '../domains/bantuan/BantuanPushButton.vue'

const product = inject(helpProductKey)!
const router = useRouter()

const items = ref<HelpNotification[]>([])
const next = ref('')
const loading = ref(true)
const failed = ref(false)

const labels: Record<string, string> = {
  reply: T.notifReply,
  resolved: T.notifResolved,
  rejected: T.notifRejected,
  closed: T.notifClosed,
}

async function load(after = '') {
  failed.value = false
  try {
    const data = await fetchHelpNotifications(product.value.code, after)
    items.value = after ? [...items.value, ...data.items] : data.items
    next.value = data.next_cursor
    helpUnread.value = data.unread
  } catch {
    failed.value = true
  }
  loading.value = false
}

async function open(n: HelpNotification) {
  if (!n.is_read) {
    await markHelpNotificationRead(product.value.code, n.id).catch(() => {})
    void refreshHelpUnread(product.value.code)
  }
  router.push({ name: 'bantuan-detail', params: { code: product.value.code, id: n.ticket_id } })
}

async function readAll() {
  try {
    await markAllHelpNotificationsRead(product.value.code)
    await load()
  } catch {
    failed.value = true
  }
}

// Ada notifikasi baru (angka dari layout naik): muat ulang daftar.
watch(helpUnread, (now, before) => {
  if (now > before) void load()
})
onMounted(() => load())
</script>

<template>
  <div>
    <div class="bn-bar">
      <h1>{{ T.notifTitle }}</h1>
      <button class="btn" type="button" :disabled="!helpUnread" @click="readAll">
        <AppIcon name="check-check" />{{ T.notifReadAll }}
      </button>
    </div>

    <BantuanPushButton />

    <p v-if="failed" class="err" role="alert">{{ T.notifFailed }}</p>
    <p v-if="loading" class="muted" role="status">{{ T.notifLoading }}</p>
    <p v-else-if="!items.length && !failed" class="muted" role="status">{{ T.notifEmpty }}</p>

    <ul v-if="items.length" class="bn-notif">
      <li v-for="n in items" :key="n.id">
        <button type="button" :class="{ unread: !n.is_read }" @click="open(n)">
          <AppIcon :name="n.is_read ? 'mail-open' : 'mail'" />
          <span>
            <b>{{ labels[n.kind] }}</b>
            <small>{{ n.ticket_number }}, {{ formatDateTime(n.created_at) }}</small>
            <span v-if="!n.is_read" class="tag">● {{ T.notifUnread }}</span>
          </span>
        </button>
      </li>
    </ul>
    <button v-if="next" class="btn" type="button" @click="load(next)">{{ T.notifMore }}</button>
  </div>
</template>