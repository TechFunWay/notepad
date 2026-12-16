<template>
  <div class="profile-container">
    <div class="profile-layout">
      <div class="profile-sidebar">
        <div class="sidebar-header">
          <div class="avatar">
            <el-icon :size="32"><UserFilled /></el-icon>
          </div>
          <h1>个人设置</h1>
        </div>
        <div class="menu-list">
          <button
            type="button"
            class="menu-item" 
            :class="{ active: activeTab === 'password' }"
            @click="activeTab = 'password'"
          >
            <el-icon><Key /></el-icon>
            <span>密码修改</span>
          </button>
          <button
            type="button"
            class="menu-item" 
            :class="{ active: activeTab === 'security' }"
            @click="activeTab = 'security'"
          >
            <el-icon><QuestionFilled /></el-icon>
            <span>安全问题</span>
          </button>
          <button
            type="button"
            class="menu-item"
            :class="{ active: activeTab === 'preferences' }"
            @click="activeTab = 'preferences'"
          >
            <el-icon><Setting /></el-icon>
            <span>偏好设置</span>
          </button>
        </div>
      </div>

      <div class="profile-content">
        <div v-if="activeTab === 'password'" class="tab-panel">
          <div class="panel-header">
            <el-icon :size="40" class="panel-icon"><Key /></el-icon>
            <div>
              <h3>密码修改</h3>
              <p>修改您的登录密码</p>
            </div>
          </div>
          <el-form :model="passwordForm" class="form-wrapper" @submit.prevent>
            <div class="form-group">
              <label class="group-label">当前密码</label>
              <div class="input-box">
                <el-icon class="input-box-icon"><Lock /></el-icon>
                <el-input 
                  v-model="passwordForm.current_password" 
                  type="password" 
                  placeholder="请输入当前密码"
                  show-password
                  @keyup.enter="focusNewPassword"
                />
              </div>
            </div>
            <div class="form-group">
              <label class="group-label">新密码</label>
              <div class="input-box">
                <el-icon class="input-box-icon"><Lock /></el-icon>
                <el-input 
                  v-model="passwordForm.new_password" 
                  type="password" 
                  placeholder="请输入新密码（至少6位）"
                  show-password
                  @keyup.enter="focusConfirmPassword"
                />
              </div>
            </div>
            <div class="form-group">
              <label class="group-label">确认密码</label>
              <div class="input-box">
                <el-icon class="input-box-icon"><Lock /></el-icon>
                <el-input 
                  v-model="passwordForm.confirm_password" 
                  type="password" 
                  placeholder="请再次输入新密码"
                  show-password
                  @keyup.enter="handlePasswordChange"
                />
              </div>
            </div>
            <el-button 
              type="primary" 
              class="submit-btn"
              :loading="passwordLoading" 
              @click="handlePasswordChange"
            >
              确认修改
            </el-button>
          </el-form>
        </div>

        <div v-else-if="activeTab === 'security'" class="tab-panel">
          <div class="panel-header">
            <el-icon :size="40" class="panel-icon"><QuestionFilled /></el-icon>
            <div>
              <h3>安全问题</h3>
              <p>设置用于找回密码的三组安全问题和答案，找回密码需要三组全部答对</p>
            </div>
          </div>
          <el-form :model="securityForm" class="form-wrapper security-form" @submit.prevent>
            <div v-if="securityLoaded && securityLoadedCount < SECURITY_QUESTION_COUNT" class="security-incomplete">
              当前只设置了 {{ securityLoadedCount }} 组安全问题，请补全三组，避免忘记密码时无法找回。
            </div>
            <div class="security-question-list">
              <div v-for="(item, index) in securityForm" :key="index" class="security-question-group">
                <div class="security-question-status">
                  <span class="security-question-number">{{ index + 1 }}</span>
                  <span class="security-question-title">第 {{ index + 1 }} 组安全问题</span>
                </div>
                <div class="form-group">
                  <label class="group-label" :for="`profile-security-question-${index}`">安全问题</label>
                  <div class="input-box">
                    <el-icon class="input-box-icon"><QuestionFilled /></el-icon>
                    <el-input
                      :id="`profile-security-question-${index}`"
                      v-model="item.question"
                      placeholder="例如：您第一所学校的名称？"
                      @keyup.enter="focusSecurityAnswerInput(index)"
                    />
                  </div>
                </div>
                <div class="form-group">
                  <label class="group-label" :for="`profile-security-answer-${index}`">安全答案</label>
                  <div class="input-box">
                    <el-icon class="input-box-icon"><Key /></el-icon>
                    <el-input
                      :id="`profile-security-answer-${index}`"
                      v-model="item.answer"
                      type="password"
                      placeholder="请输入安全答案"
                      show-password
                      @keyup.enter="handleSecurityAnswerEnter(index)"
                    />
                  </div>
                </div>
              </div>
            </div>
            <el-button 
              type="primary" 
              class="submit-btn"
              :loading="securityLoading" 
              @click="handleSecurityChange"
            >
              保存三组安全问题
            </el-button>
          </el-form>
        </div>

        <div v-else class="tab-panel">
          <div class="panel-header">
            <el-icon :size="40" class="panel-icon"><Setting /></el-icon>
            <div>
              <h3>偏好设置</h3>
              <p>控制默认首页与点击笔记的行为</p>
            </div>
          </div>
          <div class="preference-list">
            <div class="preference-row">
              <div>
                <strong>默认进入「全部笔记」</strong>
                <p>登录后先打开全部笔记；关闭后进入写作工作台，随时可从侧栏切换。</p>
              </div>
              <el-switch
                :model-value="preferences.homePage === HOME_PAGE_NOTES"
                @change="handleHomePageChange"
              />
            </div>
            <div class="preference-row">
              <div>
                <strong>点击笔记后直接编辑</strong>
                <p>默认关闭时先进入阅读预览，避免点开误改；开启后直接进入编辑并自动保存。</p>
              </div>
              <el-switch
                :model-value="preferences.directEditOnOpen"
                @change="preferences.setDirectEditOnOpen"
              />
            </div>
          </div>
        </div>
      </div>
    </div>
    <div class="profile-tools">
      <button type="button" class="profile-tool" @click="toggleTheme">
        <el-icon><Moon v-if="!isDark" /><Sunny v-else /></el-icon>
        <span>{{ isDark ? '亮色模式' : '暗色模式' }}</span>
      </button>
      <button type="button" class="profile-tool danger" @click="handleLogout">
        <el-icon><SwitchButton /></el-icon>
        <span>退出登录</span>
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, nextTick, watch } from 'vue'
import { useRouter } from 'vue-router'
import { changePassword, getSecurityQuestion, updateSecurityQuestion } from '../api/auth'
import { message } from '@/utils/message'
import { useAuthStore } from '@/stores/auth'
import { useTheme } from '@/composables/useTheme'
import { Lock, Key, QuestionFilled, UserFilled, Moon, Sunny, SwitchButton, Setting } from '@element-plus/icons-vue'
import { md5 } from '@/utils/crypto'
import { usePreferencesStore } from '@/stores/preferences'
import { HOME_PAGE_NOTES, HOME_PAGE_WORKSPACE } from '@/stores/preferences-storage'
import { SECURITY_QUESTION_COUNT, buildSecurityQuestionPayload, emptySecurityQuestions, securityQuestionForm, securityQuestionsFromResponse, validateSecurityQuestionForm } from '@/utils/securityQuestions'

