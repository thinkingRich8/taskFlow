import { useEffect, useRef, useState } from 'react'
import type { Task, Priority, Status } from '../types'
import type { ModalMode } from '../App'
import styles from './TaskModal.module.css'
import { uploadImageBase64, uploadImageFile } from '../api'

interface TaskModalProps {
  mode: ModalMode
  onSave: (data: Omit<Task, 'id' | 'createdAt' | 'updatedAt'>, id?: string) => void
  onClose: () => void
}

const PRIORITIES: { value: Priority; label: string }[] = [
  { value: 'high', label: '高' },
  { value: 'medium', label: '中' },
  { value: 'low', label: '低' },
]

const STATUSES: { value: Status; label: string }[] = [
  { value: 'todo', label: '待办' },
  { value: 'inprogress', label: '处理中' },
  { value: 'done', label: '已完成' },
]

const SUGGESTED_TAGS = ['bug', '需求']

export function TaskModal({ mode, onSave, onClose }: TaskModalProps) {
  const editing = mode.type === 'edit' ? mode.task : null
  const defaultStatus = mode.type === 'create' ? (mode.defaultStatus ?? 'todo') : (editing?.status ?? 'todo')

  const [title, setTitle] = useState(editing?.title ?? '')
  const [description, setDescription] = useState(editing?.description ?? '')
  const [priority, setPriority] = useState<Priority>(editing?.priority ?? 'medium')
  const [status, setStatus] = useState<Status>(defaultStatus)
  const [tags, setTags] = useState<string[]>(editing?.tags ?? [])
  const [tagInput, setTagInput] = useState('')
  const [images, setImages] = useState<string[]>(editing?.images ?? [])
  const [uploading, setUploading] = useState(false)
  const [uploadError, setUploadError] = useState<string>('')
  const [dragging, setDragging] = useState(false)

  const titleRef = useRef<HTMLInputElement>(null)
  const fileRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    titleRef.current?.focus()
  }, [])

  function handleTagKeyDown(e: React.KeyboardEvent<HTMLInputElement>) {
    if ((e.key === 'Enter' || e.key === ',') && tagInput.trim()) {
      e.preventDefault()
      const newTag = tagInput.trim()
      if (!tags.includes(newTag)) setTags(prev => [...prev, newTag])
      setTagInput('')
    } else if (e.key === 'Backspace' && !tagInput && tags.length > 0) {
      setTags(prev => prev.slice(0, -1))
    }
  }

  async function uploadFiles(files: FileList | File[]) {
    const fileArray = Array.from(files)
    if (fileArray.length === 0) return

    setUploading(true)
    setUploadError('')
    try {
      const uploaded = await Promise.all(fileArray.map(f => uploadImageFile(f)))
      setImages(prev => [...prev, ...uploaded])
    } catch (e) {
      setUploadError(e instanceof Error ? e.message : '上传失败')
    } finally {
      setUploading(false)
    }
  }

  async function handlePaste(e: React.ClipboardEvent<HTMLDivElement>) {
    const items = e.clipboardData?.items
    if (!items) return

    for (const item of Array.from(items)) {
      if (item.type.startsWith('image/')) {
        e.preventDefault()
        const file = item.getAsFile()
        if (file) {
          await uploadFiles([file])
          return
        }
      }
    }

    const text = e.clipboardData?.getData('text/plain')
    if (text.startsWith('data:image/')) {
      e.preventDefault()
      setUploading(true)
      try {
        const { url } = await uploadImageBase64(text)
        setImages(prev => [...prev, url])
      } catch (err) {
        setUploadError(err instanceof Error ? err.message : '上传失败')
      } finally {
        setUploading(false)
      }
    }
  }

  function handleDrop(e: React.DragEvent<HTMLDivElement>) {
    e.preventDefault()
    setDragging(false)
    if (e.dataTransfer.files && e.dataTransfer.files.length > 0) {
      uploadFiles(e.dataTransfer.files)
    }
  }

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!title.trim()) return
    onSave(
      { title: title.trim(), description: description.trim(), priority, status, tags, images },
      editing?.id
    )
  }

  function handleBackdropClick(e: React.MouseEvent) {
    if (e.target === e.currentTarget) onClose()
  }

  function addTag(tag: string) {
    if (!tags.includes(tag)) {
      setTags(prev => [...prev, tag])
    }
  }

  return (
    <div className={styles.backdrop} onClick={handleBackdropClick}>
      <div className={styles.modal} role="dialog" aria-modal>
        <div className={styles.modalHeader}>
          <h2 className={styles.modalTitle}>{editing ? '编辑事项' : '新建事项'}</h2>
          <button className={styles.closeBtn} onClick={onClose} aria-label="关闭">✕</button>
        </div>

        <form onSubmit={handleSubmit} className={styles.form}>
          <div className={styles.field}>
            <label className={styles.label}>标题 <span className={styles.required}>*</span></label>
            <input
              ref={titleRef}
              className={styles.input}
              placeholder="输入事项标题..."
              value={title}
              onChange={e => setTitle(e.target.value)}
              required
            />
          </div>

          <div className={styles.field}>
            <label className={styles.label}>描述</label>
            <textarea
              className={styles.textarea}
              placeholder="输入详细描述（选填）..."
              value={description}
              onChange={e => setDescription(e.target.value)}
              rows={3}
            />
          </div>

          <div className={styles.field}>
            <label className={styles.label}>图片（粘贴 / 拖拽 / 选择文件）</label>
            <div
              className={`${styles.uploadBox} ${dragging ? styles.uploadBoxDragging : ''}`}
              onPaste={handlePaste}
              onDragOver={(e) => {
                e.preventDefault()
                setDragging(true)
              }}
              onDragLeave={() => setDragging(false)}
              onDrop={handleDrop}
            >
              <div className={styles.uploadActions}>
                <button
                  type="button"
                  className={styles.uploadBtn}
                  onClick={() => fileRef.current?.click()}
                  disabled={uploading}
                >
                  {uploading ? '上传中...' : '选择文件'}
                </button>
                <span className={styles.uploadHint}>可直接粘贴截图或拖拽图片到这里</span>
              </div>
              <input
                ref={fileRef}
                type="file"
                accept="image/*"
                multiple
                style={{ display: 'none' }}
                onChange={(e) => {
                  if (e.target.files) uploadFiles(e.target.files)
                  e.currentTarget.value = ''
                }}
              />
              {uploadError && <div className={styles.uploadError}>{uploadError}</div>}
              {images.length > 0 && (
                <div className={styles.imageGrid}>
                  {images.map((url, idx) => (
                    <div key={`${url}_${idx}`} className={styles.imageItem}>
                      <img src={url} alt="任务图片" className={styles.imagePreview} />
                      <button
                        type="button"
                        className={styles.imageRemove}
                        onClick={() => setImages(prev => prev.filter((_, i) => i !== idx))}
                      >
                        ×
                      </button>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>

          <div className={styles.row}>
            <div className={styles.field}>
              <label className={styles.label}>优先级</label>
              <div className={styles.radioGroup}>
                {PRIORITIES.map(p => (
                  <label key={p.value} className={`${styles.radioLabel} ${priority === p.value ? styles.radioActive : ''}`}>
                    <input
                      type="radio"
                      name="priority"
                      value={p.value}
                      checked={priority === p.value}
                      onChange={() => setPriority(p.value)}
                    />
                    {p.label}
                  </label>
                ))}
              </div>
            </div>

            <div className={styles.field}>
              <label className={styles.label}>状态</label>
              <select
                className={styles.select}
                value={status}
                onChange={e => setStatus(e.target.value as Status)}
              >
                {STATUSES.map(s => (
                  <option key={s.value} value={s.value}>{s.label}</option>
                ))}
              </select>
            </div>
          </div>

          <div className={styles.field}>
            <label className={styles.label}>标签（回车添加）</label>
            <div className={styles.suggestedTags}>
              {SUGGESTED_TAGS.map(tag => (
                <button
                  key={tag}
                  type="button"
                  className={`${styles.suggestTagBtn} ${tags.includes(tag) ? styles.suggestTagBtnActive : ''}`}
                  onClick={() => addTag(tag)}
                >
                  {tag}
                </button>
              ))}
            </div>
            <div className={styles.tagBox}>
              {tags.map(tag => (
                <span key={tag} className={styles.tag}>
                  {tag}
                  <button type="button" className={styles.tagRemove} onClick={() => setTags(prev => prev.filter(t => t !== tag))}>×</button>
                </span>
              ))}
              <input
                className={styles.tagInput}
                placeholder={tags.length === 0 ? '输入标签...' : ''}
                value={tagInput}
                onChange={e => setTagInput(e.target.value)}
                onKeyDown={handleTagKeyDown}
              />
            </div>
          </div>

          <div className={styles.formFooter}>
            <button type="button" className={styles.cancelBtn} onClick={onClose}>取消</button>
            <button type="submit" className={styles.submitBtn} disabled={!title.trim() || uploading}>
              {editing ? '保存修改' : '创建事项'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
