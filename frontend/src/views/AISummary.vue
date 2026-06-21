<template>
  <div class="page ai-page">
    <van-nav-bar
      title="AI 总结"
      left-arrow
      @click-left="$router.back()"
      fixed
      safe-area-inset-top
    />

    <div class="hero">
      <div class="hero-emoji">✨</div>
      <div class="hero-title">让 AI 帮你回顾这一段</div>
      <div class="hero-sub">基于你的 memo 自动生成主题、进展和建议</div>
    </div>

    <div class="period-bar">
      <van-button
        :type="period === 'week' ? 'primary' : 'default'"
        size="small"
        round
        @click="switchPeriod('week')"
      >本周</van-button>
      <van-button
        :type="period === 'month' ? 'primary' : 'default'"
        size="small"
        round
        @click="switchPeriod('month')"
      >本月</van-button>
      <van-button
        size="small"
        round
        plain
        :loading="loading"
        @click="generate(true)"
      >
        <van-icon name="replay" /> 重新生成
      </van-button>
    </div>

    <div v-if="loading" class="loading-box">
      <van-loading type="spinner" /> 正在分析你的 memo...
    </div>

    <div v-else-if="summary" class="summary-card">
      <div class="summary-meta">
        <span class="badge">{{ periodLabel }} · {{ summary.period_key }}</span>
        <span class="meta-text">基于 {{ summary.memo_count }} 条 memo · {{ summary.model }}</span>
      </div>
      <div class="markdown-body" v-html="renderedHTML"></div>
      <div class="footer-tip" v-if="fromCache">
        💾 这是上次生成的缓存，点"重新生成"可以再来一次。
      </div>
    </div>

    <van-empty v-else description="点上面的按钮生成第一份总结" />

    <div class="history-section" v-if="history.length">
      <div class="history-title">📚 历史总结</div>
      <van-cell
        v-for="h in history"
        :key="h.id"
        :title="(h.period === 'week' ? '周报 · ' : '月报 · ') + h.period_key"
        :label="formatDate(h.created_at) + ' · ' + h.memo_count + ' 条'"
        is-link
        @click="viewHistory(h)"
      />
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { marked } from 'marked'
import api from '../api'

const period = ref('week')
const loading = ref(false)
const summary = ref(null)
const fromCache = ref(false)
const history = ref([])

const periodLabel = computed(() => (period.value === 'week' ? '周报' : '月报'))
const renderedHTML = computed(() => (summary.value ? marked.parse(summary.value.content) : ''))

async function generate(refresh = false) {
  loading.value = true
  try {
    const res = await api.post('/ai/summary', { period: period.value, refresh })
    summary.value = res.summary
    fromCache.value = res.from_cache
    loadHistory()
  } finally {
    loading.value = false
  }
}

async function switchPeriod(p) {
  if (period.value === p) return
  period.value = p
  await generate(false)
}

async function loadHistory() {
  history.value = await api.get('/ai/summary')
}

function viewHistory(h) {
  summary.value = h
  period.value = h.period
  fromCache.value = true
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function formatDate(iso) {
  const d = new Date(iso)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

onMounted(async () => {
  await generate(false)
})
</script>

<style scoped>
.ai-page { padding-top: 46px; padding-bottom: 24px; }

.hero {
  text-align: center;
  background: linear-gradient(135deg, #6366f1 0%, #a78bfa 100%);
  color: #fff;
  margin: 12px;
  padding: 22px 16px;
  border-radius: 14px;
  box-shadow: 0 6px 16px rgba(99, 102, 241, 0.28);
}
.hero-emoji { font-size: 36px; }
.hero-title {
  font-size: 17px;
  font-weight: 600;
  margin-top: 4px;
}
.hero-sub {
  font-size: 12px;
  opacity: 0.85;
  margin-top: 4px;
}

.period-bar {
  display: flex;
  gap: 8px;
  margin: 0 12px 12px;
  align-items: center;
}

.loading-box {
  background: #fff;
  margin: 0 12px;
  padding: 30px 16px;
  border-radius: 12px;
  text-align: center;
  color: #6b7280;
  font-size: 13px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}

.summary-card {
  background: #fff;
  margin: 0 12px;
  padding: 16px;
  border-radius: 12px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.04);
}
.summary-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  margin-bottom: 10px;
  font-size: 12px;
}
.badge {
  background: #ecf5ff;
  color: #1989fa;
  padding: 3px 8px;
  border-radius: 10px;
  font-weight: 500;
}
.meta-text {
  color: #9ca3af;
}

.footer-tip {
  margin-top: 14px;
  padding-top: 10px;
  border-top: 1px dashed #e5e7eb;
  font-size: 12px;
  color: #9ca3af;
}

.history-section {
  margin: 16px 12px 0;
  background: #fff;
  border-radius: 12px;
  overflow: hidden;
}
.history-title {
  padding: 12px 14px 4px;
  font-size: 14px;
  font-weight: 600;
  color: #111827;
}
</style>
