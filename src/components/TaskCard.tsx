import { useState } from 'react'
import { useDraggable } from '@dnd-kit/core'
import { CSS } from '@dnd-kit/utilities'
import dayjs from 'dayjs'
import relativeTime from 'dayjs/plugin/relativeTime'
import 'dayjs/locale/zh-cn'
import type { Task, Status, Priority } from '../types'
import styles from './TaskCard.module.css'

dayjs.extend(relativeTime)
dayjs.locale('zh-cn')

const PRIORITY_LABEL: Record<Priority, string> = {
  high: '高',
  medium: '中',
  low: '低',
}

const NEXT_STATUS: Record<Status, Status> = {
  todo: 'inprogress',
  inprogress: 'done',
  done: 'todo',
}

const NEXT_STATUS_LABEL: Record<Status, string> = {
  todo: '开始处理',
  inprogress: '标记完成',
  done: '重置待办',
}

interface TaskCardProps {
  task: Task
  onEdit: (task: Task) => void
  onDelete: (id: string) => void
  onStatusChange: (id: string, status: Status) => void
  onView?: (task: Task) => void
  isDragging?: boolean
}

export function TaskCard({ task, onEdit, onDelete, onStatusChange, onView, isDragging }: TaskCardProps) {
  const [confirming, setConfirming] = useState(false)

  const { attributes, listeners, setNodeRef, transform } = useDraggable({ id: task.id })

  const style = {
    transform: CSS.Translate.toString(transform),
    opacity: isDragging ? 0.5 : 1,
  }

  const priorityVar = `var(--priority-${task.priority})`

  function handleDeleteClick(e: React.MouseEvent) {
    e.stopPropagation()
    setConfirming(true)
  }

  function handleConfirmDelete(e: React.MouseEvent) {
    e.stopPropagation()
    onDelete(task.id)
  }

  function handleCancelDelete(e: React.MouseEvent) {
    e.stopPropagation()
    setConfirming(false)
  }

  return (
    <div
      ref={setNodeRef}
      className={`${styles.card} ${styles[`status_${task.status}`]}`}
      style={style}
      {...attributes}
    >
      {/* Priority bar */}
      <div className={styles.priorityBar} style={{ background: priorityVar }} />

      <div className={styles.body} {...listeners} onClick={() => onView?.(task)}>
        <div className={styles.topRow}>
          <span
            className={styles.priorityBadge}
            style={{ color: priorityVar, borderColor: priorityVar }}
          >
            {PRIORITY_LABEL[task.priority]}优先
          </span>
          <span className={styles.time}>{dayjs(task.createdAt).fromNow()}</span>
        </div>

        <h3 className={styles.title}>{task.title}</h3>

        {task.description && (
          <p className={styles.desc}>{task.description}</p>
        )}

        {task.images?.length > 0 && (
          <div className={styles.images}>
            {task.images.slice(0, 3).map((url, idx) => (
              <img key={`${url}_${idx}`} src={url} alt="任务图片" className={styles.imageThumb} />
            ))}
            {task.images.length > 3 && (
              <span className={styles.moreImages}>+{task.images.length - 3}</span>
            )}
          </div>
        )}

        {task.tags.length > 0 && (
          <div className={styles.tags}>
            {task.tags.map(tag => (
              <span key={tag} className={styles.tag}>{tag}</span>
            ))}
          </div>
        )}
      </div>

      <div className={styles.footer}>
        {confirming ? (
          <div className={styles.confirmRow}>
            <span className={styles.confirmText}>确定删除？</span>
            <button className={styles.cancelBtn} onClick={handleCancelDelete}>取消</button>
            <button className={styles.deleteConfirmBtn} onClick={handleConfirmDelete}>删除</button>
          </div>
        ) : (
          <div className={styles.actions}>
            <button
              className={styles.nextStatusBtn}
              onClick={(e) => { e.stopPropagation(); onStatusChange(task.id, NEXT_STATUS[task.status]) }}
            >
              {NEXT_STATUS_LABEL[task.status]}
            </button>
            <div className={styles.iconBtns}>
              <button
                className={styles.iconBtn}
                onClick={(e) => { e.stopPropagation(); onEdit(task) }}
                title="编辑"
              >
                ✎
              </button>
              <button
                className={styles.iconBtn}
                onClick={handleDeleteClick}
                title="删除"
              >
                ✕
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  )
}
