<template>
  <div class="footer-container">
    <span class="copyright">Copyright ©{{ currentYear }} {{ title }}</span>
  </div>
</template>

<script lang="ts">
import { useAppStore } from '@/store/modules/app'

export default defineComponent({
  name: 'Footer',
  setup() {
    const currentYear = computed(() => new Date().getFullYear())
    const appStore = useAppStore()
    const title = computed(() => appStore.getTitle)

    return {
      currentYear,
      title
    }
  }
})
</script>

<style scoped>
.footer-container {
  display: flex;
  flex: 0 0 auto;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 50px;
}

.copyright {
  font-size: 14px;
  color: #a8abb2;
}
</style>
