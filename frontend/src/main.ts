import { createApp } from 'vue'
import App from './App.vue'

import 'virtual:svg-icons-register'
import { router } from '@/router'
import { setupElementPlus } from '@/plugins/elementPlus'
import { setupStore } from '@/store'
import { setupI18n } from '@/plugins/vueI18n'

import '@/styles/index.scss'

import './permission'

// 创建实例
const setupAll = async () => {
  const app = createApp(App)
  await setupI18n(app)

  setupStore(app)

  setupElementPlus(app)

  app.use(router)

  app.mount('#app')
}

setupAll()
