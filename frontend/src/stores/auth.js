import { defineStore } from 'pinia'
import api from '../api'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: JSON.parse(localStorage.getItem('user') || 'null'),
    token: localStorage.getItem('token') || '',
  }),
  getters: {
    isLoggedIn: (s) => !!s.token,
  },
  actions: {
    async login(username, password) {
      const res = await api.post('/login', { username, password })
      this.setSession(res.token, res.user)
    },
    async register(username, password, nickname) {
      const res = await api.post('/register', { username, password, nickname })
      this.setSession(res.token, res.user)
    },
    async fetchMe() {
      const user = await api.get('/me')
      this.user = user
      localStorage.setItem('user', JSON.stringify(user))
    },
    setSession(token, user) {
      this.token = token
      this.user = user
      localStorage.setItem('token', token)
      localStorage.setItem('user', JSON.stringify(user))
    },
    logout() {
      this.token = ''
      this.user = null
      localStorage.removeItem('token')
      localStorage.removeItem('user')
    },
  },
})
