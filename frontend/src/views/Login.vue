<template>
  <div class="page login-page">
    <div class="brand">
      <div class="brand-logo">📒</div>
      <div class="brand-title">学习日记</div>
      <div class="brand-sub">Study Notes · 记录每天的成长</div>
    </div>

    <van-tabs v-model:active="mode" animated swipeable>
      <van-tab title="登录" name="login" />
      <van-tab title="注册" name="register" />
    </van-tabs>

    <van-cell-group inset class="form">
      <van-field
        v-model="form.username"
        label="账号"
        placeholder="3-32 个字符"
        clearable
      />
      <van-field
        v-if="mode === 'register'"
        v-model="form.nickname"
        label="昵称"
        placeholder="选填，默认与账号相同"
      />
      <van-field
        v-model="form.password"
        type="password"
        label="密码"
        placeholder="至少 6 位"
      />
    </van-cell-group>

    <div class="actions">
      <van-button
        type="primary"
        block
        round
        :loading="loading"
        @click="submit"
      >{{ mode === 'login' ? '登录' : '注册并登录' }}</van-button>
    </div>

    <div class="hint">演示账号：alice / 123456</div>
  </div>
</template>

<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { showToast } from 'vant'
import { useAuthStore } from '../stores/auth'

const mode = ref('login')
const form = reactive({ username: '', password: '', nickname: '' })
const loading = ref(false)
const router = useRouter()
const auth = useAuthStore()

async function submit() {
  if (!form.username || !form.password) {
    showToast('请填写账号和密码')
    return
  }
  loading.value = true
  try {
    if (mode.value === 'login') {
      await auth.login(form.username, form.password)
    } else {
      await auth.register(form.username, form.password, form.nickname)
    }
    showToast({ type: 'success', message: '欢迎，' + auth.user.nickname })
    router.replace('/')
  } catch (e) {
    // 拦截器已经 toast 过
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  background: linear-gradient(180deg, #e8f3ff 0%, #f5f5f7 60%);
  min-height: 100vh;
  padding-top: 48px;
}
.brand {
  text-align: center;
  margin-bottom: 24px;
}
.brand-logo {
  font-size: 56px;
}
.brand-title {
  font-size: 22px;
  font-weight: 600;
  color: #111827;
  margin-top: 4px;
}
.brand-sub {
  font-size: 13px;
  color: #6b7280;
  margin-top: 4px;
}
.form { margin-top: 16px; }
.actions { padding: 24px 16px 8px; }
.hint {
  text-align: center;
  font-size: 12px;
  color: #9ca3af;
  margin-top: 8px;
}
</style>
