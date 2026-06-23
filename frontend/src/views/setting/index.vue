<template>
  <div class="setting-container">
    <div class="setting-item">
      <div class="setting-item-title">常规设置</div>
      <el-card>
        <div class="card-content-row">
          <div>界面语言</div>
          <LocaleDropdown class="customer-hover" />
        </div>
        <ElDivider />
        <div class="card-content-row">
          <div>主题模式</div>
          <ThemeSwitch />
        </div>
      </el-card>

      <div class="setting-item-title">应用设置</div>
      <el-card>
        <div class="card-content-row">
          <div>开机时自动启动</div>
          <el-switch v-model="allConfig.startup.enabled" :active-value="1" :inactive-value="0" @change="onStartupChange" />
        </div>
        <ElDivider />
        <div class="card-content-row">
          <div>自动检查更新</div>
          <el-switch v-model="allConfig.update.autoCheck" :active-value="1" :inactive-value="0" @change="onUpdateChange" />
        </div>
        <ElDivider />
        <div class="card-content-row">
          <div>更新源</div>
          <ElSelect v-model="allConfig.update.provider" style="width: 200px" @change="onUpdateChange">
            <ElOption label="关闭" value="" />
            <ElOption label="GitHub" value="github" />
            <ElOption label="自定义 API" value="custom" />
          </ElSelect>
        </div>
        <ElDivider />
        <div class="card-content-row">
          <div>关闭主窗口时</div>
          <ElSelect v-model="allConfig.tray.closeBehaviour" style="width: 200px" @change="onTrayChange">
            <ElOption label="退出程序" value="quit" />
            <ElOption label="最小化到托盘" value="minimize" />
          </ElSelect>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { GetAllConfig, UpdateStartup, UpdateTray, UpdateUpdate } from '../../../bindings/go-wails-starter/internal/binding/configservicebinding'

const allConfig = ref({
  startup: { enabled: 0 },
  update: { autoCheck: 0, provider: '' },
  tray: { closeBehaviour: 'quit' }
})

const getConfig = async () => { allConfig.value = await GetAllConfig() }

const onStartupChange = () => { UpdateStartup(allConfig.value.startup) }
const onUpdateChange  = () => { UpdateUpdate(allConfig.value.update) }
const onTrayChange    = () => { UpdateTray(allConfig.value.tray) }

onMounted(() => { getConfig() })
</script>

<style lang="scss" scoped>
.setting-container { display: flex; flex-direction: column; margin: 10px; }
.customer-hover { cursor: pointer; }
.setting-item { display: flex; flex-direction: column; }
.setting-item-title { margin: 10px; font-size: 18px; font-weight: 600; }
.card-content-row { display: flex; flex-direction: row; justify-content: space-between; align-items: center; }
</style>
