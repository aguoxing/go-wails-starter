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
          <el-switch v-model="appConfig.autoStart" :active-value="1" :inactive-value="0" />
        </div>
        <ElDivider />
        <div class="card-content-row">
          <div>自动检查更新</div>
          <el-switch v-model="appConfig.autoCheckUpdate" :active-value="1" :inactive-value="0" />
        </div>
        <ElDivider />
        <div class="card-content-row">
          <div>关闭主窗口时</div>
          <ElSelect v-model="appConfig.closeModel" style="width: 200px">
            <ElOption label="退出程序" :value="0" />
            <ElOption label="最小化到托盘" :value="1" />
          </ElSelect>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
const appConfig = ref({
  autoStart: 0,
  autoCheckUpdate: 1,
  closeModel: 0
})
</script>

<style lang="scss" scoped>
.setting-container {
  display: flex;
  flex-direction: column;
  margin: 10px;
}

.customer-hover {
  cursor: pointer;
}

.setting-item {
  display: flex;
  flex-direction: column;
}

.setting-item-title {
  margin: 10px;
  font-size: 18px;
  font-weight: 600;
}

.card-content-row {
  display: flex;
  flex-direction: row;
  justify-content: space-between;
  align-items: center;
}
</style>
