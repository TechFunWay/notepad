import { defineStore } from 'pinia'
import { ref } from 'vue'
import {
  readDirectEditOnOpen,
  writeDirectEditOnOpen,
  readHomePage,
  writeHomePage
} from './preferences-storage.js'

export const usePreferencesStore = defineStore('preferences', () => {
  const directEditOnOpen = ref(readDirectEditOnOpen(localStorage))
  const homePage = ref(readHomePage(localStorage))

  function setDirectEditOnOpen(value) {
    directEditOnOpen.value = Boolean(value)
    writeDirectEditOnOpen(localStorage, directEditOnOpen.value)
  }

  function setHomePage(value) {
    writeHomePage(localStorage, value)
    homePage.value = readHomePage(localStorage)
  }

  return { directEditOnOpen, homePage, setDirectEditOnOpen, setHomePage }
})
