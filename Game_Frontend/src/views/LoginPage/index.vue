<template>
  <div class="login-page">
    <div class="login-card">
      <h1 class="logo">枭塔外贸远征</h1>
      <el-tabs v-model="activeTab">
        <el-tab-pane label="登录" name="login">
          <el-form @submit.prevent="handleLogin">
            <el-form-item><el-input v-model="loginForm.username" placeholder="用户名" /></el-form-item>
            <el-form-item><el-input v-model="loginForm.password" type="password" placeholder="密码" /></el-form-item>
            <el-form-item><el-button type="primary" @click="handleLogin" style="width:100%">登录</el-button></el-form-item>
          </el-form>
        </el-tab-pane>
        <el-tab-pane label="注册" name="register">
          <el-form @submit.prevent="handleRegister">
            <el-form-item><el-input v-model="regForm.username" placeholder="自定义账号" /></el-form-item>
            <el-form-item><el-input v-model="regForm.password" type="password" placeholder="密码" /></el-form-item>
            <el-form-item><el-button type="success" @click="handleRegister" style="width:100%">注册</el-button></el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/store/user'
import { useCommonStore } from '@/store/common'

const router = useRouter()
const user = useUserStore()
const common = useCommonStore()
const activeTab = ref('login')

const loginForm = reactive({ username: '', password: '' })
const regForm = reactive({ username: '', password: '' })

async function handleLogin() {
  if (!loginForm.username || !loginForm.password) {
    ElMessage.warning('请输入完整登录信息')
    return
  }
  try {
    common.showLoading()
    await user.login(loginForm.username, loginForm.password)
    ElMessage.success('登录成功')
    router.push('/game-hall')
  } catch (e: any) {
    console.error('[LoginPage] 登录失败:', e)
    ElMessage.error(e.message || '登录失败，请检查账号密码')
  } finally {
    common.hideLoading()
  }
}

async function handleRegister() {
  if (!regForm.username || !regForm.password) {
    ElMessage.warning('请输入完整注册信息')
    return
  }
  if (regForm.password.length < 6) {
    ElMessage.warning('密码至少6位')
    return
  }
  try {
    common.showLoading()
    await user.register(regForm.username, regForm.password)
    ElMessage.success('注册成功')
    router.push('/game-hall')
  } catch (e: any) {
    console.error('[LoginPage] 注册失败:', e)
    ElMessage.error(e.message || '注册失败，请稍后重试')
  } finally {
    common.hideLoading()
  }
}
</script>

<style scoped>
.login-page {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  background: var(--color-bg-base);
  padding: var(--space-4);
}
.login-card {
  width: 100%;
  max-width: 400px;
  padding: var(--space-10);
  background: var(--color-bg-elevated);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--radius-xl);
  box-shadow: var(--shadow-lg);
}
.logo {
  text-align: center;
  color: var(--color-accent);
  margin-bottom: var(--space-6);
  font-size: var(--text-3xl);
  font-weight: var(--weight-semibold);
}

@media (max-width: 767px) {
  .login-card {
    max-width: 100%;
    padding: var(--space-6);
  }
}
</style>
