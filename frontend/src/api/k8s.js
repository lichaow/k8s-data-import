import axios from 'axios'

const api = axios.create({
  baseURL: '/api/v1',
  timeout: 30000
})

// 响应拦截器
api.interceptors.response.use(
  response => {
    const res = response.data
    if (res.code !== 0) {
      return Promise.reject(new Error(res.message || '请求失败'))
    }
    return res.data
  },
  error => {
    console.error('API Error:', error)
    return Promise.reject(error)
  }
)

// 获取命名空间列表
export const getNamespaces = () => {
  return api.get('/namespaces')
}

// 获取Deployment列表
export const getDeployments = (namespace) => {
  return api.get(`/namespaces/${namespace}/deployments`)
}

// 获取Pod列表
export const getPods = (namespace, deployment) => {
  return api.get(`/namespaces/${namespace}/deployments/${deployment}/pods`)
}

// 同步文件到Pod
export const syncFileToPod = (formData, onUploadProgress) => {
  return api.post('/sync', formData, {
    headers: {
      'Content-Type': 'multipart/form-data'
    },
    onUploadProgress
  })
}

// 获取同步历史记录
export const getSyncHistory = () => {
  return api.get('/sync/history')
}

// 清空同步历史记录
export const clearSyncHistory = () => {
  return api.delete('/sync/history')
}

// 在Pod中执行命令
export const execInPod = (data) => {
  return api.post('/exec', data)
}

export default api

