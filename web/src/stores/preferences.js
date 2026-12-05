import { defineStore } from 'pinia'
import { ref } from 'vue'

const STORAGE_KEY = 'notepad.direct_edit_on_open'

function readPreference() {
  try {
    return localStorage.getItem(STORAGE_KEY) !== '0'
  } catch {
    return true
  }
}

export const usePreferencesStore = defineStore('preferences', () => {
  const directEditOnOpen = ref(readPreference())

  function setDirectEditOnOpen(value) {
    directEditOnOpen.value = Boolean(value)
    try {
      localStorage.setItem(STORAGE_KEY, directEditOnOpen.value ? '1' : '0')
    } catch {
      /* 隐私模式下不可写时仅在当前会话生效 */
    }
  }

  return { directEditOnOpen, setDirectEditOnOpen }
})
