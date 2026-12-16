// 个人偏好统一存储在 notepad. 命名空间下，避免飞牛同源网关跨应用污染。
export const PREFERENCE_KEYS = {
  directEditOnOpen: 'notepad.direct_edit_on_open',
  homePage: 'notepad.home_page'
}

export const HOME_PAGE_NOTES = 'notes-list'
export const HOME_PAGE_WORKSPACE = 'workspace'
export const DEFAULT_HOME_PAGE = HOME_PAGE_NOTES

function read(storage, key) {
  try { return storage.getItem(key) || '' } catch { return '' }
}

function write(storage, key, value) {
  try { storage.setItem(key, value) } catch { /* 隐私模式下不可写时仅在当前会话生效 */ }
}

// 默认先进入阅读预览，避免点开笔记误触修改；需要直接编辑可在「个人设置 → 偏好设置」开启。
export function readDirectEditOnOpen(storage) {
  return read(storage, PREFERENCE_KEYS.directEditOnOpen) === '1'
}

export function writeDirectEditOnOpen(storage, value) {
  write(storage, PREFERENCE_KEYS.directEditOnOpen, value ? '1' : '0')
}

// 默认进入「全部笔记」；仍可在偏好设置切回「写作工作台」。
export function readHomePage(storage) {
  const value = read(storage, PREFERENCE_KEYS.homePage)
  return value === HOME_PAGE_WORKSPACE || value === HOME_PAGE_NOTES ? value : DEFAULT_HOME_PAGE
}

export function writeHomePage(storage, value) {
  if (value === HOME_PAGE_WORKSPACE || value === HOME_PAGE_NOTES) {
    write(storage, PREFERENCE_KEYS.homePage, value)
  }
}

export function homePathFor(homePage) {
  return homePage === HOME_PAGE_WORKSPACE ? '/workspace' : '/notes-list'
}
