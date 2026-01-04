<template>
  <div class="file-sync-view">
    <div class="page-header">
      <h1 class="page-title">
        <el-icon><Upload /></el-icon>
        文件同步中心
      </h1>
      <p class="page-desc">将文件上传到指定 Pod 并调用 API 接口</p>
    </div>

    <div class="sync-container">
      <el-card class="sync-card">
        <template #header>
          <div class="card-header">
            <el-icon><Setting /></el-icon>
            <span>同步配置</span>
          </div>
        </template>

        <el-form 
          ref="formRef"
          :model="syncForm" 
          :rules="formRules"
          label-width="120px"
          class="sync-form"
        >
          <el-row :gutter="24">
            <el-col :span="12">
              <el-form-item label="命名空间" prop="namespace">
                <el-select
                  v-model="syncForm.namespace"
                  placeholder="选择命名空间"
                  filterable
                  @change="handleNamespaceChange"
                  :loading="k8sStore.loading"
                >
                  <el-option
                    v-for="ns in k8sStore.namespaces"
                    :key="ns.name"
                    :label="ns.name"
                    :value="ns.name"
                  />
                </el-select>
              </el-form-item>
            </el-col>

            <el-col :span="12">
              <el-form-item label="Deployment" prop="deployment">
                <el-select
                  v-model="syncForm.deployment"
                  placeholder="选择 Deployment"
                  filterable
                  :disabled="!syncForm.namespace"
                  @change="handleDeploymentChange"
                  :loading="k8sStore.loading"
                >
                  <el-option
                    v-for="deploy in k8sStore.deployments"
                    :key="deploy.name"
                    :label="deploy.name"
                    :value="deploy.name"
                  />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="24">
            <el-col :span="12">
              <el-form-item label="目标 Pod" prop="podName">
                <el-select
                  v-model="syncForm.podName"
                  placeholder="选择 Pod"
                  filterable
                  :disabled="!syncForm.deployment"
                  @change="handlePodChange"
                >
                  <el-option
                    v-for="pod in k8sStore.pods"
                    :key="pod.name"
                    :label="pod.name"
                    :value="pod.name"
                  >
                    <div class="pod-option">
                      <span>{{ pod.name }}</span>
                      <el-tag size="small" :type="pod.status === 'Running' ? 'success' : 'warning'">
                        {{ pod.status }}
                      </el-tag>
                    </div>
                  </el-option>
                </el-select>
              </el-form-item>
            </el-col>

            <el-col :span="12">
              <el-form-item label="容器" prop="containerName">
                <el-select
                  v-model="syncForm.containerName"
                  placeholder="选择容器"
                  :disabled="!syncForm.podName"
                >
                  <el-option
                    v-for="c in currentContainers"
                    :key="c.name"
                    :label="c.name"
                    :value="c.name"
                  />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="24">
            <el-col :span="12">
              <el-form-item label="目标路径" prop="destPath">
                <el-input 
                  v-model="syncForm.destPath" 
                  placeholder="/app"
                >
                  <template #prefix>
                    <el-icon><Folder /></el-icon>
                  </template>
                </el-input>
              </el-form-item>
            </el-col>

            <el-col :span="12">
              <el-form-item label="API 端点" prop="apiEndpoint">
                <el-input 
                  v-model="syncForm.apiEndpoint" 
                  placeholder="http://localhost:20255/inApi/v1/class-tag/upload"
                >
                  <template #prefix>
                    <el-icon><Link /></el-icon>
                  </template>
                </el-input>
              </el-form-item>
            </el-col>
          </el-row>

          <el-form-item label="上传文件" prop="file">
            <el-upload
              class="file-uploader"
              :auto-upload="false"
              :limit="1"
              :on-change="handleFileChange"
              :on-remove="handleFileRemove"
              :file-list="fileList"
              drag
              accept=".xlsx,.xls,.csv"
            >
              <div class="upload-content">
                <el-icon class="upload-icon"><UploadFilled /></el-icon>
                <div class="upload-text">
                  拖拽文件到此处或 <em>点击上传</em>
                </div>
                <div class="upload-hint">
                  支持 .xlsx, .xls, .csv 格式文件
                </div>
              </div>
            </el-upload>
          </el-form-item>

          <el-form-item>
            <el-button 
              type="primary" 
              size="large"
              @click="handleSubmit" 
              :loading="syncing"
              :disabled="!isFormValid"
            >
              <el-icon><Upload /></el-icon>
              开始同步
            </el-button>
            <el-button size="large" @click="resetForm">
              <el-icon><Refresh /></el-icon>
              重置
            </el-button>
          </el-form-item>
        </el-form>
      </el-card>

      <!-- 同步历史 -->
      <el-card class="history-card">
        <template #header>
          <div class="card-header">
            <div class="header-left">
              <el-icon><Timer /></el-icon>
              <span>同步历史</span>
            </div>
            <el-button 
              v-if="syncHistory.length > 0"
              size="small" 
              text 
              @click="handleClearHistory"
            >
              <el-icon><Delete /></el-icon>
              清空
            </el-button>
          </div>
        </template>

        <div v-if="historyLoading" class="loading-history">
          <el-icon class="is-loading"><Loading /></el-icon>
          <span>加载中...</span>
        </div>
        <div v-else-if="syncHistory.length > 0" class="history-list">
          <div 
            v-for="record in syncHistory" 
            :key="record.id"
            class="history-item"
            :class="{ 'success': record.status === 'completed', 'failed': record.status === 'failed' }"
          >
            <div class="history-header">
              <span class="history-file">{{ record.fileName }}</span>
              <el-tag 
                size="small" 
                :type="record.status === 'completed' ? 'success' : 'danger'"
              >
                {{ record.status === 'completed' ? '成功' : '失败' }}
              </el-tag>
            </div>
            <div class="history-meta">
              <span>{{ record.targetPod }}</span>
              <span>•</span>
              <span>{{ formatTime(record.createdAt) }}</span>
            </div>
            <div v-if="record.message" class="history-message">
              {{ record.message }}
            </div>
          </div>
        </div>
        <div v-else class="empty-history">
          <el-icon><Document /></el-icon>
          <span>暂无同步记录</span>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, reactive } from 'vue'
