import assert from 'node:assert/strict'
import { beforeEach, describe, it } from 'node:test'
import {
  HOME_PAGE_NOTES,
  HOME_PAGE_WORKSPACE,
  PREFERENCE_KEYS,
  homePathFor,
  readDirectEditOnOpen,
  readHomePage,
  writeDirectEditOnOpen,
  writeHomePage
} from '../src/stores/preferences-storage.js'

class MemoryStorage {
  data = new Map()
  getItem(key) { return this.data.get(key) ?? null }
  setItem(key, value) { this.data.set(key, value) }
  removeItem(key) { this.data.delete(key) }
}

describe('notepad 个人偏好存储', () => {
  let storage
  beforeEach(() => { storage = new MemoryStorage() })

  it('新用户默认点击笔记先预览，不直接进入编辑', () => {
    assert.equal(readDirectEditOnOpen(storage), false)
    assert.equal(storage.getItem(PREFERENCE_KEYS.directEditOnOpen), null)
  })

  it('显式开启直接编辑后持久化，关闭后恢复预览', () => {
    writeDirectEditOnOpen(storage, true)
    assert.equal(storage.getItem(PREFERENCE_KEYS.directEditOnOpen), '1')
    assert.equal(readDirectEditOnOpen(storage), true)
    writeDirectEditOnOpen(storage, false)
    assert.equal(readDirectEditOnOpen(storage), false)
  })

  it('旧版已保存的开关值保持兼容', () => {
    storage.setItem(PREFERENCE_KEYS.directEditOnOpen, '1')
    assert.equal(readDirectEditOnOpen(storage), true)
    storage.setItem(PREFERENCE_KEYS.directEditOnOpen, '0')
    assert.equal(readDirectEditOnOpen(storage), false)
  })

  it('新用户默认进入全部笔记，可切换为写作工作台', () => {
    assert.equal(readHomePage(storage), HOME_PAGE_NOTES)
    assert.equal(homePathFor(readHomePage(storage)), '/notes-list')
    writeHomePage(storage, HOME_PAGE_WORKSPACE)
    assert.equal(readHomePage(storage), HOME_PAGE_WORKSPACE)
    assert.equal(homePathFor(readHomePage(storage)), '/workspace')
  })

  it('非法首页值回退到全部笔记', () => {
    storage.setItem(PREFERENCE_KEYS.homePage, 'https://evil.example')
    assert.equal(readHomePage(storage), HOME_PAGE_NOTES)
  })
})
