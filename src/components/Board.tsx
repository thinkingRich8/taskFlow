import {
  DndContext,
  DragEndEvent,
  DragOverlay,
  DragStartEvent,
  PointerSensor,
  useSensor,
  useSensors,
} from '@dnd-kit/core'
import { useState } from 'react'
import type { Task, Status } from '../types'
import { Column } from './Column'
import { TaskCard } from './TaskCard'
import styles from './Board.module.css'

const COLUMNS: { id: Status; label: string }[] = [
  { id: 'todo', label: '待办' },
  { id: 'inprogress', label: '处理中' },
  { id: 'done', label: '已完成' },
]

interface BoardProps {
  tasks: Task[]
  onEdit: (task: Task) => void
  onDelete: (id: string) => void
  onStatusChange: (id: string, status: Status) => void
  onCreateInColumn: (status: Status) => void
  onView: (task: Task) => void
}

export function Board({ tasks, onEdit, onDelete, onStatusChange, onCreateInColumn, onView }: BoardProps) {
  const [activeId, setActiveId] = useState<string | null>(null)

  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 8 } })
  )

  const activeTask = activeId ? tasks.find(t => t.id === activeId) : null

  function handleDragStart(event: DragStartEvent) {
    setActiveId(event.active.id as string)
  }

  function handleDragEnd(event: DragEndEvent) {
    const { active, over } = event
    setActiveId(null)
    if (!over) return

    const overId = over.id as string
    const overIsColumn = COLUMNS.some(c => c.id === overId)

    if (overIsColumn) {
      onStatusChange(active.id as string, overId as Status)
    } else {
      // dropped over another card — move to that card's column
      const overTask = tasks.find(t => t.id === overId)
      if (overTask && overTask.status !== tasks.find(t => t.id === active.id)?.status) {
        onStatusChange(active.id as string, overTask.status)
      }
    }
  }

  return (
    <DndContext sensors={sensors} onDragStart={handleDragStart} onDragEnd={handleDragEnd}>
      <main className={styles.board}>
        <div className={styles.columns}>
          {COLUMNS.map((col, idx) => (
            <Column
              key={col.id}
              column={col}
              tasks={tasks.filter(t => t.status === col.id)}
              animationDelay={idx * 80}
              onEdit={onEdit}
              onDelete={onDelete}
              onStatusChange={onStatusChange}
              onCreateTask={() => onCreateInColumn(col.id)}
              onView={onView}
            />
          ))}
        </div>
      </main>
      <DragOverlay>
        {activeTask && (
          <TaskCard
            task={activeTask}
            onEdit={() => {}}
            onDelete={() => {}}
            onStatusChange={() => {}}
            isDragging
          />
        )}
      </DragOverlay>
    </DndContext>
  )
}
