import axios from 'axios'
import { ElMessage } from 'element-plus'
import type { Site, Task, Issue } from '../types'

const http = axios.create({
  baseURL: '/api',
  timeout: 30000
})

http.interceptors.response.use(
  (res) => res,
  (err) => {
    const msg = err.response?.data?.error || err.message
    ElMessage.error(msg)
    return Promise.reject(err)
  }
)

export const siteApi = {
  list: () => http.get<{ data: Site[] }>('/sites').then((r) => r.data.data),
  create: (site: Partial<Site>) => http.post<{ data: Site }>('/sites', site).then((r) => r.data.data),
  update: (id: number, site: Partial<Site>) => http.put<{ data: Site }>(`/sites/${id}`, site).then((r) => r.data.data),
  remove: (id: number) => http.delete(`/sites/${id}`)
}

export const taskApi = {
  list: () => http.get<{ data: Task[] }>('/tasks').then((r) => r.data.data),
  create: (form: FormData) => http.post<{ data: Task }>('/tasks', form).then((r) => r.data.data),
  update: (id: number, flag: number) => http.put(`/tasks/${id}`, { flag }),
  remove: (id: number) => http.delete(`/tasks/${id}`)
}

export const issueApi = {
  list: (params?: { parent_id?: number; site_ip?: string }) =>
    http.get<{ data: Issue[] }>('/issues', { params }).then((r) => r.data.data),
  updateFlag: (id: number, flag: number) => http.put(`/issues/${id}/flag`, { flag }),
  getLog: (id: number) => http.get<{ data: string }>(`/issues/${id}/log`).then((r) => r.data.data)
}
