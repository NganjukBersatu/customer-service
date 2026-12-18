import { createRouter, createWebHistory } from 'vue-router'
import CsLayout from '../components/CsLayout.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', redirect: '/cs/dashboard' },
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
          path: 'aduan/:id',
          name: 'cs-aduan-detail',
          component: () => import('../pages/AduanDetailPage.vue'),
        },
        { path: 'riwayat', name: 'cs-riwayat', component: () => import('../pages/RiwayatPage.vue') },
        { path: 'notifikasi', name: 'cs-notifikasi', component: () => import('../pages/NotifikasiPage.vue') },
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
  ],
})

export default router