<template>
  <div class="auth-container">
    <div class="auth-card">
      <div class="form-brand-mobile auth-brand" aria-hidden="true">
        <span class="form-brand-mark"><el-icon><Document /></el-icon></span>
        <span>记事本</span>
      </div>
      <h1>找回密码</h1>
      <p class="subtitle">通过安全问题重置密码</p>

      <el-steps :active="step" finish-status="success" style="margin-bottom: 30px">
        <el-step title="输入用户名" />
        <el-step title="验证安全问题" />
        <el-step title="重置密码" />
      </el-steps>

      <el-form v-if="step === 0" :model="form" @submit.prevent>
        <el-form-item>
          <label class="auth-label" for="forgot-username">用户名</label>
          <el-input id="forgot-username" ref="usernameInput" v-model="form.username" placeholder="请输入用户名" aria-label="用户名" autocomplete="username" prefix-icon="User" size="large" @keyup.enter="checkUsername" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="loading" @click="checkUsername" @keyup.enter="checkUsername" size="large" style="width: 100%">下一步</el-button>
        </el-form-item>
      </el-form>

      <el-form v-else-if="step === 1" :model="form" @submit.prevent>
        <p v-if="securityQuestions.length < 3" class="security-legacy-tip">
          该账号目前仅设置了 {{ securityQuestions.length }} 组安全问题，登录后请到「个人设置 → 安全问题」补全三组。
        </p>
        <div v-for="(question, index) in securityQuestions" :key="index" class="security-question-block">
          <div class="security-question-display">
            <span class="security-question-index">{{ index + 1 }}</span>
            <span>{{ question }}</span>
          </div>
          <el-form-item>
            <label class="auth-label" :for="`forgot-answer-${index}`">安全答案 {{ index + 1 }}</label>
            <el-input
              :id="`forgot-answer-${index}`"
              v-model="securityAnswers[index]"
              placeholder="请输入安全答案"
              :aria-label="`第 ${index + 1} 组安全答案`"
              autocomplete="off"
              size="large"
              @keyup.enter="handleAnswerEnter(index)"
            />
          </el-form-item>
        </div>
        <el-form-item>
          <el-button type="primary" :loading="loading" @click="verifyAnswers" size="large" style="width: 100%">下一步</el-button>
        </el-form-item>
      </el-form>

      <el-form v-else :model="form" @submit.prevent>
        <el-form-item>
          <label class="auth-label" for="forgot-password">新密码</label>
          <el-input id="forgot-password" ref="passwordInput" v-model="form.new_password" type="password" placeholder="新密码（至少6位）" aria-label="新密码" autocomplete="new-password" prefix-icon="Lock" size="large" show-password @keyup.enter="handlePasswordEnter" />
        </el-form-item>
        <el-form-item>
          <label class="auth-label" for="forgot-password-confirm">确认新密码</label>
          <el-input id="forgot-password-confirm" v-model="form.confirm_password" type="password" placeholder="请再次输入新密码" aria-label="确认新密码" autocomplete="new-password" prefix-icon="Lock" size="large" show-password @keyup.enter="resetPassword" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="loading" @click="resetPassword" size="large" style="width: 100%">重置密码</el-button>
        </el-form-item>
      </el-form>

      <div class="auth-links">
        <router-link to="/login">返回登录</router-link>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, nextTick, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getSecurityQuestion, forgotPassword } from '../api/auth'
import api from '../api/request'
import { message } from '@/utils/message'
import { md5 } from '@/utils/crypto'
import { securityQuestionsFromResponse } from '@/utils/securityQuestions'

const router = useRouter()
const loading = ref(false)
const step = ref(0)
const securityQuestions = ref([])
const securityAnswers = ref([])
const usernameInput = ref(null)
const passwordInput = ref(null)
const form = ref({
  username: '',
  new_password: '',
  confirm_password: ''
})

onMounted(async () => {
  await nextTick()
  usernameInput.value?.focus()
})

