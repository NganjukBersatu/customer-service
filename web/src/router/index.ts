import { createRouter, createWebHistory } from 'vue-router'
import CsLayout from '../components/CsLayout.vue'
import { useAuthStore } from '../domains/auth/auth-store'
import { setUnauthorizedHandler } from '../lib/api'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', redirect: '/cs/dashboard' },
    {
      path: '/login',
      name: 'login',
      component: () => import('../pages/LoginPage.vue'),
    },
    {
      path: '/cs',
      component: CsLayout,
      children: [
        {
          path: 'dashboard',
          name: 'cs-dashboard',
          component: () => import('../views/DashboardView.vue'),
        },
        {
          path: 'products',
          name: 'cs-products',
          component: () => import('../views/ProductsView.vue'),
        },
        {
          path: 'aduan',
          name: 'cs-aduan',
          component: () => import('../pages/AduanPage.vue'),
        },
        {
          path: 'aduan/:id',
          name: 'cs-aduan-detail',
          component: () => import('../pages/AduanDetailPage.vue'),
        },
        {
          path: 'riwayat',
          name: 'cs-riwayat',
          component: () => import('../pages/RiwayatPage.vue'),
        },
        {
          path: 'notifikasi',
          name: 'cs-notifikasi',
          component: () => import('../pages/NotifikasiPage.vue'),
        },
        {
          path: 'profil',
          name: 'cs-profil',
          component: () => import('../pages/ProfilPage.vue'),
        },
        {
          path: 'pengumuman',
          name: 'cs-pengumuman',
          component: () => import('../pages/PengumumanPage.vue'),
        },
      ],
    },
    {
      path: '/bantuan/:code',
      component: () => import('../components/BantuanLayout.vue'),
      children: [
        { path: '', redirect: (to) => `/bantuan/${String(to.params.code)}/buat` },
        {
          path: 'buat',
          name: 'bantuan-buat',
          component: () => import('../pages/BantuanBuatPage.vue'),
        },
        {
          path: 'daftar',
          name: 'bantuan-daftar',
          component: () => import('../pages/BantuanDaftarPage.vue'),
        },
        {
          path: 'riwayat',
          name: 'bantuan-riwayat',
          component: () => import('../pages/BantuanDaftarPage.vue'),
          props: { history: true },
        },
        {
          path: 'notifikasi',
          name: 'bantuan-notifikasi',
          component: () => import('../pages/BantuanNotifikasiPage.vue'),
        },
        {
          path: 'daftar/:id',
          name: 'bantuan-detail',
          component: () => import('../pages/BantuanDetailPage.vue'),
        },
      ],
    },

    {
     path: '/status/:product',
     name: 'status-publik',
     component: () => import('../pages/StatusPublikPage.vue'),
    },
  ],
})

// Semua halaman panel (/cs) wajib login; halaman Bantuan klien tetap terbuka.
router.beforeEach(async (to) => {
  const auth = useAuthStore()
  await auth.restore()

  if (to.path.startsWith('/cs') && !auth.user) {
    return { name: 'login', query: { next: to.fullPath } }
  }
  if (to.name === 'login' && auth.user) {
    return '/cs/dashboard'
  }
})

// Sesi habis atau dicabut saat panel sedang dipakai: kembali ke halaman login.
setUnauthorizedHandler(() => {
  useAuthStore().clear()
  const current = router.currentRoute.value
  if (current.path.startsWith('/cs')) {
    void router.replace({ name: 'login', query: { next: current.fullPath } })
  }
})

export default router
