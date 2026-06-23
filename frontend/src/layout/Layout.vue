<template>
  <div class="layout-container">
    <Header />
    <RouterView v-slot="{ Component }" class="content-container">
      <KeepAlive>
        <component :is="Component" />
      </KeepAlive>
    </RouterView>
    <Footer />
  </div>
</template>

<script lang="ts">
import { Header } from '@/layout/components/Header'
import { Footer } from '@/layout/components/Footer'

import { defineComponent } from 'vue'
export default defineComponent({
  name: 'Layout',
  components: {
    Header,
    Footer
  }
})
</script>

<style scoped>
.layout-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 100%;
}

.content-container {
  flex: 1 0 auto;
}
</style>
