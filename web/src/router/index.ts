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
      ],
    },
  ],
})

export default router