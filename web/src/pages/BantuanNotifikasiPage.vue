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
    <div class="bn-bar bn-notif-bar">
      <h1>{{ T.notifTitle }}</h1>
      <button class="btn bn-readall" type="button" :disabled="!helpUnread" @click="readAll">
        <AppIcon name="check-check" />
        <span>{{ T.notifReadAll }}</span>
      </button>
    </div>

    <div class="bn-push">
      <BantuanPushButton />
    </div>

    <p v-if="failed" class="err" role="alert">{{ T.notifFailed }}</p>
    <p v-if="loading" class="muted" role="status">{{ T.notifLoading }}</p>
    <p v-else-if="!items.length && !failed" class="muted" role="status">{{ T.notifEmpty }}</p>

    <ul v-if="items.length" class="bn-notif">
      <li v-for="n in items" :key="n.id">
        <button type="button" :class="{ unread: !n.is_read }" @click="open(n)">
          <AppIcon :name="n.is_read ? 'mail-open' : 'mail'" />
          <span>
            <b>{{ labels[n.kind] }}</b>
            <span class="bn-notif-title">{{ n.ticket_title }}</span>
            <small>{{ n.ticket_number }}, {{ formatDateTime(n.created_at) }}</small>
            <span v-if="!n.is_read" class="tag">● {{ T.notifUnread }}</span>
          </span>
        </button>
      </li>
    </ul>
    <button v-if="next" class="btn" type="button" @click="load(next)">{{ T.notifMore }}</button>
  </div>
</template>

<style scoped>

.bn-notif-title {
  overflow-wrap: anywhere;
}

.bn-notif-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.bn-notif-bar h1 {
  margin: 0;
  min-width: 0;
}

.bn-push {
  margin-bottom: 16px;
}

/* Dua tombol memakai gaya outline biru yang sama seperti panel CS */
.bn-notif-bar .bn-readall,
.bn-push :deep(button),
.bn-push :deep(.btn) {
  display: inline-flex !important;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 40px;
  padding: 0 16px !important;
  border: 1px solid #2f5f9e !important;
  border-radius: 8px !important;
  background: #fff !important;
  color: #2f5f9e !important;
  font-size: 14px !important;
  font-weight: 600 !important;
  line-height: 1.2;
  white-space: nowrap;
  cursor: pointer;
}

.bn-notif-bar .bn-readall {
  flex: 0 0 auto;
}

.bn-notif-bar .bn-readall:hover:not(:disabled),
.bn-push :deep(button:hover),
.bn-push :deep(.btn:hover) {
  background: #eef4fb !important;
}

.bn-notif-bar .bn-readall:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* HP kecil: teks "Tandai semua dibaca" disingkat agar judul tidak terdesak */
@media (max-width: 380px) {
  .bn-notif-bar .bn-readall {
    padding: 0 10px !important;
    font-size: 13px !important;
  }
}
</style>