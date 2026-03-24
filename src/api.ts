import type { Status, Task } from './types'

const API_BASE = '/api'

type TaskInput = Omit<Task, 'id' | 'createdAt' | 'updatedAt'>

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers ?? {}),
    },
    ...init,
  })

  if (!res.ok) {
    let message = '请求失败'
    try {
      const data = await res.json()
      message = data.error || message
    } catch {
      // ignore
    }
    throw new Error(message)
  }

  if (res.status === 204) {
    return undefined as T
  }

  return res.json() as Promise<T>
}

export function getTasks() {
  return request<Task[]>(`${API_BASE}/tasks`)
}

export function createTask(data: TaskInput) {
  return request<Task>(`${API_BASE}/tasks`, {
    method: 'POST',
    body: JSON.stringify(data),
  })
}

export function updateTask(id: string, data: TaskInput) {
  return request<Task>(`${API_BASE}/tasks/${id}`, {
    method: 'PUT',
    body: JSON.stringify(data),
  })
}

export function deleteTask(id: string) {
  return request<void>(`${API_BASE}/tasks/${id}`, {
    method: 'DELETE',
  })
}

export function updateTaskStatus(id: string, status: Status) {
  return request<Task>(`${API_BASE}/tasks/${id}/status`, {
    method: 'PATCH',
    body: JSON.stringify({ status }),
  })
}

export async function uploadImageFile(file: File) {
  const formData = new FormData()
  formData.append('file', file)

  const res = await fetch(`${API_BASE}/upload`, {
    method: 'POST',
    body: formData,
  })

  if (!res.ok) {
    let message = '上传失败'
    try {
      const data = await res.json()
      message = data.error || message
    } catch {
      // ignore
    }
    throw new Error(message)
  }

  const data = await res.json() as { url: string }
  return data.url
}

export async function uploadImageBase64(dataURL: string) {
  return request<{ url: string }>(`${API_BASE}/upload/base64`, {
    method: 'POST',
    body: JSON.stringify({ dataURL }),
  })
}