const activeTab = ref('password')
const router = useRouter()
const auth = useAuthStore()
const { isDark, toggleTheme } = useTheme()
const preferences = usePreferencesStore()

function handleHomePageChange(enabled) {
  preferences.setHomePage(enabled ? HOME_PAGE_NOTES : HOME_PAGE_WORKSPACE)
}

async function handleLogout() {
  const confirmed = await message.confirm('确定要退出登录吗？', {
    title: '退出登录',
    confirmButtonText: '退出',
    cancelButtonText: '取消',
    type: 'warning'
  })
  if (!confirmed) return
  await auth.logout()
  await router.replace('/login')
}

const passwordLoading = ref(false)
const passwordForm = ref({
  current_password: '',
  new_password: '',
  confirm_password: ''
})

const securityLoading = ref(false)
const securityForm = ref(emptySecurityQuestions())
const securityLoaded = ref(false)
const securityLoadedCount = ref(0)

async function focusNewPassword() {
  await nextTick()
  const inputs = document.querySelectorAll('.input-box')
  if (inputs[1]) {
    const input = inputs[1].querySelector('input')
    input?.focus()
  }
}

async function focusConfirmPassword() {
  await nextTick()
  const inputs = document.querySelectorAll('.input-box')
  if (inputs[2]) {
    const input = inputs[2].querySelector('input')
    input?.focus()
  }
}