async function checkUsername() {
  if (!form.value.username) {
    message.warning('请输入用户名')
    return
  }
  loading.value = true
  try {
    const { data } = await getSecurityQuestion(form.value.username)
    const questions = securityQuestionsFromResponse(data)
    if (questions.length === 0) {
      message.error('该用户未设置安全问题')
      return
    }
    securityQuestions.value = questions
    securityAnswers.value = questions.map(() => '')
    step.value = 1
    await nextTick()
    document.getElementById('forgot-answer-0')?.focus()
  } catch (e) {
    message.error(e.response?.data?.error || '用户不存在')
  } finally {
    loading.value = false
  }
}

async function handleAnswerEnter(index) {
  if (index < securityQuestions.value.length - 1) {
    await nextTick()
    document.getElementById(`forgot-answer-${index + 1}`)?.focus()
  } else {
    await verifyAnswers()
  }
}

async function verifyAnswers() {
  const missing = securityAnswers.value.findIndex(answer => !String(answer || '').trim())
  if (missing >= 0) {
    message.warning(`请输入第 ${missing + 1} 组安全答案`)
    return
  }
  loading.value = true
  try {
    await api.post('/auth/verify-answer', {
      username: form.value.username,
      security_answers: securityAnswers.value.map(answer => md5(answer))
    })
    step.value = 2
    await nextTick()
    form.value.new_password = ''
    form.value.confirm_password = ''
    passwordInput.value?.focus()
  } catch (e) {
    message.error(e.response?.data?.error || '安全答案错误')
  } finally {
    loading.value = false
  }
}

function handlePasswordEnter() {
  if (!form.value.new_password || form.value.new_password.length < 6) {
    message.warning('密码至少6位')
    return
  }
  document.querySelector('input[placeholder="请再次输入新密码"]')?.focus()
}

async function resetPassword() {
  if (!form.value.new_password || form.value.new_password.length < 6) {
    message.warning('密码至少6位')
    return
  }
  if (form.value.new_password !== form.value.confirm_password) {
    message.warning('两次输入的密码不一致')
    return
  }
  loading.value = true
  try {
    await forgotPassword({
      username: form.value.username,
      security_answers: securityAnswers.value.map(answer => md5(answer)),
      new_password: md5(form.value.new_password)
    })
    message.success('密码重置成功')
    await router.replace('/login')
  } catch (e) {
    message.error(e.response?.data?.error || '密码重置失败')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.auth-container {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-primary);
  padding: 20px;
}

.auth-card {
  width: 100%;
  max-width: 400px;
  background: var(--bg-primary);
  padding: 40px 30px;
  border-radius: 16px;
  box-shadow: var(--card-shadow);
}

.auth-card h1 {
  text-align: center;
  margin-bottom: 8px;
  color: var(--text-primary);
  font-size: 28px;
}

.auth-card .subtitle {
  text-align: center;
  color: var(--text-secondary);
  margin-bottom: 30px;
  font-size: 14px;
}

.security-question-display {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  background: var(--bg-secondary);
  border-radius: 8px;
  margin-bottom: 20px;
  color: #303133;
}

.auth-links {
  text-align: center;
  margin-top: 24px;
}

.auth-links a {
  color: var(--primary-color);
  text-decoration: none;
  font-size: 14px;
}

.auth-links a:hover {
  text-decoration: underline;
}

.security-question-block {
  margin-bottom: 6px;
}

.security-question-block .security-question-display {
  margin-bottom: 10px;
}

.security-question-index {
  display: inline-grid;
  place-items: center;
  flex: 0 0 20px;
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: var(--primary-color);
  color: #fff;
  font-size: 12px;
  font-weight: 700;
}

.security-legacy-tip {
  margin: 0 0 14px;
  padding: 9px 12px;
  border: 1px solid #f3c98b;
  border-radius: 8px;
  background: #fff8eb;
  color: #8a5300;
  font-size: 12px;
  line-height: 1.6;
}

@media (max-width: 768px) {
  .auth-card {
    padding: 30px 20px;
    border-radius: 12px;
  }
}
</style>