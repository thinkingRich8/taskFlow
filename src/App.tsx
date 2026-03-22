import { useState, useCallback } from 'react'
import { nanoid } from 'nanoid'
import dayjs from 'dayjs'
import type { Task, Status } from './types'
import { Header } from './components/Header'
import { Board } from './components/Board'
import { TaskModal } from './components/TaskModal'

const STORAGE_KEY = 'taskflow_tasks'

function loadTasks(): Task[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? JSON.parse(raw) : getInitialTasks()
  } catch {
    return getInitialTasks()
  }
}

function getInitialTasks(): Task[] {
  return [
    {
      id: nanoid(),
      title: '研究竞品设计方案',
      description: '整理三款主流任务管理应用的 UX 报告',
      priority: 'high',
      status: 'todo',
      tags: ['设计', '调研'],
      createdAt: dayjs().subtract(2, 'day').toISOString(),
    },
    {
      id: nanoid(),
      title: '搭建前端项目结构',
      description: '使用 Vite + React + TypeScript 初始化项目',
      priority: 'medium',
      status: 'inprogress',
      tags: ['前端', '架构'],
      createdAt: dayjs().subtract(1, 'day').toISOString(),
    },
    {
      id: nanoid(),
      title: '确认色彩设计系统',
      description: '与设计师对齐主色调与状态色',
      priority: 'low',
      status: 'done',
      tags: ['设计'],
      createdAt: dayjs().subtract(3, 'day').toISOString(),
    },
  ]
}

function saveTasks(tasks: Task[]) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(tasks))
}

export type ModalMode = { type: 'create'; defaultStatus?: Status } | { type: 'edit'; task: Task }

export default function App() {
  const [tasks, setTasks] = useState<Task[]>(loadTasks)
  const [modal, setModal] = useState<ModalMode | null>(null)

  const updateTasks = useCallback((next: Task[]) => {
    setTasks(next)
    saveTasks(next)
  }, [])

  const handleCreate = useCallback((defaultStatus?: Status) => {
    setModal({ type: 'create', defaultStatus })
  }, [])

  const handleEdit = useCallback((task: Task) => {
    setModal({ type: 'edit', task })
  }, [])

  const handleDelete = useCallback((id: string) => {
    updateTasks(tasks.filter(t => t.id !== id))
  }, [tasks, updateTasks])

  const handleStatusChange = useCallback((id: string, status: Status) => {
    updateTasks(tasks.map(t => t.id === id ? { ...t, status } : t))
  }, [tasks, updateTasks])

  const handleSave = useCallback((data: Omit<Task, 'id' | 'createdAt'>, id?: string) => {
    if (id) {
      updateTasks(tasks.map(t => t.id === id ? { ...t, ...data } : t))
    } else {
      const newTask: Task = {
        ...data,
        id: nanoid(),
        createdAt: dayjs().toISOString(),
      }
      updateTasks([newTask, ...tasks])
    }
    setModal(null)
  }, [tasks, updateTasks])

  return (
    <div style={{ minHeight: '100vh', display: 'flex', flexDirection: 'column' }}>
      <Header onCreateTask={() => handleCreate()} />
      <Board
        tasks={tasks}
        onEdit={handleEdit}
        onDelete={handleDelete}
        onStatusChange={handleStatusChange}
        onCreateInColumn={handleCreate}
      />
      {modal && (
        <TaskModal
          mode={modal}
          onSave={handleSave}
          onClose={() => setModal(null)}
        />
      )}
    </div>
  )
}
