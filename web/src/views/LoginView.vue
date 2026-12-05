<template>
  <div class="login-container" :class="{ 'gateway-mode': gatewayMode }">
    <div class="login-bg"></div>
    <div class="login-wrapper">
      <div class="login-card">
        <div class="login-left">
          <div class="brand-section">
            <div class="brand-icon">
              <el-icon :size="56"><Document /></el-icon>
            </div>
            <h1 class="brand-title">记事本</h1>
            <p class="brand-desc">记录每一刻的灵感与想法</p>
          </div>
          <div class="features">
            <div class="feature-item">
              <div class="feature-icon">
                <el-icon><EditPen /></el-icon>
              </div>
              <div class="feature-text">
                <h4>富文本编辑</h4>
                <p>支持多种格式和样式</p>
              </div>
            </div>
            <div class="feature-item">
              <div class="feature-icon">
                <el-icon><Tickets /></el-icon>
              </div>
              <div class="feature-text">
                <h4>标签管理</h4>
                <p>轻松组织和查找笔记</p>
              </div>
            </div>
            <div class="feature-item">
              <div class="feature-icon">
                <el-icon><Monitor /></el-icon>
              </div>
              <div class="feature-text">
                <h4>响应式设计</h4>
                <p>完美适配各种设备</p>
              </div>
            </div>
          </div>
        </div>
        <div class="login-right">
          <div class="form-brand-mobile" aria-hidden="true">
            <span class="form-brand-mark"><el-icon><Document /></el-icon></span>
            <span>记事本</span>
          </div>
          <div class="form-header">
            <h2>欢迎回来</h2>
            <p>登录您的账号继续使用</p>
          </div>
          <div class="login-form">
            <div class="form-item" style="margin-bottom: 20px">
              <label class="auth-label" for="login-username">用户名</label>
              <div class="input-wrapper">
                <el-icon class="input-icon"><User /></el-icon>
                <el-input 
                  id="login-username"
                  v-model="form.username" 
                  placeholder="请输入用户名" 
                  aria-label="用户名"
                  autocomplete="username"
                  size="large"
                  class="custom-input"
                />
              </div>
            </div>
            <div class="form-item" style="margin-bottom: 24px">
              <label class="auth-label" for="login-password">密码</label>
              <div class="input-wrapper">
                <el-icon class="input-icon"><Lock /></el-icon>
                <el-input 
                  id="login-password"
                  v-model="form.password" 
                  type="password" 
                  placeholder="请输入密码" 
                  aria-label="密码"
                  autocomplete="current-password"
                  size="large"
                  show-password
                  class="custom-input"
                  @keyup.enter="handleLogin"
                />
              </div>
            </div>
            <div class="form-options">
              <label class="remember-me">
                <el-checkbox v-model="rememberMe">记住账号密码</el-checkbox>
              </label>
            </div>
            <div class="form-item">
              <el-button 
                type="primary" 
                size="large" 
                class="submit-btn" 
                :loading="loading" 
                @click="handleLogin"
              >
                <span>登录</span>
                <el-icon><ArrowRight /></el-icon>
              </el-button>
            </div>
            <div v-if="fnosEnabled" class="form-item fnos-form-item">
              <el-button
                plain
                size="large"
                class="fnos-btn"
                :loading="loading"
                :disabled="loading"
                @click="handleFnOSLogin"
              >
                使用飞牛 NAS 登录
              </el-button>
            </div>
          </div>
          <div class="form-footer">
            <router-link to="/forgot-password" class="forgot-link">忘记密码？</router-link>
            <div class="register-prompt">
              <span>还没有账号？</span>
              <template v-if="allowRegister">
                <router-link to="/register" class="register-link">立即注册</router-link>
              </template>
            </div>
          </div>
        </div>
      </div>
    </div>
    <FnOSConfirmDialog
      v-model="fnosConfirmVisible"
      :username="fnosConfirmUsername"
      :loading="loading"
      @confirm="confirmFnOSLogin"
      @switch="switchFnOSAccount"
    />
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { message } from '@/utils/message'
import { Document, User, Lock, ArrowRight, EditPen, Tickets, Monitor } from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { useConfigStore } from '@/stores/config'
import { md5 } from '@/utils/crypto'
import { openFnOSAuthPopup } from '@/utils/fnosAuthPopup'
import FnOSConfirmDialog from '@/components/FnOSConfirmDialog.vue'
import { onFnOSGateway } from '@/utils/gateway'

const router = useRouter()
const auth = useAuthStore()
const config = useConfigStore()
const loading = ref(false)
const allowRegister = ref(true)
const rememberMe = ref(false)
const fnosEnabled = import.meta.env.VITE_FNOS_APP === 'true'
const fnosConfirmVisible = ref(false)
const fnosConfirmUsername = ref('')
const gatewayMode = onFnOSGateway()

