import { useState, useEffect, useCallback } from 'react'
import dayjs from 'dayjs'
import type { Task, Status, Priority } from '../types'
import styles from './TaskDetail.module.css'

dayjs.locale('zh-cn')

const PRIORITY_LABEL: Record<Priority, string> = { high: '高', medium: '中', low: '低' }
const STATUS_LABEL: Record<Status, string> = { todo: '待办', inprogress: '处理中', done: '已完成' }
const PRIORITY_COLOR: Record<Priority, string> = {
  high: 'var(--priority-high)',
  medium: 'var(--priority-medium)',
  low: 'var(--priority-low)',
}
const STATUS_COLOR: Record<Status, string> = {
  todo: 'var(--todo-main)',
  inprogress: 'var(--inprogress-main)',
  done: 'var(--done-main)',
}
const STATUS_BG: Record<Status, string> = {
  todo: 'var(--todo-bg)',
  inprogress: 'var(--inprogress-bg)',
  done: 'var(--done-bg)',
}
const STATUS_TEXT: Record<Status, string> = {
  todo: 'var(--todo-text)',
  inprogress: 'var(--inprogress-text)',
  done: 'var(--done-text)',
}

interface TaskDetailProps {
  task: Task
  onClose: () => void
  onEdit: (task: Task) => void
}

export function TaskDetail({ task, onClose, onEdit }: TaskDetailProps) {
  const [lightboxSrc, setLightboxSrc] = useState<string | null>(null)

  const handleKeyDown = useCallback((e: KeyboardEvent) => {
    if (e.key === 'Escape') {
      if (lightboxSrc) {
        setLightboxSrc(null)
      } else {
        onClose()
      }
    }
  }, [lightboxSrc, onClose])

  useEffect(() => {
    document.addEventListener('keydown', handleKeyDown)
    return () => document.removeEventListener('keydown', handleKeyDown)
  }, [handleKeyDown])

  return (
    <>
      {/* Backdrop */}
      <div className={styles.backdrop} onClick={onClose} />

      {/* Drawer */}
      <aside className={styles.drawer}>
        <div className={styles.header}>
          <div className={styles.badges}>
            <span
              className={styles.priorityBadge}
              style={{ color: PRIORITY_COLOR[task.priority], borderColor: PRIORITY_COLOR[task.priority] }}
            >
              {PRIORITY_LABEL[task.priority]}优先级
            </span>
            <span
              className={styles.statusBadge}
              style={{ background: STATUS_BG[task.status], color: STATUS_TEXT[task.status] }}
            >
              <span className={styles.statusDot} style={{ background: STATUS_COLOR[task.status] }} />
              {STATUS_LABEL[task.status]}
            </span>
          </div>
          <div className={styles.headerActions}>
            <button className={styles.editBtn} onClick={() => onEdit(task)}>编辑</button>
            <button className={styles.closeBtn} onClick={onClose}>✕</button>
          </div>
        </div>

        <div className={styles.body}>
          <h2 className={styles.title}>{task.title}</h2>

          <div className={styles.meta}>
            <span>创建于 {dayjs(task.createdAt).format('YYYY-MM-DD HH:mm')}</span>
            {task.updatedAt !== task.createdAt && (
              <span>更新于 {dayjs(task.updatedAt).format('YYYY-MM-DD HH:mm')}</span>
            )}
          </div>

          {task.description && (
            <div className={styles.section}>
              <div className={styles.sectionLabel}>描述</div>
              <p className={styles.description}>{task.description}</p>
            </div>
          )}

          {task.tags.length > 0 && (
            <div className={styles.section}>
              <div className={styles.sectionLabel}>标签</div>
              <div className={styles.tags}>
                {task.tags.map(tag => (
                  <span key={tag} className={styles.tag}>{tag}</span>
                ))}
              </div>
            </div>
          )}

          {task.images.length > 0 && (
            <div className={styles.section}>
              <div className={styles.sectionLabel}>附件图片 <span className={styles.hint}>双击放大</span></div>
              <div className={styles.imageGrid}>
                {task.images.map((src, i) => (
                  <img
                    key={i}
                    src={src}
                    alt={`附件 ${i + 1}`}
                    className={styles.imageThumb}
                    onDoubleClick={() => setLightboxSrc(src)}
                  />
                ))}
              </div>
            </div>
          )}
        </div>
      </aside>

      {/* Lightbox */}
      {lightboxSrc && (
        <div className={styles.lightbox} onClick={() => setLightboxSrc(null)}>
          <div className={styles.lightboxInner} onClick={e => e.stopPropagation()}>
            <button className={styles.lightboxClose} onClick={() => setLightboxSrc(null)}>✕</button>
            <img src={lightboxSrc} alt="放大图片" className={styles.lightboxImg} />
          </div>
        </div>
      )}
    </>
  )
}
