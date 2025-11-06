import { createRouter, createWebHistory } from 'vue-router'
import { TokenDataStore } from '@/store/tokenData'
import { UserDataStore } from '@/store/userData'

const routes = [
  {
    path: '/',
    name: 'Home',
    component: () => import('@/views/Home.vue')
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('@/views/Dashboard.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue')
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/Register.vue')
  },
  {
    path: '/profile',
    name: 'Profile',
    component: () => import('@/views/Profile.vue'),
    meta: { requiresAuth: true }
  },
  {
    path: '/about',
    name: 'About',
    component: () => import('@/views/About.vue')
  },
  {
    path: '/contact',
    name: 'Contact',
    component: () => import('@/views/Contact.vue')
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const tokenState = TokenDataStore()
  const userState = UserDataStore()

  const token = tokenState.getToken

  if (!token && to.meta.requiresAuth) {
    next({ name: 'Login', query: { redirect: to.fullPath } })
  } else {
    next()
  }

})

export default router