const form = reactive({
  username: '',
  password: ''
})

onMounted(async () => {
  await config.fetchPublicConfig()
  allowRegister.value = config.allowRegister

  const saved = localStorage.getItem('login_remember')
  if (saved) {
    try {
      const data = JSON.parse(saved)
      form.username = data.username || ''
      form.password = data.password || ''
      if (form.username && form.password) {
        rememberMe.value = true
      }
    } catch (e) {
      localStorage.removeItem('login_remember')
    }
  }
})

async function handleLogin() {
  if (!form.username || !form.password) {
    message.warning('请输入用户名和密码')
    return
  }
  loading.value = true
  try {
    const hashedPassword = form.password.length === 32 ? form.password : md5(form.password)
    await auth.login(form.username, hashedPassword)
    if (rememberMe.value) {
      localStorage.setItem('login_remember', JSON.stringify({
        username: form.username,
        password: hashedPassword
      }))
    } else {
      localStorage.removeItem('login_remember')
    }
    message.success('登录成功')
    router.push('/')
  } catch (e) {
    message.error(e.response?.data?.error || '登录失败')
  } finally {
    loading.value = false
  }
}

async function handleFnOSLogin() {
  loading.value = true
  try {
    const data = await auth.getFnOSIdentity()
    fnosConfirmUsername.value = data.fnos_username || ''
    fnosConfirmVisible.value = true
  } catch (e) {
    message.error(e.response?.data?.error || e.message || '无法获取飞牛 NAS 账号')
  } finally {
    loading.value = false
  }
}

async function confirmFnOSLogin() {
  loading.value = true
  try {
    const result = await auth.fnosLogin()
    fnosConfirmVisible.value = false
    if (result.binding_required) {
      router.push({ path: '/register', query: { fnos: 'bind', fnos_username: result.fnos_username || '' } })
      return
    }
    message.success('登录成功')
    router.push('/')
  } catch (e) {
    fnosConfirmVisible.value = false
    message.error(e.response?.data?.error || e.message || '飞牛 NAS 登录失败')
  } finally {
    loading.value = false
  }
}

async function switchFnOSAccount() {
  fnosConfirmVisible.value = false
  const status = await openFnOSAuthPopup()
  if (status === 'blocked') {
    message.warning('浏览器拦截了登录弹窗，请允许本网站弹出窗口后重试')
    return
  }
  // 完成或取消后，重新拉取当前（可能已切换的）飞牛账号，并再次弹出确认窗口
  await handleFnOSLogin()
}
</script>

