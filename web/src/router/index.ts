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
      meta: { title: 'Masuk' },
      component: () => import('../pages/LoginPage.vue'),
    },
    {
      path: '/cs',
      component: CsLayout,
      children: [
        {
          path: 'dashboard',
          name: 'cs-dashboard',
          meta: { title: 'Dashboard' },
          component: () => import('../pages/DashboardView.vue'),        },
        {
          path: 'products',
          name: 'cs-products',
          meta: { title: 'Produk' },
          component: () => import('../pages/ProductsView.vue'),        },
        {
          path: 'aduan',
          name: 'cs-aduan',
          meta: { title: 'Daftar aduan' },
          component: () => import('../pages/AduanPage.vue'),
        },
        {
          path: 'aduan/:id',
          name: 'cs-aduan-detail',
          meta: { title: 'Detail aduan' },
          component: () => import('../pages/AduanDetailPage.vue'),
        },
        {
          path: 'riwayat',
          name: 'cs-riwayat',
          meta: { title: 'Riwayat aduan' },
          component: () => import('../pages/RiwayatPage.vue'),
        },
        {
          path: 'notifikasi',
          name: 'cs-notifikasi',
          meta: { title: 'Notifikasi' },
          component: () => import('../pages/NotifikasiPage.vue'),
        },
        {
          path: 'profil',
          name: 'cs-profil',
          meta: { title: 'Profil' },
          component: () => import('../pages/ProfilPage.vue'),
        },
        {
          path: 'pengumuman',
          name: 'cs-pengumuman',
          meta: { title: 'Pengumuman' },
          component: () => import('../pages/PengumumanPage.vue'),
        },
        {
          path: 'pengumuman/setelan',
          name: 'cs-setelan-pengumuman',
          meta: { title: 'Setelan pengumuman' },
          component: () => import('../pages/SetelanPengumumanPage.vue'),
        },
      ],
    },
    {
      path: '/bantuan/:code',
      component: () => import('../components/BantuanLayout.vue'),
      children: [
        { path: '', redirect: (to) => `/bantuan/${String(to.params.code)}/daftar` },
        {
          path: 'buat',
          name: 'bantuan-buat',
          meta: { title: 'Buat aduan' },
          component: () => import('../pages/BantuanBuatPage.vue'),
        },
        {
          path: 'daftar',
          name: 'bantuan-daftar',
          meta: { title: 'Daftar aduan' },
          component: () => import('../pages/BantuanDaftarPage.vue'),
        },
        {
          path: 'riwayat',
          name: 'bantuan-riwayat',
          meta: { title: 'Riwayat aduan' },
          component: () => import('../pages/BantuanDaftarPage.vue'),
          props: { history: true },
        },
        {
          path: 'notifikasi',
          name: 'bantuan-notifikasi',
          meta: { title: 'Notifikasi' },
          component: () => import('../pages/BantuanNotifikasiPage.vue'),
        },
        {
          path: 'daftar/:id',
          name: 'bantuan-detail',
          meta: { title: 'Detail aduan' },
          component: () => import('../pages/BantuanDetailPage.vue'),
        },
      ],
    },

    {
      path: '/status/:product',
      name: 'status-publik',
      meta: { title: 'Status layanan' },
      component: () => import('../pages/StatusPublikPage.vue'),
    },

    
    // Alamat yang tidak cocok dengan rute mana pun. Harus paling bawah.
    {
      path: '/:pathMatch(.*)*',
      name: 'tidak-ditemukan',
      meta: { title: 'Halaman tidak ditemukan' },
      component: () => import('../pages/TidakDitemukanPage.vue'),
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