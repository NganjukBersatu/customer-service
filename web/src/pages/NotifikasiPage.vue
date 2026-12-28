<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import { formatDateTime } from '../foundation/format-date'
import { PRIORITY_META } from '../domains/ticket/ticket-api'
import PushButton from '../domains/notification/PushButton.vue'
import {
  fetchNotifications,
  markAllRead,
  markRead,
  type Notification,
} from '../domains/notification/notification-api'
import { notificationTitle } from '../domains/notification/notification-text'
import { refreshUnread, unreadCount } from '../domains/notification/unread'

const router = useRouter()
const items = ref<Notification[]>([])
const next = ref('')
const loading = ref(true)
const failed = ref(false)

async function load(after = '') {
  failed.value = false
  try {
    const data = await fetchNotifications(after)
    items.value = after ? [...items.value, ...data.items] : data.items
    next.value = data.next_cursor
    unreadCount.value = data.unread
  } catch {
    failed.value = true
  }
  loading.value = false
}

async function open(n: Notification) {
  if (!n.is_read) {
    await markRead(n.id).catch(() => {})
    refreshUnread()
  }
  router.push(`/cs/aduan/${n.ticket_id}`)
}

async function readAll() {
  try {
    await markAllRead()
    await load()
  } catch {
    failed.value = true
  }
}

function priorityLabel(value: string) {
  return PRIORITY_META[value as keyof typeof PRIORITY_META]?.label ?? value
}

watch(unreadCount, (now, before) => {
  if (now > before) load()
})
onMounted(() => load())
</script>

<template>
  <div class="head">
    <h1>Notifikasi</h1>
    <button class="btn" type="button" :disabled="!unreadCount" @click="readAll">
      <AppIcon name="check-check" />Tandai semua dibaca
    </button>
  </div>
  <PushButton />

  <p v-if="failed" class="rejected" role="alert">Notifikasi tidak dapat dimuat atau disimpan.</p>
  <p v-if="loading" role="status">Memuat notifikasi…</p>
  <p v-else-if="!items.length && !failed" role="status">Belum ada notifikasi.</p>

    <ul v-if="items.length">
    <li v-for="n in items" :key="n.id">
      <button
        type="button"
        :class="{ unread: !n.is_read, reopened: n.kind === 'reopened' }"
        @click="open(n)"
      >
        <AppIcon :name="n.is_read ? 'mail-open' : 'mail'" />
        <span>
          <b>{{ notificationTitle(n.kind) }}</b>
          <span>{{ n.title }}</span>
          <small>
            Prioritas {{ priorityLabel(n.priority) }}, {{ n.ticket_number }}, {{ n.product_name }},
            {{ formatDateTime(n.created_at) }}
          </small>
          <span v-if="!n.is_read" class="tag">● Belum dibaca</span>
        </span>
      </button>
    </li>
  </ul>
  <button v-if="next" class="btn" type="button" @click="load(next)">Muat lebih banyak</button>
</template>

<style scoped>
.head {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
}
ul {
  list-style: none;
  padding: 0;
  margin: 20px 0;
  background: var(--surface);
  border: 1px solid var(--line);
  border-radius: 8px;
  overflow: hidden;
}
li + li {
  border-top: 1px solid var(--line);
}
li button {
  display: flex;
  gap: 12px;
  width: 100%;
  padding: 16px;
  border: 0;
  border-left: 3px solid transparent;
  background: transparent;
  color: var(--text);
  font: inherit;
  text-align: left;
  cursor: pointer;
}
li button.unread {
  background: var(--selected);
  border-left-color: var(--action);
}
li button.reopened b {
  color: var(--action);
}
li span {
  display: grid;
  gap: 4px;
  justify-items: start;
}
small {
  color: var(--muted);
}
.tag {
  border: 1px solid var(--action);
  border-radius: 4px;
  padding: 2px 8px;
  color: var(--action);
  background: var(--surface);
  font-size: 12px;
}
</style>