<style scoped>
.login-container {
  min-height: 100vh;
  min-height: 100dvh;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow-x: hidden;
  overflow-y: auto;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.login-bg {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  overflow: hidden;
}

.login-bg::before {
  content: '';
  position: absolute;
  top: -50%;
  left: -50%;
  width: 200%;
  height: 200%;
  background: radial-gradient(circle, rgba(255,255,255,0.1) 0%, transparent 70%);
  animation: rotate 30s linear infinite;
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.login-wrapper {
  position: relative;
  z-index: 1;
  margin: auto;
  padding: 20px;
  width: 100%;
  max-width: 1100px;
}

.login-card {
  background: var(--bg-primary);
  border-radius: 24px;
  box-shadow: 0 30px 80px -15px rgba(0, 0, 0, 0.3);
  display: flex;
  overflow: hidden;
  min-height: 600px;
}

.login-left {
  flex: 1.2;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 60px 50px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  position: relative;
  overflow: hidden;
}

.login-left::before {
  content: '';
  position: absolute;
  top: -20%;
  right: -20%;
  width: 300px;
  height: 300px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 50%;
}

.login-left::after {
  content: '';
  position: absolute;
  bottom: -10%;
  left: -10%;
  width: 200px;
  height: 200px;
  background: rgba(255, 255, 255, 0.08);
  border-radius: 50%;
}

.brand-section {
  position: relative;
  z-index: 1;
}

.brand-icon {
  width: 80px;
  height: 80px;
  background: rgba(255, 255, 255, 0.2);
  backdrop-filter: blur(10px);
  border-radius: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  margin-bottom: 24px;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.15);
}

.brand-title {
  font-size: 36px;
  font-weight: 700;
  color: white;
  margin: 0 0 12px;
  letter-spacing: -0.5px;
}

.brand-desc {
  font-size: 16px;
  color: rgba(255, 255, 255, 0.85);
  margin: 0;
  line-height: 1.6;
}

.features {
  position: relative;
  z-index: 1;
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.feature-item {
  display: flex;
  align-items: center;
  gap: 16px;
}

.feature-icon {
  width: 48px;
  height: 48px;
  background: rgba(255, 255, 255, 0.15);
  backdrop-filter: blur(10px);
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  flex-shrink: 0;
}

.feature-text h4 {
  font-size: 16px;
  font-weight: 600;
  color: white;
  margin: 0 0 4px;
}

.feature-text p {
  font-size: 13px;
  color: rgba(255, 255, 255, 0.75);
  margin: 0;
}

.login-right {
  flex: 1;
  min-width: 0;
  padding: 60px 50px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  width: 100%;
}

.form-header {
  margin-bottom: 40px;
}

.form-header h2 {
  font-size: 30px;
  font-weight: 700;
  color: #1f2937;
  margin: 0 0 8px;
  letter-spacing: -0.5px;
}

.form-header p {
  font-size: 15px;
  color: #6b7280;
  margin: 0;
}

.login-form {
  width: 100%;
  margin-bottom: 24px;
}

.form-item {
  width: 100%;
}

.input-wrapper {
  position: relative;
}

.input-icon {
  position: absolute;
  left: 16px;
  top: 50%;
  transform: translateY(-50%);
  color: #9ca3af;
  font-size: 20px;
  z-index: 1;
}

.custom-input :deep(.el-input__wrapper) {
  padding-left: 48px !important;
  border-radius: 12px;
  box-shadow: 0 0 0 1px #e5e7eb;
  transition: box-shadow 0.2s ease, border-color 0.2s ease;
}

.custom-input :deep(.el-input__wrapper:hover) {
  box-shadow: 0 0 0 1px #667eea;
}

.custom-input :deep(.el-input__wrapper.is-focus) {
  box-shadow: 0 0 0 2px #667eea;
}

.submit-btn {
  width: 100%;
  height: 52px;
  font-size: 16px;
  font-weight: 600;
  border-radius: 12px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border: none;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
  box-shadow: 0 4px 15px rgba(102, 126, 234, 0.4);
}

.submit-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(102, 126, 234, 0.5);
}

.submit-btn:active {
  transform: translateY(0);
}

.fnos-form-item {
  margin-top: 12px;
}

.fnos-btn {
  width: 100%;
  min-height: 48px;
  border-radius: 12px;
  font-size: 15px;
  font-weight: 600;
}

.form-options {
  margin-bottom: 20px;
  display: flex;
  justify-content: flex-start;
}

.remember-me {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  user-select: none;
  font-size: 14px;
  color: #6b7280;
}

.remember-me :deep(.el-checkbox__inner) {
  border-radius: 4px;
}

.remember-me :deep(.el-checkbox__label) {
  font-size: 14px;
  color: #6b7280;
}

.form-footer {
  display: flex;
  flex-direction: column;
  gap: 16px;
  align-items: center;
}

.forgot-link {
  color: #6b7280;
  text-decoration: none;
  font-size: 14px;
  transition: color 0.2s;
}

.forgot-link:hover {
  color: #667eea;
  text-decoration: underline;
}

.register-prompt {
  display: flex;
  gap: 6px;
  font-size: 14px;
  color: #6b7280;
}

.register-link {
  color: #667eea;
  text-decoration: none;
  font-weight: 600;
  transition: color 0.2s;
}

.register-link:hover {
  color: #764ba2;
  text-decoration: underline;
}

@media (max-width: 968px) {
  .login-left {
    display: none;
  }

  .login-card {
    max-width: 480px;
    margin: 0 auto;
  }

  .login-right {
    padding: 48px 32px;
  }
}

@media (max-width: 480px) {
  .login-wrapper {
    padding: 16px;
  }

  .login-card {
    border-radius: 20px;
    min-height: auto;
    box-shadow: 0 20px 60px rgba(0, 0, 0, 0.2);
  }

  .login-left {
    display: none;
  }

  .login-right {
    padding: 40px 24px 32px;
  }

  .form-header {
    margin-bottom: 24px;
  }

  .form-header h2 {
    font-size: 24px;
  }

  .login-form {
    margin-bottom: 0;
  }

  .form-options {
    margin-bottom: 16px;
  }

  .form-footer {
    margin-top: 12px;
  }
}

@media (max-width: 640px) {
  .login-container {
    align-items: safe center;
  }

  .login-bg::before {
    animation: none;
  }

  .brand-icon,
  .feature-icon {
    backdrop-filter: none;
    -webkit-backdrop-filter: none;
  }

  .custom-input :deep(.el-input__inner) {
    font-size: 16px;
  }
}
</style>
