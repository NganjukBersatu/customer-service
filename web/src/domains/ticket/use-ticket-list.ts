import { computed, onMounted, ref, watch } from 'vue'
import { fetchProducts, fetchTickets, type Ticket } from './ticket-api'
import { useRoute } from 'vue-router'
import { unreadCount } from '../notification/unread'

export function useTicketList(history = false) {
  const rows = ref<Ticket[]>([])
  const products = ref<string[]>([])
  const state = ref<'loading' | 'ok' | 'failed'>('loading')
  const query = ref('')
  const status = ref(String(useRoute().query.status ?? ''))
  const attention = ref(!history && !status.value)
  const product = ref('')
  const cursors = ref([''])
  const nextCursor = ref('')
  const total = ref(0)
  let latest = 0

  async function load() {
    const current = ++latest
    try {
      const [list, names] = await Promise.all([
        fetchTickets({
          history: history ? 'true' : '',
          search: query.value.trim(),
          status: status.value,
          attention: attention.value ? 'true' : '',
          product: product.value,
          after: cursors.value.at(-1) ?? '',
        }),
        fetchProducts(),
      ])
      if (current !== latest) return
      rows.value = list.items
      nextCursor.value = list.next_cursor
      total.value = list.total
      products.value = names
      state.value = 'ok'
    } catch {
      if (current === latest) state.value = 'failed'
    }
  }

  function next() {
    cursors.value.push(nextCursor.value)
    load()
  }

  function previous() {
    cursors.value.pop()
    load()
  }

  const page = computed(() => cursors.value.length - 1)
  const hasNext = computed(() => nextCursor.value !== '')
    const filtering = computed(() => !!(attention.value || query.value || status.value || product.value))

    watch([attention, query, status, product], () => {
    cursors.value = ['']
    load()
  })
  onMounted(load)

    // ada notifikasi baru: muat ulang daftar
  watch(unreadCount, (now, before) => {
    if (now > before) load()
  })

  return { total, attention, rows, products, state, query, status, product, page, hasNext, filtering, load, next, previous }
}