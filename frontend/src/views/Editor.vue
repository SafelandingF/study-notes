<template>
  <div class="page editor-page">
    <van-nav-bar
      :title="isEdit ? '编辑' : '写日记'"
      left-text="取消"
      :right-text="loading ? '保存中…' : '保存'"
      @click-left="$router.back()"
      @click-right="submit"
      fixed
      safe-area-inset-top
    />
    <div class="editor-body">
      <van-field
        v-model="content"
        ref="fieldRef"
        type="textarea"
        rows="10"
        autosize
        autofocus
        maxlength="5000"
        show-word-limit
        placeholder="此刻在想什么... 用 #标签 分类、`- [ ]` 写待办、点 📷 插图"
        class="editor-textarea"
      />

      <div class="toolbar">
        <span class="tool-btn" @click="insertText('- [ ] ')">
          <van-icon name="passed" /> 待办
        </span>
        <span class="tool-btn" @click="insertText('# ')">
          <van-icon name="label-o" /> 标签
        </span>
        <span class="tool-btn" @click="insertText('**粗体**')">
          <van-icon name="font" /> 粗体
        </span>
        <span class="tool-btn" @click="insertText('> ')">
          <van-icon name="comment-o" /> 引用
        </span>
        <van-uploader
          :after-read="onUpload"
          :max-size="10 * 1024 * 1024"
          @oversize="onOversize"
          accept="image/*"
        >
          <span class="tool-btn primary">
            <van-icon name="photo-o" /> 图片
          </span>
        </van-uploader>
      </div>

      <div v-if="uploadedImages.length" class="img-preview">
        <div v-for="img in uploadedImages" :key="img.id" class="img-thumb">
          <img :src="img.url" />
          <van-icon name="cross" class="img-del" @click="removeImage(img)" />
        </div>
      </div>

      <div class="hint">
        💡 支持 Markdown：**粗体**、*斜体*、`代码`、&gt; 引用、- 列表、- [ ] 待办
      </div>
      <div v-if="parsedTags.length" class="parsed-tags">
        识别到的标签：
        <span v-for="t in parsedTags" :key="t" class="tag-link">#{{ t }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, nextTick, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { showToast } from 'vant'
import api from '../api'

const route = useRoute()
const router = useRouter()
const id = route.params.id
const isEdit = !!id
const content = ref('')
const loading = ref(false)
const fieldRef = ref(null)
const uploadedImages = ref([]) // {id, url, filename}

const parsedTags = computed(() => {
  const matches = content.value.match(/#([^\s#]{1,32})/g) || []
  return [...new Set(matches.map((m) => m.slice(1)))]
})

onMounted(async () => {
  if (isEdit) {
    const memo = await api.get('/memos/' + id)
    content.value = memo.content
    uploadedImages.value = (memo.attachments || []).map((a) => ({
      id: a.id,
      url: a.url,
      filename: a.filename,
    }))
  }
})

function getTextarea() {
  return fieldRef.value?.$el?.querySelector('textarea')
}

async function insertText(text) {
  const ta = getTextarea()
  if (!ta) {
    content.value += text
    return
  }
  const start = ta.selectionStart
  const end = ta.selectionEnd
  const before = content.value.slice(0, start)
  const after = content.value.slice(end)
  // 待办、引用最好在新行开头
  const needBreak = (text === '- [ ] ' || text === '> ') && before && !before.endsWith('\n')
  const insert = needBreak ? '\n' + text : text
  content.value = before + insert + after
  await nextTick()
  ta.focus()
  const pos = start + insert.length
  ta.setSelectionRange(pos, pos)
}

async function onUpload(file) {
  const fd = new FormData()
  fd.append('file', file.file)
  try {
    const res = await api.post('/upload', fd, {
      headers: { 'Content-Type': 'multipart/form-data' },
    })
    uploadedImages.value.push({ id: res.id, url: res.url, filename: res.filename })
    // 把图片插入到光标位置
    insertText(`\n![${res.filename}](${res.url})\n`)
    showToast({ type: 'success', message: '已上传' })
  } catch (e) {
    // 拦截器已 toast
  }
}

function onOversize() {
  showToast('图片不能超过 10MB')
}

function removeImage(img) {
  uploadedImages.value = uploadedImages.value.filter((x) => x.id !== img.id)
  // 同时把内容中的对应 markdown 移除
  const re = new RegExp(`\\!\\[[^\\]]*\\]\\(${img.url.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}\\)\\n?`, 'g')
  content.value = content.value.replace(re, '')
}

async function submit() {
  if (!content.value.trim()) {
    showToast('内容不能为空')
    return
  }
  loading.value = true
  try {
    const payload = {
      content: content.value,
      attachment_ids: uploadedImages.value.map((i) => i.id),
    }
    if (isEdit) {
      await api.put('/memos/' + id, payload)
    } else {
      await api.post('/memos', payload)
    }
    showToast({ type: 'success', message: '已保存' })
    router.back()
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.editor-page { padding-top: 46px; }
.editor-body { padding: 12px; }
.editor-textarea {
  border-radius: 12px;
  background: #fff;
  font-size: 15px;
  line-height: 1.7;
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 10px 2px 4px;
}
.tool-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  background: #fff;
  border: 1px solid #e5e7eb;
  color: #374151;
  font-size: 13px;
  padding: 6px 10px;
  border-radius: 16px;
  cursor: pointer;
}
.tool-btn.primary {
  background: #ecf5ff;
  border-color: #c7d2fe;
  color: #1989fa;
}

.img-preview {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 10px;
}
.img-thumb {
  position: relative;
  width: 80px;
  height: 80px;
  border-radius: 8px;
  overflow: hidden;
  background: #f3f4f6;
}
.img-thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.img-del {
  position: absolute;
  top: 2px;
  right: 2px;
  background: rgba(0, 0, 0, 0.5);
  color: #fff;
  border-radius: 50%;
  font-size: 14px;
  padding: 2px;
}

.hint {
  font-size: 12px;
  color: #9ca3af;
  padding: 8px 4px 0;
}
.parsed-tags {
  background: #fff;
  border-radius: 8px;
  padding: 10px 12px;
  margin-top: 12px;
  font-size: 13px;
  color: #6b7280;
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  align-items: center;
}
</style>