import { useK8sStore } from '../store/k8s'
import { syncFileToPod, getSyncHistory, clearSyncHistory } from '../api/k8s'
import { ElMessage, ElMessageBox } from 'element-plus'

const k8sStore = useK8sStore()
const formRef = ref(null)
const syncing = ref(false)
const fileList = ref([])
const selectedFile = ref(null)
const syncHistory = ref([])
const historyLoading = ref(false)

const syncForm = reactive({
  namespace: '',
  deployment: '',
  podName: '',
  containerName: '',
  destPath: '/app',
  apiEndpoint: 'http://localhost:20255/inApi/v1/class-tag/upload'
})

const formRules = {
  namespace: [{ required: true, message: '请选择命名空间', trigger: 'change' }],
  podName: [{ required: true, message: '请选择 Pod', trigger: 'change' }],
  destPath: [{ required: true, message: '请输入目标路径', trigger: 'blur' }],
  apiEndpoint: [{ required: true, message: '请输入 API 端点', trigger: 'blur' }]
}

const currentContainers = computed(() => {
  const pod = k8sStore.pods.find(p => p.name === syncForm.podName)
  return pod?.containers || []
})

const isFormValid = computed(() => {
  return syncForm.namespace && 
         syncForm.podName && 
         syncForm.destPath && 
         syncForm.apiEndpoint && 
         selectedFile.value
})

onMounted(async () => {
  try {
    await Promise.all([
      k8sStore.fetchNamespaces(),
      fetchHistory()
    ])
  } catch (error) {
    ElMessage.error('获取数据失败')
  }
})

// 获取同步历史
const fetchHistory = async () => {
  historyLoading.value = true
  try {
    const data = await getSyncHistory()
    syncHistory.value = data || []
  } catch (error) {
    console.error('获取同步历史失败:', error)
  } finally {
    historyLoading.value = false
  }
}

// 清空历史记录
const handleClearHistory = async () => {
  try {
    await ElMessageBox.confirm('确定要清空所有同步记录吗？', '确认', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    await clearSyncHistory()
    syncHistory.value = []
    ElMessage.success('已清空同步记录')
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('清空失败')
    }
  }
}

// 格式化时间
const formatTime = (timeStr) => {
  if (!timeStr) return '-'
  const date = new Date(timeStr)
  return date.toLocaleString('zh-CN')
}

const handleNamespaceChange = async (ns) => {
  syncForm.deployment = ''
  syncForm.podName = ''
  syncForm.containerName = ''
  if (ns) {
    try {
      await k8sStore.fetchDeployments(ns)
    } catch (error) {
      ElMessage.error('获取 Deployment 失败')
    }
  }
}

const handleDeploymentChange = async (deploy) => {
  syncForm.podName = ''
  syncForm.containerName = ''
  if (syncForm.namespace && deploy) {
    try {
      await k8sStore.fetchPods(syncForm.namespace, deploy)
    } catch (error) {
      ElMessage.error('获取 Pod 失败')
    }
  }
}

