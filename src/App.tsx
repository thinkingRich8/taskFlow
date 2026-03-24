import { useState, useCallback, useEffect, useRef } from 'react'
import type { Task, Status } from './types'
import { Header } from './components/Header'
import { Board } from './components/Board'
import { TaskModal } from './components/TaskModal'
import { TaskDetail } from './components/TaskDetail'
import {
  createTask,
  deleteTask,
  getTasks,
  updateTask,
  updateTaskStatus,
} from './api'

export type ModalMode = { type: 'create'; defaultStatus?: Status } | { type: 'edit'; task: Task }

export default function App() {
  const [tasks, setTasks] = useState<Task[]>([])
  const [modal, setModal] = useState<ModalMode | null>(null)
  const [detailTask, setDetailTask] = useState<Task | null>(null)
  const [toast, setToast] = useState<string | null>(null)
  const toastTimerRef = useRef<number | null>(null)

  const showToast = useCallback((message: string) => {
    setToast(message)
    if (toastTimerRef.current) {
      window.clearTimeout(toastTimerRef.current)
    }
    toastTimerRef.current = window.setTimeout(() => setToast(null), 2200)
  }, [])

  const loadTasks = useCallback(async () => {
    try {
      const data = await getTasks()
      setTasks(data)
    } catch {
      showToast('加载任务失败，请检查后端服务')
    }
  }, [showToast])

  useEffect(() => {
    loadTasks()
  }, [loadTasks])

  useEffect(() => {
    const source = new EventSource('/api/events')

    const onUpdated = async () => {
      await loadTasks()
      showToast('任务列表有更新，已刷新')
    }

    source.addEventListener('task_created', onUpdated)
    source.addEventListener('task_updated', onUpdated)
    source.addEventListener('task_deleted', onUpdated)

    source.onerror = () => {
      source.close()
      setTimeout(() => {
        loadTasks()
      }, 1200)
    }

    return () => {
      source.removeEventListener('task_created', onUpdated)
      source.removeEventListener('task_updated', onUpdated)
      source.removeEventListener('task_deleted', onUpdated)
      source.close()
    }
  }, [loadTasks, showToast])

  useEffect(() => {
    return () => {
      if (toastTimerRef.current) {
        window.clearTimeout(toastTimerRef.current)
      }
    }
  }, [])

  const handleCreate = useCallback((defaultStatus?: Status) => {
    setModal({ type: 'create', defaultStatus })
  }, [])

  const handleEdit = useCallback((task: Task) => {
    setModal({ type: 'edit', task })
  }, [])

  const handleDelete = useCallback(async (id: string) => {
    try {
      await deleteTask(id)
      setTasks(prev => prev.filter(t => t.id !== id))
    } catch {
      showToast('删除失败，请稍后重试')
    }
  }, [showToast])

  const handleStatusChange = useCallback(async (id: string, status: Status) => {
    try {
      const task = await updateTaskStatus(id, status)
      setTasks(prev => prev.map(t => (t.id === id ? task : t)))
    } catch {
      showToast('状态更新失败，请稍后重试')
    }
  }, [showToast])

  const handleSave = useCallback(async (data: Omit<Task, 'id' | 'createdAt' | 'updatedAt'>, id?: string) => {
    try {
      if (id) {
        const updated = await updateTask(id, data)
        setTasks(prev => prev.map(t => (t.id === id ? updated : t)))
      } else {
        const created = await createTask(data)
        setTasks(prev => [created, ...prev])
      }
      setModal(null)
    } catch {
      showToast('保存失败，请稍后重试')
    }
  }, [showToast])

  return (
    <div style={{ minHeight: '100vh', display: 'flex', flexDirection: 'column', position: 'relative' }}>
      <Header onCreateTask={() => handleCreate()} />
      <Board
        tasks={tasks}
        onEdit={handleEdit}
        onDelete={handleDelete}
        onStatusChange={handleStatusChange}
        onCreateInColumn={handleCreate}
        onView={setDetailTask}
      />
      {detailTask && (
        <TaskDetail
          task={detailTask}
          onClose={() => setDetailTask(null)}
          onEdit={(task) => { setDetailTask(null); handleEdit(task) }}
        />
      )}
      {modal && (
        <TaskModal
          mode={modal}
          onSave={handleSave}
          onClose={() => setModal(null)}
        />
      )}
      {toast && (
        <div style={{
          position: 'fixed',
          right: 20,
          bottom: 20,
          background: '#1A1A1A',
          color: '#fff',
          padding: '10px 14px',
          borderRadius: 8,
          fontSize: 13,
          zIndex: 999,
          boxShadow: '0 6px 22px rgba(0,0,0,0.2)',
        }}>
          {toast}
        </div>
      )}
    </div>
  )
}
