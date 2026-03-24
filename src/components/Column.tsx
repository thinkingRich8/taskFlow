import { useDroppable } from '@dnd-kit/core'
import type { Task, Status } from '../types'
import { TaskCard } from './TaskCard'
import styles from './Column.module.css'

const STATUS_META: Record<Status, { label: string; color: string; bg: string; textColor: string }> = {
  todo:       { label: '待办',   color: 'var(--todo-main)',       bg: 'var(--todo-bg)',       textColor: 'var(--todo-text)' },
  inprogress: { label: '处理中', color: 'var(--inprogress-main)', bg: 'var(--inprogress-bg)', textColor: 'var(--inprogress-text)' },
  done:       { label: '已完成', color: 'var(--done-main)',       bg: 'var(--done-bg)',       textColor: 'var(--done-text)' },
}

interface ColumnProps {
  column: { id: Status; label: string }
  tasks: Task[]
  animationDelay: number
  onEdit: (task: Task) => void
  onDelete: (id: string) => void
  onStatusChange: (id: string, status: Status) => void
  onCreateTask: () => void
  onView: (task: Task) => void
}

export function Column({ column, tasks, animationDelay, onEdit, onDelete, onStatusChange, onCreateTask, onView }: ColumnProps) {
  const { setNodeRef, isOver } = useDroppable({ id: column.id })
  const meta = STATUS_META[column.id]

  return (
    <div
      className={styles.column}
      style={{ animationDelay: `${animationDelay}ms` }}
    >
      <div className={styles.header}>
        <div className={styles.headerLeft}>
          <span className={styles.dot} style={{ background: meta.color }} />
          <h2 className={styles.title} style={{ color: meta.textColor }}>{meta.label}</h2>
          <span className={styles.count} style={{ background: meta.bg, color: meta.textColor }}>{tasks.length}</span>
        </div>
        <button className={styles.addBtn} onClick={onCreateTask} title="新建事项">
          +
        </button>
      </div>

      <div
        ref={setNodeRef}
        className={`${styles.dropZone} ${isOver ? styles.isOver : ''}`}
        style={{ borderColor: isOver ? meta.color : 'transparent' }}
      >
        {tasks.length === 0 ? (
          <div className={styles.empty} onClick={onCreateTask}>
            <span className={styles.emptyIcon}>＋</span>
            <span>点击添加事项</span>
          </div>
        ) : (
          tasks.map(task => (
            <TaskCard
              key={task.id}
              task={task}
              onEdit={onEdit}
              onDelete={onDelete}
              onStatusChange={onStatusChange}
              onView={onView}
            />
          ))
        )}
      </div>
    </div>
  )
}
