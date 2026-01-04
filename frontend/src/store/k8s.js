import { defineStore } from 'pinia'
import { ref } from 'vue'
import { getNamespaces, getDeployments, getPods } from '../api/k8s'

export const useK8sStore = defineStore('k8s', () => {
  const namespaces = ref([])
  const deployments = ref([])
  const pods = ref([])
  const selectedNamespace = ref('')
  const selectedDeployment = ref('')
  const loading = ref(false)

  // 获取命名空间
  async function fetchNamespaces() {
    loading.value = true
    try {
      namespaces.value = await getNamespaces()
    } catch (error) {
      console.error('获取命名空间失败:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 获取Deployments
  async function fetchDeployments(namespace) {
    if (!namespace) return
    loading.value = true
    try {
      deployments.value = await getDeployments(namespace)
      selectedNamespace.value = namespace
      // 清空已选择的deployment和pods
      selectedDeployment.value = ''
      pods.value = []
    } catch (error) {
      console.error('获取Deployment失败:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 获取Pods
  async function fetchPods(namespace, deployment) {
    if (!namespace || !deployment) return
    loading.value = true
    try {
      pods.value = await getPods(namespace, deployment)
      selectedDeployment.value = deployment
    } catch (error) {
      console.error('获取Pod失败:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 重置状态
  function reset() {
    namespaces.value = []
    deployments.value = []
    pods.value = []
    selectedNamespace.value = ''
    selectedDeployment.value = ''
  }

  return {
    namespaces,
    deployments,
    pods,
    selectedNamespace,
    selectedDeployment,
    loading,
    fetchNamespaces,
    fetchDeployments,
    fetchPods,
    reset
  }
})

