<template>
  <div class="memo-card" :class="{ 'is-pinned': memo.pinned }">
    <div class="memo-header">
      <div class="memo-meta">
        <van-icon v-if="memo.pinned" name="bookmark" class="pin-icon" />
        <span class="memo-time">{{ formatTime(memo.created_at) }}</span>
      </div>
      <div class="memo-actions">
        <van-icon
          v-if="editable"
          :name="memo.favorite ? 'star' : 'star-o'"
          class="memo-fav"
          :class="{ active: memo.favorite }"
          @click.stop="onToggleFavorite"
        />
        <van-icon
          v-if="editable"
          name="ellipsis"
          class="memo-more"
          @click.stop="sheetVisible = true"
        />
      </div>
    </div>
    <div class="markdown-body" v-html="rendered" @click="onContentClick"></div>
  </div>
  <van-action-sheet
    v-model:show="sheetVisible"
    :actions="actions"
    cancel-text="取消"
    close-on-click-action
    @select="onSelect"
  />
</template>

<script setup>
import { computed, ref } from 'vue'
import { marked } from 'marked'
import { showConfirmDialog, showToast } from 'vant'
import api from '../api'

const props = defineProps({
  memo: { type: Object, required: true },
  editable: { type: Boolean, default: true },
})
const emit = defineEmits(['edit', 'delete', 'tagClick', 'change'])

marked.setOptions({ breaks: true, gfm: true })

const sheetVisible = ref(false)
const actions = computed(() => [
  { name: props.memo.pinned ? '取消置顶' : '置顶' },
  { name: '编辑' },
  { name: '删除', color: '#ee0a24' },
])

// 渲染 markdown，并把 #标签、待办框、图片做特殊处理。
const rendered = computed(() => {
  let src = props.memo.content
  // 行首待办：marked 会把它当成普通列表，这里替换成 checkbox 标签，让点击交互更直观。
  src = src.replace(/^(\s*)([-*])\s\[([ xX])\]\s(.*)$/gm, (_m, sp, _b, mark, rest) => {
    const checked = mark === 'x' || mark === 'X'
    return `${sp}- <span class="todo-box ${checked ? 'done' : ''}" data-todo="1">${checked ? '☑' : '☐'}</span> ${checked ? '<s>' + rest + '</s>' : rest}`
  })
  // #标签 标识
  src = src.replace(/(^|\s)#([^\s#]{1,32})/g, '$1<span class="tag-link">#$2</span>')
  return marked.parse(src)
})

function formatTime(iso) {
  const d = new Date(iso)
  const now = new Date()
  const diff = (now - d) / 1000
  if (diff < 60) return '刚刚'
  if (diff < 3600) return Math.floor(diff / 60) + ' 分钟前'
  if (diff < 86400) return Math.floor(diff / 3600) + ' 小时前'
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  const hh = String(d.getHours()).padStart(2, '0')
  const mm = String(d.getMinutes()).padStart(2, '0')
  return `${d.getFullYear()}-${m}-${day} ${hh}:${mm}`
}

async function onSelect(item) {
  if (item.name === '编辑') {
    emit('edit', props.memo)
  } else if (item.name === '删除') {
    try {
      await showConfirmDialog({ title: '删除', message: '确定删除这条记录吗？' })
      emit('delete', props.memo)
    } catch {}
  } else if (item.name === '置顶' || item.name === '取消置顶') {
    const next = !props.memo.pinned
    await api.patch(`/memos/${props.memo.id}/pin`, { value: next })
    showToast({ type: 'success', message: next ? '已置顶' : '已取消置顶' })
    emit('change', { ...props.memo, pinned: next })
  }
}

async function onToggleFavorite() {
  const next = !props.memo.favorite
  await api.patch(`/memos/${props.memo.id}/favorite`, { value: next })
  showToast({ type: 'success', message: next ? '已收藏' : '已取消收藏' })
  emit('change', { ...props.memo, favorite: next })
}

function onContentClick(e) {
  const target = e.target
  if (target?.classList?.contains('tag-link')) {
    const text = target.textContent || ''
    if (text.startsWith('#')) {
      emit('tagClick', text.slice(1))
    }
  }
}
</script>

<style scoped>
.memo-card {
  background: #fff;
  border-radius: 12px;
  padding: 14px 16px 12px;
  margin: 10px 12px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.04);
  position: relative;
}
.memo-card.is-pinned {
  border-left: 3px solid #ff9f43;
  background: linear-gradient(180deg, #fffaf2 0%, #ffffff 30%);
}
.memo-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 6px;
}
.memo-meta {
  display: flex;
  align-items: center;
  gap: 4px;
}
.pin-icon { color: #ff9f43; font-size: 14px; }
.memo-time {
  font-size: 12px;
  color: #9ca3af;
}
.memo-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}
.memo-fav {
  font-size: 18px;
  color: #d1d5db;
  padding: 4px;
}
.memo-fav.active { color: #f7b500; }
.memo-more {
  color: #9ca3af;
  font-size: 18px;
  padding: 4px;
}
:deep(.markdown-body img) {
  max-width: 100%;
  border-radius: 8px;
  margin-top: 6px;
}
:deep(.todo-box) {
  display: inline-block;
  width: 18px;
  font-weight: 600;
  color: #1989fa;
}
:deep(.todo-box.done) { color: #07c160; }
</style>
