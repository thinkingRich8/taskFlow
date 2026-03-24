export type Priority = 'high' | 'medium' | 'low'
export type Status = 'todo' | 'inprogress' | 'done'

export interface Task {
  id: string
  title: string
  description: string
  priority: Priority
  status: Status
  tags: string[]
  images: string[]
  createdAt: string
  updatedAt: string
}
