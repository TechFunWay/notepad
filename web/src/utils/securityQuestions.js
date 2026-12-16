import { md5 } from './crypto.js'

export const SECURITY_QUESTION_COUNT = 3

export function emptySecurityQuestions() {
  return Array.from({ length: SECURITY_QUESTION_COUNT }, () => ({ question: '', answer: '' }))
}

// 新接口返回安全问题的字符串数组；旧接口只有 security_question 单个字段，兜底兼容。
export function securityQuestionsFromResponse(data) {
  const list = Array.isArray(data?.security_questions) ? data.security_questions : []
  const questions = list.map(item => typeof item === 'string' ? item.trim() : '').filter(Boolean)
  if (questions.length > 0) return questions
  const legacy = typeof data?.security_question === 'string' ? data.security_question.trim() : ''
  return legacy ? [legacy] : []
}

export function securityQuestionForm(questions = []) {
  return Array.from({ length: SECURITY_QUESTION_COUNT }, (_, index) => ({
    question: typeof questions[index] === 'string' ? questions[index] : '',
    answer: ''
  }))
}

export function validateSecurityQuestionForm(items) {
  if (!Array.isArray(items) || items.length !== SECURITY_QUESTION_COUNT) {
    return `请设置 ${SECURITY_QUESTION_COUNT} 组安全问题`
  }
  const seen = new Set()
  for (let index = 0; index < items.length; index += 1) {
    const question = String(items[index]?.question || '').trim()
    const answer = String(items[index]?.answer || '').trim()
    if (!question) return `请填写第 ${index + 1} 组安全问题`
    if (!answer) return `请填写第 ${index + 1} 组安全答案`
    const key = question.toLowerCase()
    if (seen.has(key)) return '三组安全问题不能重复'
    seen.add(key)
  }
  return ''
}

export function buildSecurityQuestionPayload(items) {
  return items.map(item => ({
    question: String(item.question || '').trim(),
    answer: md5(String(item.answer || ''))
  }))
}

export function hashSecurityAnswers(answers) {
  return answers.map(answer => md5(String(answer || '')))
}
