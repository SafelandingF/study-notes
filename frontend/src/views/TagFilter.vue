<template>
  <div class="page tag-page">
    <van-nav-bar
      :title="'#' + tagName"
      left-arrow
      @click-left="$router.back()"
      fixed
      safe-area-inset-top
    />
    <div class="summary">
      <span>共 <b>{{ memos.length }}</b> 条相关记录</span>
    </div>
    <MemoCard
      v-for="m in memos"
      :key="m.id"
      :memo="m"
      @edit="onEdit"
      @delete="onDelete"
      @tagClick="onTag"
    />
    <van-empty v-if="!loading && memos.length === 0" description="该标签下暂无记录" />
  </div>
</template>

<script setup>
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { showToast } from 'vant'
import api from '../api'
import MemoCard from '../components/MemoCard.vue'

const route = useRoute()
const router = useRouter()
const tagName = ref(decodeURIComponent(route.params.name))
const memos = ref([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const res = await api.get('/memos', { params: { tag: tagName.value, page: 1, size: 100 } })
    memos.value = res.items
  } finally {
    loading.value = false
  }
}

watch(() => route.params.name, (n) => {
  if (n) {
    tagName.value = decodeURIComponent(n)
    load()
  }
})

function onEdit(memo) { router.push('/editor/' + memo.id) }
async function onDelete(memo) {
  await api.delete('/memos/' + memo.id)
  memos.value = memos.value.filter((m) => m.id !== memo.id)
  showToast({ type: 'success', message: '已删除' })
}
function onTag(name) {
  if (name !== tagName.value) router.push('/tags/' + encodeURIComponent(name))
}

onMounted(load)
</script>

<style scoped>
.tag-page { padding-top: 46px; padding-bottom: 24px; }
.summary {
  background: #fff;
  margin: 12px;
  padding: 12px 14px;
  border-radius: 10px;
  font-size: 13px;
  color: #6b7280;
}
.summary b { color: #1989fa; font-size: 16px; margin: 0 2px; }
</style>
