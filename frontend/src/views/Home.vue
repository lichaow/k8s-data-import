<template>
  <div class="home-view">
    <div class="page-header">
      <h1 class="page-title">
        <el-icon><Cpu /></el-icon>
        K8s 资源浏览器
      </h1>
      <p class="page-desc">浏览集群中的命名空间、Deployment 和 Pod 资源</p>
    </div>

    <div class="selector-panel">
      <div class="selector-item">
        <label class="selector-label">选择命名空间</label>
        <el-select
          v-model="selectedNs"
          placeholder="请选择命名空间"
          filterable
          @change="handleNamespaceChange"
          :loading="k8sStore.loading"
        >
          <el-option
            v-for="ns in k8sStore.namespaces"
            :key="ns.name"
            :label="ns.name"
            :value="ns.name"
          >
            <div class="ns-option">
              <span>{{ ns.name }}</span>
              <el-tag size="small" :type="ns.status === 'Active' ? 'success' : 'warning'">
                {{ ns.status }}
              </el-tag>
            </div>
          </el-option>
        </el-select>
      </div>

      <div class="selector-item">
        <label class="selector-label">选择 Deployment</label>
        <el-select
          v-model="selectedDeploy"
          placeholder="请选择 Deployment"
          filterable
          :disabled="!selectedNs"
          @change="handleDeploymentChange"
          :loading="k8sStore.loading"
        >
          <el-option
            v-for="deploy in k8sStore.deployments"
            :key="deploy.name"
            :label="deploy.name"
            :value="deploy.name"
          >
            <div class="deploy-option">
              <span>{{ deploy.name }}</span>
              <el-tag size="small" :type="deploy.ready === deploy.replicas ? 'success' : 'warning'">
                {{ deploy.ready }}/{{ deploy.replicas }}
              </el-tag>
            </div>
          </el-option>
        </el-select>
      </div>

      <el-button type="primary" @click="refreshData" :loading="k8sStore.loading">
        <el-icon><Refresh /></el-icon>
        刷新
      </el-button>
    </div>

    <div class="pods-section" v-if="k8sStore.pods.length > 0">
      <div class="section-header">
        <h2 class="section-title">
          <el-icon><Box /></el-icon>
          Pod 列表
        </h2>
        <el-tag>共 {{ k8sStore.pods.length }} 个 Pod</el-tag>
      </div>

      <div class="pods-grid">
        <div 
          v-for="pod in k8sStore.pods" 
          :key="pod.name" 
          class="pod-card"
          :class="{ 'pod-running': pod.status === 'Running' }"
        >
          <div class="pod-header">
            <div class="pod-name">
              <el-icon><Box /></el-icon>
              {{ pod.name }}
            </div>
            <el-tag 
              size="small" 
              :type="getStatusType(pod.status)"
            >
              {{ pod.status }}
            </el-tag>
          </div>
          
          <div class="pod-info">
            <div class="info-row">
              <span class="info-label">节点:</span>
              <span class="info-value">{{ pod.node }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">IP:</span>
              <span class="info-value mono">{{ pod.ip || '-' }}</span>
            </div>
            <div class="info-row">
              <span class="info-label">创建时间:</span>
              <span class="info-value">{{ formatDate(pod.createdAt) }}</span>
            </div>
          </div>

          <div class="pod-containers">
            <div class="containers-title">容器 ({{ pod.containers.length }})</div>
            <div 
              v-for="container in pod.containers" 
              :key="container.name"
              class="container-item"
            >
              <span class="container-status" :class="{ ready: container.ready }"></span>
              <span class="container-name">{{ container.name }}</span>
            </div>
          </div>

          <div class="pod-actions">
            <el-button size="small" @click="openSyncDialog(pod)">
              <el-icon><Upload /></el-icon>
              同步文件
            </el-button>
          </div>
        </div>
      </div>
    </div>

    <div class="empty-state" v-else-if="!k8sStore.loading">
      <el-icon class="empty-icon"><DocumentCopy /></el-icon>
      <p>请选择命名空间和 Deployment 查看 Pod 列表</p>
    </div>

    <!-- 文件同步对话框 -->
    <el-dialog 
      v-model="syncDialogVisible" 
      title="同步文件到 Pod"
      width="500px"
    >
      <el-form :model="syncForm" label-width="100px">
        <el-form-item label="目标 Pod">
          <el-input v-model="syncForm.podName" disabled />
        </el-form-item>
        <el-form-item label="容器">
          <el-select v-model="syncForm.containerName" placeholder="选择容器">
            <el-option
              v-for="c in currentPodContainers"
              :key="c.name"
              :label="c.name"
              :value="c.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="目标路径">
          <el-input v-model="syncForm.destPath" placeholder="/app" />
        </el-form-item>
        <el-form-item label="API 端点">
          <el-input 
            v-model="syncForm.apiEndpoint" 
            placeholder="http://localhost:20255/inApi/v1/class-tag/upload" 
          />
        </el-form-item>
        <el-form-item label="选择文件">
          <el-upload
            ref="uploadRef"
            :auto-upload="false"
            :limit="1"
            :on-change="handleFileChange"
            drag
          >
            <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
            <div class="el-upload__text">
              拖拽文件到此处或 <em>点击上传</em>
            </div>
          </el-upload>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="syncDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSync" :loading="syncing">
          开始同步
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useK8sStore } from '../store/k8s'
import { syncFileToPod } from '../api/k8s'
import { ElMessage } from 'element-plus'

const k8sStore = useK8sStore()

