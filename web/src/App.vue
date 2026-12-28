<script setup lang="ts">
import { watch } from 'vue'
import { RouterView, useRoute } from 'vue-router'
import { helpUnread } from './domains/bantuan/bantuan-unread'
import { unreadCount } from './domains/notification/unread'

const route = useRoute()

// 'post' membuat judul ini ditulis paling akhir, setelah judul dari CsLayout.
watch(
  [() => route.meta.title, () => route.path, unreadCount, helpUnread],
  () => {
    const title = route.meta.title
    if (!title) return
    let count = 0
    if (route.path.startsWith('/cs')) count = unreadCount.value
    if (route.path.startsWith('/bantuan/')) count = helpUnread.value
    document.title = `${count ? `(${count}) ` : ''}${title}, Customer Service`
  },
  { flush: 'post' },
)
</script>

<template>
  <RouterView />
</template>