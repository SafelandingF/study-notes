import { createRouter, createWebHashHistory } from 'vue-router'
import Home from '../views/Home.vue'
import Login from '../views/Login.vue'
import Editor from '../views/Editor.vue'
import TagFilter from '../views/TagFilter.vue'
import Profile from '../views/Profile.vue'
import AISummary from '../views/AISummary.vue'
import { useAuthStore } from '../stores/auth'

const routes = [
  { path: '/', component: Home, meta: { requiresAuth: true } },
  { path: '/login', component: Login },
  { path: '/editor/:id?', component: Editor, meta: { requiresAuth: true } },
  { path: '/tags/:name', component: TagFilter, meta: { requiresAuth: true } },
  { path: '/profile', component: Profile, meta: { requiresAuth: true } },
  { path: '/ai-summary', component: AISummary, meta: { requiresAuth: true } },
]

const router = createRouter({
  history: createWebHashHistory(),
  routes,
})

router.beforeEach((to, _from, next) => {
  const auth = useAuthStore()
  if (to.meta.requiresAuth && !auth.isLoggedIn) {
    next('/login')
  } else if (to.path === '/login' && auth.isLoggedIn) {
    next('/')
  } else {
    next()
  }
})

export default router
