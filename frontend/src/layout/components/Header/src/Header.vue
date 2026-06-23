<template>
  <div class="nav-wrapper">
    <div v-for="(menu, index) in menuList" :key="index" class="menu-item" @click="goto(menu.path)">
      <div :class="{ 'menu-item-active': currentPath === menu.path }">
        {{ menu.title }}
      </div>
    </div>
  </div>
</template>

<script lang="ts">
export default defineComponent({
  name: 'Header',
  setup() {
    const { t } = useI18n()

    const menuList = ref([
      { title: t('router.home'), path: '/home' },
      { title: t('router.about'), path: '/about' },
      { title: t('router.setting'), path: '/setting' },
      { title: t('router.demo'), path: '/demo' }
    ])

    const router = useRouter()
    const route = useRoute()
    const currentPath = ref(route.path)

    // 监听路由变化，同步高亮状态（支持浏览器前进/后退时的同步）
    watch(
      () => route.path,
      (p) => {
        currentPath.value = p
      },
      { immediate: true }
    )

    const goto = (path: string) => {
      if (currentPath.value === path) return
      router.push(path)
    }

    return {
      goto,
      menuList,
      currentPath
    }
  }
})
</script>

<style scoped>
.nav-wrapper {
  display: flex;
  width: 100%;
  height: 60px;
  background-color: var(--nav-bgc);
  border-bottom: 1px solid var(--border-bottom-color);
  flex: 0 0 auto;
  flex-direction: row;
  align-items: center;
  justify-content: center;
}

.menu-item {
  display: flex;
  flex-direction: column;
  justify-content: center;
  height: 100%;
  padding: 0 12px;
  color: var(--text-color);
  cursor: pointer;
}

.menu-item:hover {
  color: skyblue;
}

.menu-item-active {
  color: skyblue;
}
</style>
