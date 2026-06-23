<template>
  <div class="about-container">
    <div class="about-header">
      <img src="/vite.svg" alt="logo" class="about-logo" />
      <h2>{{ appName }}</h2>
      <p class="about-version">Version {{ version }}</p>
    </div>

    <el-card class="about-card">
      <div class="card-content-row">
        <div>
          <div class="card-label">检查更新</div>
          <div class="card-desc">检查是否有新版本可用</div>
        </div>
        <el-button type="primary" :loading="checking" @click="onCheckUpdate">
          {{ checking ? '检查中…' : '检查更新' }}
        </el-button>
      </div>
      <div v-if="message" class="update-message" :class="messageType">{{ message }}</div>
    </el-card>

    <el-card class="about-card">
      <div class="about-info">
        <p><strong>应用名称：</strong>{{ appName }}</p>
        <p><strong>版本号：</strong>{{ version }}</p>
        <p><strong>描述：</strong>{{ description }}</p>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { GetAllConfig } from '../../../bindings/go-wails-starter/internal/binding/configservicebinding'
import { GetVersion, CheckAndInstall } from '../../../bindings/go-wails-starter/internal/binding/updateservicebinding'

const appName = ref('')
const version = ref('')
const description = ref('')
const checking = ref(false)
const message = ref('')
const messageType = ref('')

const loadInfo = async () => {
  const cfg = await GetAllConfig()
  appName.value = cfg.app.name
  version.value = cfg.app.version
  description.value = cfg.app.description
}

const onCheckUpdate = async () => {
  checking.value = true
  message.value = ''
  try {
    const err = await CheckAndInstall()
    if (err) {
      message.value = err
      messageType.value = 'error'
    } else {
      message.value = '已是最新版本'
      messageType.value = 'success'
    }
  } finally {
    checking.value = false
  }
}

onMounted(() => {
  loadInfo()
})
</script>

<style lang="scss" scoped>
.about-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 30px 10px;
  gap: 20px;
}

.about-header {
  text-align: center;

  .about-logo {
    width: 64px;
    height: 64px;
    margin-bottom: 12px;
  }

  h2 {
    margin: 0;
    font-size: 22px;
  }

  .about-version {
    color: #909399;
    margin-top: 4px;
  }
}

.about-card {
  width: 100%;
  max-width: 500px;
}

.card-content-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-label {
  font-weight: 600;
}

.card-desc {
  font-size: 13px;
  color: #909399;
  margin-top: 2px;
}

.update-message {
  margin-top: 12px;
  padding: 8px 12px;
  border-radius: 4px;
  font-size: 14px;

  &.success {
    background: #f0f9eb;
    color: #67c23a;
  }

  &.error {
    background: #fef0f0;
    color: #f56c6c;
  }
}

.about-info p {
  margin: 6px 0;
  font-size: 14px;
}
</style>