async function handlePasswordChange() {
  if (!passwordForm.value.current_password || !passwordForm.value.new_password || !passwordForm.value.confirm_password) {
    message.warning('请填写完整密码信息')
    return
  }
  if (passwordForm.value.new_password !== passwordForm.value.confirm_password) {
    message.warning('新密码与确认密码不一致')
    return
  }
  if (passwordForm.value.new_password.length < 6) {
    message.warning('新密码至少6位')
    return
  }
  passwordLoading.value = true
  try {
    await changePassword({
      current_password: md5(passwordForm.value.current_password),
      new_password: md5(passwordForm.value.new_password)
    })
    message.success('密码修改成功')
    passwordForm.value = { current_password: '', new_password: '', confirm_password: '' }
  } catch (e) {
    message.error(e.response?.data?.error || '密码修改失败')
  } finally {
    passwordLoading.value = false
  }
}

async function loadSecurityQuestions() {
  if (!auth.user?.username) return
  try {
    const { data } = await getSecurityQuestion(auth.user.username)
    const questions = securityQuestionsFromResponse(data)
    securityForm.value = securityQuestionForm(questions)
    securityLoadedCount.value = questions.length
    securityLoaded.value = true
  } catch (e) {
    message.error(e.response?.data?.error || '加载安全问题失败')
  }
}

watch(activeTab, (tab) => {
  if (tab === 'security') loadSecurityQuestions()
})

async function focusSecurityAnswerInput(index) {
  await nextTick()
  document.getElementById(`profile-security-answer-${index}`)?.focus()
}

async function handleSecurityAnswerEnter(index) {
  if (index < securityForm.value.length - 1) {
    await nextTick()
    document.getElementById(`profile-security-question-${index + 1}`)?.focus()
  } else {
    await handleSecurityChange()
  }
}

async function handleSecurityChange() {
  const validation = validateSecurityQuestionForm(securityForm.value)
  if (validation) {
    message.warning(validation)
    return
  }
  securityLoading.value = true
  try {
    await updateSecurityQuestion({
      security_questions: buildSecurityQuestionPayload(securityForm.value)
    })
    message.success('安全问题修改成功')
    securityLoaded.value = true
    securityLoadedCount.value = SECURITY_QUESTION_COUNT
    securityForm.value = securityForm.value.map(item => ({ question: item.question.trim(), answer: '' }))
  } catch (e) {
    message.error(e.response?.data?.error || '安全问题修改失败')
  } finally {
    securityLoading.value = false
  }
}
</script>

<style scoped>
.profile-container {
  min-height: calc(100vh - 64px);
  background: var(--bg-secondary);
}

.profile-tools {
  display: none;
}

.profile-layout {
  display: flex;
  width: 100%;
  min-height: calc(100vh - 64px);
  background: var(--bg-primary);
  border-radius: 16px;
  box-shadow: var(--card-shadow);
}

.profile-sidebar {
  width: 200px;
  flex-shrink: 0;
  background: #fafbfc;
  border-right: 1px solid #f0f0f0;
  padding: 24px 0;
}

.sidebar-header {
  text-align: center;
  padding: 0 20px 24px;
  border-bottom: 1px solid #f0f0f0;
}

.avatar {
  width: 56px;
  height: 56px;
  border-radius: 50%;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  margin: 0 auto 12px;
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.25);
}

.sidebar-header h1 {
  font-size: 16px;
  font-weight: 600;
  color: #1f2937;
  margin: 0;
}

.menu-list {
  padding: 16px 12px;
}

.menu-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 16px;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 500;
  color: #6b7280;
  cursor: pointer;
  transition: all 0.2s;
  user-select: none;
}

.menu-item:hover {
  background: #f3f4f6;
  color: #374151;
}