const selectedNs = ref('')
const selectedDeploy = ref('')
const syncDialogVisible = ref(false)
const syncing = ref(false)
const currentPod = ref(null)
const uploadRef = ref(null)
const selectedFile = ref(null)

const syncForm = ref({
  podName: '',
  containerName: '',
  destPath: '/app',
  apiEndpoint: 'http://localhost:20255/inApi/v1/class-tag/upload'
})

const currentPodContainers = computed(() => {
  return currentPod.value?.containers || []
})

onMounted(async () => {
  try {
    await k8sStore.fetchNamespaces()
  } catch (error) {
    ElMessage.error('获取命名空间失败')
  }
})

const handleNamespaceChange = async (ns) => {
  selectedDeploy.value = ''
  if (ns) {
    try {
      await k8sStore.fetchDeployments(ns)
    } catch (error) {
      ElMessage.error('获取 Deployment 失败')
    }
  }
}

const handleDeploymentChange = async (deploy) => {
  if (selectedNs.value && deploy) {
    try {
      await k8sStore.fetchPods(selectedNs.value, deploy)
    } catch (error) {
      ElMessage.error('获取 Pod 失败')
    }
  }
}

const refreshData = async () => {
  if (selectedNs.value && selectedDeploy.value) {
    await k8sStore.fetchPods(selectedNs.value, selectedDeploy.value)
  } else if (selectedNs.value) {
    await k8sStore.fetchDeployments(selectedNs.value)
  } else {
    await k8sStore.fetchNamespaces()
  }
}

const getStatusType = (status) => {
  switch (status) {
    case 'Running': return 'success'
    case 'Pending': return 'warning'
    case 'Failed': return 'danger'
    default: return 'info'
  }
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN')
}

const openSyncDialog = (pod) => {
  currentPod.value = pod
  syncForm.value.podName = pod.name
  syncForm.value.containerName = pod.containers[0]?.name || ''
  syncDialogVisible.value = true
  selectedFile.value = null
}

const handleFileChange = (file) => {
  selectedFile.value = file.raw
}

const handleSync = async () => {
  if (!selectedFile.value) {
    ElMessage.warning('请选择要上传的文件')
    return
  }

  syncing.value = true
  try {
    const formData = new FormData()
    formData.append('namespace', selectedNs.value)
    formData.append('podName', syncForm.value.podName)
    formData.append('containerName', syncForm.value.containerName)
    formData.append('destPath', syncForm.value.destPath)
    formData.append('apiEndpoint', syncForm.value.apiEndpoint)
    formData.append('file', selectedFile.value)

    await syncFileToPod(formData)
    ElMessage.success('文件同步成功')
    syncDialogVisible.value = false
  } catch (error) {
    ElMessage.error('文件同步失败: ' + error.message)
  } finally {
    syncing.value = false
  }
}
</script>

<style lang="scss" scoped>
.home-view {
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
      color: var(--primary-color);
    }
  }
  
  .page-desc {
    color: var(--text-secondary);
    font-size: 15px;
  }
}

.selector-panel {
  display: flex;
  align-items: flex-end;
  gap: 24px;
  padding: 24px;
  background: var(--bg-secondary);
  border-radius: 12px;
  border: 1px solid var(--border-color);
  margin-bottom: 32px;
}

.selector-item {
  flex: 1;
  
  .selector-label {
    display: block;
    margin-bottom: 8px;
    color: var(--text-secondary);
    font-size: 13px;
    font-weight: 500;
  }
  
  .el-select {
    width: 100%;
  }
}

.ns-option, .deploy-option {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  
  .section-title {
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: 20px;
    font-weight: 600;
    color: var(--text-primary);
    
    .el-icon {
      color: var(--accent-color);
    }
  }
}

.pods-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(340px, 1fr));
  gap: 20px;
}

.pod-card {
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: 12px;
  padding: 20px;
  transition: all 0.2s ease;
  
  &:hover {
    border-color: var(--primary-color);
    box-shadow: 0 4px 20px rgba(14, 165, 233, 0.15);
  }
  
  &.pod-running {
    border-left: 3px solid var(--success-color);
  }
}

.pod-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--border-color);
}

.pod-name {
  display: flex;
  align-items: center;
  gap: 8px;
  font-family: var(--font-mono);
  font-size: 14px;
  font-weight: 500;
  color: var(--text-primary);
  
  .el-icon {
    color: var(--primary-color);
  }
}

.pod-info {
  margin-bottom: 16px;
}

.info-row {
  display: flex;
  margin-bottom: 8px;
  font-size: 13px;
  
  .info-label {
    width: 80px;
    color: var(--text-muted);
  }
  
  .info-value {
    color: var(--text-secondary);
    
    &.mono {
      font-family: var(--font-mono);
    }
  }
}

.pod-containers {
  background: var(--bg-tertiary);
  border-radius: 8px;
  padding: 12px;
  margin-bottom: 16px;
  
  .containers-title {
    font-size: 12px;
    color: var(--text-muted);
    margin-bottom: 8px;
  }
}

.container-item {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--text-secondary);
  
  & + & {
    margin-top: 6px;
  }
}

.container-status {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--error-color);
  
  &.ready {
    background: var(--success-color);
  }
}

.container-name {
  font-family: var(--font-mono);
}

.pod-actions {
  display: flex;
  justify-content: flex-end;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 80px 20px;
  color: var(--text-muted);
  
  .empty-icon {
    font-size: 64px;
    margin-bottom: 16px;
    color: var(--border-color);
  }
  
  p {
    font-size: 15px;
  }
}
</style>

