<template>
  <div class="page home-page">
    <van-sticky>
      <van-nav-bar title="学习日记" fixed safe-area-inset-top>
        <template #right>
          <van-icon name="user-o" size="20" @click="$router.push('/profile')" />
        </template>
      </van-nav-bar>
    </van-sticky>

    <div class="search-wrap">
      <van-search
        v-model="keyword"
        placeholder="搜索 memo / 标签 / 关键词"
        shape="round"
        background="transparent"
        @search="onSearch"
        @clear="onSearch"
      />
    </div>

    <div v-if="!keyword" class="stats-card">
      <div class="stats-item">
        <div class="stats-num">{{ stats.total }}</div>
        <div class="stats-label">总记录</div>
      </div>
      <div class="stats-divider"></div>
      <div class="stats-item">
        <div class="stats-num">{{ stats.today }}</div>
        <div class="stats-label">今日新增</div>
      </div>
      <div class="stats-divider"></div>
      <div class="stats-item ai-entry" @click="$router.push('/ai-summary')">
        <div class="stats-num">✨</div>
        <div class="stats-label">AI 总结</div>
      </div>
    </div>

    <div v-if="!keyword && hotTags.length" class="hot-tags">
      <span class="hot-tags-label">热门标签</span>
      <span
        v-for="t in hotTags"
        :key="t.name"
        class="tag-link"
        @click="$router.push('/tags/' + encodeURIComponent(t.name))"
      >#{{ t.name }} <span class="hot-tags-count">{{ t.count }}</span></span>
    </div>

    <van-tabs v-model:active="filterTab" sticky offset-top="46px" class="filter-tabs" @change="onFilterChange">
      <van-tab title="全部" name="all" />
      <van-tab title="收藏" name="favorite" />
      <van-tab title="待办" name="todo" />
    </van-tabs>

    <van-pull-refresh v-model="refreshing" @refresh="onRefresh">
      <van-list
        v-model:loading="loading"
        :finished="finished"
        finished-text="到底啦 ~"
        @load="loadMore"
      >
        <MemoCard
          v-for="m in memos"
          :key="m.id"
          :memo="m"
          @edit="onEdit"
          @delete="onDelete"
          @tagClick="onTag"
          @change="onCardChange"
        />
        <van-empty v-if="!loading && memos.length === 0" :description="emptyText" />
      </van-list>
    </van-pull-refresh>

    <div class="fab" @click="$router.push('/editor')">
      <van-icon name="edit" size="24" color="#fff" />
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { showToast } from 'vant'
import api from '../api'
import MemoCard from '../components/MemoCard.vue'

const router = useRouter()
const memos = ref([])
const stats = ref({ total: 0, today: 0, streak: 0 })
const hotTags = ref([])
const page = ref(1)
const loading = ref(false)
const finished = ref(false)
const refreshing = ref(false)
const keyword = ref('')
const filterTab = ref('all')

const emptyText = computed(() => {
  if (keyword.value) return '没找到匹配的 memo'
  if (filterTab.value === 'favorite') return '还没有收藏，点 ☆ 收藏喜欢的 memo'
  if (filterTab.value === 'todo') return '没有待办，写一条 - [ ] 试试'
  return '还没有记录，写下第一条吧'
})

async function fetchStats() {
  stats.value = await api.get('/stats')
}
async function fetchTags() {
  const list = await api.get('/tags')
  hotTags.value = list.slice(0, 6)
}

function buildParams() {
  const params = { page: page.value, size: 20 }
  if (keyword.value) params.q = keyword.value
  if (filterTab.value === 'favorite') params.favorite = 'true'
  if (filterTab.value === 'todo') params.has_todo = 'true'
  return params
}

async function loadMore() {
  loading.value = true
  try {
    const res = await api.get('/memos', { params: buildParams() })
    memos.value.push(...res.items)
    if (memos.value.length >= res.total) {
      finished.value = true
    } else {
      page.value++
    }
  } finally {
    loading.value = false
  }
}

function reset() {
  page.value = 1
  finished.value = false
  memos.value = []
}

async function onRefresh() {
  reset()
  await Promise.all([loadMore(), fetchStats(), fetchTags()])
  refreshing.value = false
}

function onSearch() {
  reset()
  loadMore()
}

function onFilterChange() {
  reset()
  loadMore()
}

function onEdit(memo) {
  router.push('/editor/' + memo.id)
}
async function onDelete(memo) {
  await api.delete('/memos/' + memo.id)
  memos.value = memos.value.filter((m) => m.id !== memo.id)
  showToast({ type: 'success', message: '已删除' })
  fetchStats()
  fetchTags()
}
function onTag(name) {
  router.push('/tags/' + encodeURIComponent(name))
}
function onCardChange(updated) {
  const idx = memos.value.findIndex((m) => m.id === updated.id)
  if (idx >= 0) memos.value[idx] = { ...memos.value[idx], ...updated }
  // 置顶变化后重新拉取，让顺序刷新
  if ('pinned' in updated) {
    reset()
    loadMore()
  }
}

onMounted(() => {
  fetchStats()
  fetchTags()
})
</script>

<style scoped>
.home-page { padding-top: 46px; padding-bottom: 80px; }

.search-wrap {
  background: #f5f5f7;
  padding-top: 4px;
}

.stats-card {
  display: flex;
  background: linear-gradient(135deg, #1989fa 0%, #4ea1ff 100%);
  color: #fff;
  border-radius: 12px;
  margin: 4px 12px 0;
  padding: 16px 0;
  box-shadow: 0 4px 12px rgba(25, 137, 250, 0.25);
}
.stats-item {
  flex: 1;
  text-align: center;
}
.ai-entry { cursor: pointer; }
.stats-num {
  font-size: 22px;
  font-weight: 600;
  line-height: 1;
}
.stats-label {
  font-size: 12px;
  opacity: 0.85;
  margin-top: 6px;
}
.stats-divider {
  width: 1px;
  background: rgba(255, 255, 255, 0.3);
}

.hot-tags {
  background: #fff;
  margin: 8px 12px;
  padding: 10px 14px;
  border-radius: 12px;
  font-size: 13px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  align-items: center;
}
.hot-tags-label {
  color: #6b7280;
  margin-right: 4px;
}
.hot-tags-count {
  color: #9ca3af;
  font-size: 11px;
}

.filter-tabs {
  margin-top: 4px;
}

.fab {
  position: fixed;
  right: calc(50% - 240px + 16px);
  bottom: 24px;
  width: 52px;
  height: 52px;
  border-radius: 26px;
  background: #1989fa;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 6px 16px rgba(25, 137, 250, 0.4);
  z-index: 100;
}
@media (max-width: 480px) {
  .fab { right: 16px; }
}
</style>
