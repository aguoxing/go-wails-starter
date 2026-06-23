<template>
  <RouterView />
</template>

<script lang="ts" setup>
import { CACHE_KEY, useCache } from './hooks/web/useCache'
import { useAppStore } from './store/modules/app'
import { isDark } from './utils/is'

defineOptions({ name: 'APP' })

const appStore = useAppStore()
const { wsCache } = useCache()

// 根据浏览器当前主题设置系统主题色
const setDefaultTheme = () => {
  let isDarkTheme = wsCache.get(CACHE_KEY.IS_DARK)
  if (isDarkTheme === null) {
    isDarkTheme = isDark()
  }
  appStore.setIsDark(isDarkTheme)
}
setDefaultTheme()
</script>

<style>
html,
body {
  width: 100%;
  height: 100%;
  padding: 0 !important;
  margin: 0;
  overflow: hidden;
  background-color: var(--app-bgc);

  #app {
    width: 100%;
    height: 100%;
  }
}
</style>