const handlePodChange = (podName) => {
  const pod = k8sStore.pods.find(p => p.name === podName)
  if (pod && pod.containers.length > 0) {
    syncForm.containerName = pod.containers[0].name
  }
}

const handleFileChange = (file) => {
  selectedFile.value = file.raw
  fileList.value = [file]
}

const handleFileRemove = () => {
  selectedFile.value = null
  fileList.value = []
}

const handleSubmit = async () => {
  if (!selectedFile.value) {
    ElMessage.warning('请选择要上传的文件')
    return
  }

  syncing.value = true

  try {
    const formData = new FormData()
    formData.append('namespace', syncForm.namespace)
    formData.append('podName', syncForm.podName)
    formData.append('containerName', syncForm.containerName)
    formData.append('destPath', syncForm.destPath)
    formData.append('apiEndpoint', syncForm.apiEndpoint)
    formData.append('file', selectedFile.value)

    await syncFileToPod(formData)
    
    ElMessage.success('文件同步成功')

    // 重置文件
    selectedFile.value = null
    fileList.value = []
    
    // 刷新历史记录
    await fetchHistory()
  } catch (error) {
    ElMessage.error('文件同步失败: ' + error.message)
    // 刷新历史记录（失败的也会保存）
    await fetchHistory()
  } finally {
    syncing.value = false
  }
}

const resetForm = () => {
  syncForm.namespace = ''
  syncForm.deployment = ''
  syncForm.podName = ''
  syncForm.containerName = ''
  syncForm.destPath = '/app'
  syncForm.apiEndpoint = 'http://localhost:20255/inApi/v1/class-tag/upload'
  selectedFile.value = null
  fileList.value = []
  k8sStore.reset()
  k8sStore.fetchNamespaces()
}
</script>

<style lang="scss" scoped>
.file-sync-view {
  animation: fadeIn 0.3s ease;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: translateY(0); }
}

.page-header {
  margin-bottom: 32px;
  
  .page-title {
    display: flex;
    align-items: center;
    gap: 12px;
    font-size: 28px;
    font-weight: 600;
    color: var(--text-primary);
    margin-bottom: 8px;
    
    .el-icon {
      color: var(--accent-color);
    }
  }
  
  .page-desc {
    color: var(--text-secondary);
    font-size: 15px;
  }
}

.sync-container {
  display: grid;
  grid-template-columns: 1fr 360px;
  gap: 24px;
  
  @media (max-width: 1200px) {
    grid-template-columns: 1fr;
  }
}

.sync-card, .history-card {
  height: fit-content;
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
  
  .header-left {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  
  .el-icon {
    color: var(--primary-color);
  }
}

.loading-history {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 40px 20px;
  color: var(--text-muted);
  
  .el-icon {
    font-size: 24px;
  }
}

.history-list {
  max-height: 500px;
  overflow-y: auto;
}

.sync-form {
  .el-select {
    width: 100%;
  }
  
  .el-input {
    width: 100%;
  }
}

.pod-option {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.file-uploader {
  width: 100%;
  
  :deep(.el-upload-dragger) {
    width: 100%;
    padding: 40px 20px;
  }
}

.upload-content {
  text-align: center;
  
  .upload-icon {
    font-size: 48px;
    color: var(--primary-color);
    margin-bottom: 12px;
  }
  
  .upload-text {
    color: var(--text-secondary);
    font-size: 14px;
    margin-bottom: 8px;
    
    em {
      color: var(--primary-color);
      font-style: normal;
    }
  }
  
  .upload-hint {
    color: var(--text-muted);
    font-size: 12px;
  }
}

.history-item {
  padding: 16px;
  background: var(--bg-tertiary);
  border-radius: 8px;
  border-left: 3px solid var(--border-color);
  
  & + & {
    margin-top: 12px;
  }
  
  &.success {
    border-left-color: var(--success-color);
  }
  
  &.failed {
    border-left-color: var(--error-color);
  }
}

.history-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.history-file {
  font-family: var(--font-mono);
  font-size: 13px;
  color: var(--text-primary);
}

.history-meta {
  display: flex;
  gap: 8px;
  font-size: 12px;
  color: var(--text-muted);
}

.history-message {
  margin-top: 10px;
  padding: 10px;
  background: var(--bg-secondary);
  border-radius: 6px;
  font-size: 12px;
  color: var(--text-secondary);
  font-family: var(--font-mono);
  word-break: break-all;
}

.empty-history {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 40px 20px;
  color: var(--text-muted);
  
  .el-icon {
    font-size: 32px;
  }
}
</style>

