<template>
  <div class="page profile-page">
    <van-nav-bar title="个人中心" left-arrow @click-left="$router.back()" fixed safe-area-inset-top />
    <div class="user-card">
      <div class="avatar">{{ avatarText }}</div>
      <div class="user-info">
        <div class="user-name">{{ user?.nickname || user?.username }}</div>
        <div class="user-sub">@{{ user?.username }}</div>
      </div>
    </div>

    <van-cell-group inset class="cell-group">
      <van-cell title="累计记录" :value="stats.total + ' 条'" icon="notes-o" />
      <van-cell title="今日新增" :value="stats.today + ' 条'" icon="clock-o" />
      <van-cell title="连续打卡" :value="stats.streak + ' 天'" icon="fire-o" />
      <van-cell title="加入时间" :value="joinedAt" icon="calendar-o" />
    </van-cell-group>

    <van-cell-group inset class="cell-group">
      <van-cell
        title="AI 周报 / 月报"
        label="智能分析你的 memo，生成主题、进展和建议"
        icon="bulb-o"
        is-link
        @click="$router.push('/ai-summary')"
      />
    </van-cell-group>

    <HeatmapCalendar :days="84" />

    <div class="all-tags" v-if="tags.length">
      <div class="all-tags-title">我的标签</div>
      <div class="all-tags-body">
        <span
          v-for="t in tags"
          :key="t.name"
          class="tag-link"
          @click="$router.push('/tags/' + encodeURIComponent(t.name))"
        >#{{ t.name }} <small>{{ t.count }}</small></span>
      </div>
    </div>

    <div class="logout-box">
      <van-button block round type="danger" plain @click="onLogout">退出登录</van-button>
    </div>
    <div class="footer">学习日记 · v1.0.0</div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { showConfirmDialog } from 'vant'
import api from '../api'
import { useAuthStore } from '../stores/auth'
import HeatmapCalendar from '../components/HeatmapCalendar.vue'

const auth = useAuthStore()
const router = useRouter()
const user = computed(() => auth.user)
const stats = ref({ total: 0, today: 0, streak: 0 })
const tags = ref([])

const avatarText = computed(() => (user.value?.nickname || user.value?.username || 'U').slice(0, 1).toUpperCase())
const joinedAt = computed(() => {
  if (!user.value?.created_at) return '-'
  const d = new Date(user.value.created_at)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
})

async function load() {
  stats.value = await api.get('/stats')
  tags.value = await api.get('/tags')
}

async function onLogout() {
  try {
    await showConfirmDialog({ title: '退出', message: '确定要退出登录吗？' })
    auth.logout()
    router.replace('/login')
  } catch {}
}

onMounted(load)
</script>

<style scoped>
.profile-page { padding-top: 46px; padding-bottom: 24px; }

.user-card {
  display: flex;
  align-items: center;
  background: linear-gradient(135deg, #1989fa 0%, #4ea1ff 100%);
  color: #fff;
  margin: 12px;
  padding: 18px;
  border-radius: 12px;
  box-shadow: 0 4px 12px rgba(25, 137, 250, 0.25);
}
.avatar {
  width: 56px;
  height: 56px;
  border-radius: 28px;
  background: rgba(255, 255, 255, 0.25);
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  font-weight: 600;
  margin-right: 14px;
}
.user-name { font-size: 17px; font-weight: 600; }
.user-sub { font-size: 12px; opacity: 0.85; margin-top: 2px; }

.cell-group { margin-top: 12px; }

.all-tags {
  background: #fff;
  margin: 12px;
  padding: 14px;
  border-radius: 12px;
}
.all-tags-title {
  font-size: 14px;
  font-weight: 600;
  color: #111827;
  margin-bottom: 8px;
}
.all-tags-body {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.all-tags-body small { color: #9ca3af; font-size: 11px; }

.logout-box { padding: 16px; }

.footer {
  text-align: center;
  font-size: 12px;
  color: #9ca3af;
  padding: 16px 0;
}
</style>
