export interface Site {
  id: number
  ip: string
  name: string
}

export interface Task {
  id: number
  version: string
  flag: number
  create_time: string
}

export interface Issue {
  id: number
  parent_id: number
  flag: number
  log: string
  site_ip: string
}

export const TaskFlagMap: Record<number, { label: string; type: string }> = {
  0: { label: '进行中', type: 'warning' },
  1: { label: '已完成', type: 'success' }
}

export const IssueFlagMap: Record<number, { label: string; type: string }> = {
  0: { label: '未下发', type: 'info' },
  1: { label: '待下发', type: 'warning' },
  2: { label: '已下发', type: '' },
  3: { label: '成功', type: 'success' },
  4: { label: '失败', type: 'danger' }
}