.menu-item.active {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  box-shadow: 0 2px 8px rgba(102, 126, 234, 0.3);
}

.menu-item .el-icon {
  font-size: 18px;
}

.profile-content {
  flex: 1;
  padding: 32px 36px;
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.tab-panel {
  max-width: 440px;
  width: 100%;
  margin: 0 auto;
}

.panel-header {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 32px;
}

.panel-icon {
  color: #667eea;
  flex-shrink: 0;
}

.panel-header h3 {
  font-size: 20px;
  font-weight: 600;
  color: #1f2937;
  margin: 0 0 4px;
}

.panel-header p {
  font-size: 13px;
  color: #9ca3af;
  margin: 0;
}

.form-wrapper {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.group-label {
  font-size: 13px;
  font-weight: 500;
  color: #374151;
}

.input-box {
  position: relative;
  display: flex;
  align-items: center;
}

.input-box-icon {
  position: absolute;
  left: 14px;
  font-size: 18px;
  color: #9ca3af;
  z-index: 1;
}

.input-box :deep(.el-input__wrapper) {
  padding-left: 42px !important;
  border-radius: 10px;
  box-shadow: 0 0 0 1px #e5e7eb;
}

.input-box :deep(.el-input__wrapper.is-focus) {
  box-shadow: 0 0 0 2px #667eea;
}

.submit-btn {
  height: 44px;
  font-size: 15px;
  font-weight: 500;
  border-radius: 10px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border: none;
  margin-top: 8px;
}

.preference-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 14px;
  border: 1px solid var(--border-color);
  border-radius: 12px;
  background: var(--bg-primary);
}

.preference-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.preference-row strong {
  font-size: 14px;
}

.preference-row p {
  margin: 6px 0 0;
  color: var(--text-secondary);
  font-size: 12px;
  line-height: 1.6;
}

.security-question-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.security-question-group {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 14px 16px 16px;
  border: 1px solid var(--border-color);
  border-radius: 12px;
  background: var(--bg-secondary);
}

.security-question-status {
  display: flex;
  align-items: center;
  gap: 8px;
}

.security-question-number {
  display: inline-grid;
  place-items: center;
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: var(--primary-color);
  color: #fff;
  font-size: 12px;
  font-weight: 700;
}

.security-question-title {
  color: var(--text-primary);
  font-size: 13px;
  font-weight: 600;
}

.security-incomplete {
  padding: 10px 12px;
  border: 1px solid #f3c98b;
  border-radius: 10px;
  background: #fff8eb;
  color: #8a5300;
  font-size: 12px;
  line-height: 1.6;
}

@media (max-width: 768px) {
  .profile-container {
    padding: 0;
  }

  .profile-layout {
    flex-direction: column;
    border-radius: 0;
    min-height: calc(100vh - 56px);
    max-width: 100%;
  }

  .profile-sidebar {
    width: 100%;
    flex-shrink: 0;
    border-right: none;
    border-bottom: 1px solid #f0f0f0;
    padding: 12px 0 10px;
  }

  .sidebar-header {
    padding: 0 16px 10px;
  }

  .avatar {
    width: 40px;
    height: 40px;
    margin-bottom: 8px;
  }

  .sidebar-header h1 {
    font-size: 15px;
  }

  .menu-list {
    display: flex;
    padding: 8px 10px 0;
    gap: 6px;
  }

  .menu-item {
    flex: 1;
    justify-content: center;
    padding: 8px 6px;
    font-size: 13px;
    gap: 4px;
  }

  .profile-content {
    padding: 16px 16px 24px;
    display: block;
  }

  .profile-tools {
    display: flex;
    gap: 8px;
    margin-top: 16px;
  }

  .profile-tool {
    flex: 1;
    min-height: 38px;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    padding: 8px 10px;
    color: var(--text-secondary);
    background: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 10px;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
  }

  .profile-tool.danger {
    color: var(--danger-color);
  }

  .tab-panel {
    max-width: none;
  }

  .panel-header {
    margin-bottom: 16px;
  }

  .panel-icon {
    display: none;
  }

  .panel-header h3 {
    font-size: 18px;
  }

  .form-wrapper {
    gap: 14px;
  }

}
</style>