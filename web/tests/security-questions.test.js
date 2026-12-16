import assert from 'node:assert/strict'
import { describe, it } from 'node:test'
import {
  SECURITY_QUESTION_COUNT,
  buildSecurityQuestionPayload,
  emptySecurityQuestions,
  hashSecurityAnswers,
  securityQuestionForm,
  securityQuestionsFromResponse,
  validateSecurityQuestionForm
} from '../src/utils/securityQuestions.js'

describe('notepad 三组安全问题工具', () => {
  it('新接口返回数组，旧单组响应仅作为兼容', () => {
    assert.deepEqual(securityQuestionsFromResponse({ security_questions: ['甲？', '乙？', '丙？'] }), ['甲？', '乙？', '丙？'])
    assert.deepEqual(securityQuestionsFromResponse({ security_question: '旧问题？' }), ['旧问题？'])
    assert.deepEqual(securityQuestionsFromResponse({ security_questions: [] }), [])
  })

  it('表单固定三组并保留已有问题、清空答案', () => {
    const form = securityQuestionForm(['旧问题？'])
    assert.equal(form.length, SECURITY_QUESTION_COUNT)
    assert.deepEqual(form.map(x => x.question), ['旧问题？', '', ''])
    assert.deepEqual(form.map(x => x.answer), ['', '', ''])
    assert.equal(emptySecurityQuestions().length, 3)
  })

  it('三组必须齐全、问题不重复、答案不能为空', () => {
    assert.equal(validateSecurityQuestionForm(securityQuestionForm()), '请填写第 1 组安全问题')
    assert.equal(validateSecurityQuestionForm([
      { question: '甲？', answer: 'a' }, { question: '乙？', answer: '' }, { question: '丙？', answer: 'c' }
    ]), '请填写第 2 组安全答案')
    assert.equal(validateSecurityQuestionForm([
      { question: '甲？', answer: 'a' }, { question: '甲？', answer: 'b' }, { question: '丙？', answer: 'c' }
    ]), '三组安全问题不能重复')
    assert.equal(validateSecurityQuestionForm(securityQuestionForm(['甲？', '乙？', '丙？']).map((x, i) => ({ ...x, answer: 'a' + i }))), '')
  })

  it('三组答案分别 MD5 后提交，不改安全问题的原文', () => {
    const payload = buildSecurityQuestionPayload([
      { question: ' 甲？ ', answer: 'a1' }, { question: '乙？', answer: 'a2' }, { question: '丙？', answer: 'a3' }
    ])
    assert.deepEqual(payload.map(x => x.question), ['甲？', '乙？', '丙？'])
    assert.equal(payload.length, 3)
    payload.forEach(x => assert.match(x.answer, /^[0-9a-f]{32}$/))
    assert.deepEqual(hashSecurityAnswers(['a1', 'a2', 'a3']), payload.map(x => x.answer))
  })
})
