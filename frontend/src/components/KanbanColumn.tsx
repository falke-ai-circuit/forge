import { Droppable } from '@hello-pangea/dnd';
import { Plus } from 'lucide-react';
import { useTheme } from '../theme/ThemeProvider';
import { TaskCard } from './TaskCard';
import type { Task, KanbanColumn as KanbanColumnType } from '../types';

interface KanbanColumnProps {
  column: KanbanColumnType;
  tasks: Task[];
  onAddTask: (columnId: string) => void;
  onDeleteTask: (taskId: string) => void;
}

export function KanbanColumn({ column, tasks, onAddTask, onDeleteTask }: KanbanColumnProps) {
  const { colors } = useTheme();

  const sortedTasks = [...tasks].sort((a, b) => a.position - b.position);

  return (
    <div
      style={{
        minWidth: '280px',
        maxWidth: '280px',
        background: 'var(--surface)',
        border: '1px solid var(--border)',
        borderRadius: '8px',
        display: 'flex',
        flexDirection: 'column',
        maxHeight: 'calc(100vh - 200px)',
      }}
    >
      <div
        style={{
          padding: '0.75rem 1rem',
          borderBottom: '1px solid var(--border)',
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
        }}
      >
        <span style={{ fontWeight: 600, color: colors.text }}>{column.name}</span>
        <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
          <span style={{ color: colors.textMuted, fontSize: '0.75rem' }}>{tasks.length}</span>
          <button
            onClick={() => onAddTask(column.id)}
            style={{
              background: 'transparent',
              border: 'none',
              color: colors.textMuted,
              cursor: 'pointer',
              padding: '0.25rem',
              display: 'flex',
              alignItems: 'center',
            }}
          >
            <Plus size={16} />
          </button>
        </div>
      </div>

      <Droppable droppableId={column.id}>
        {(provided, snapshot) => (
          <div
            ref={provided.innerRef}
            {...provided.droppableProps}
            style={{
              padding: '0.5rem',
              flex: 1,
              overflowY: 'auto',
              minHeight: '100px',
              background: snapshot.isDraggingOver ? 'rgba(255, 0, 64, 0.05)' : undefined,
              transition: 'background 0.2s',
            }}
          >
            {sortedTasks.map((task, index) => (
              <TaskCard
                key={task.id}
                task={task}
                index={index}
                onDelete={onDeleteTask}
              />
            ))}
            {provided.placeholder}
          </div>
        )}
      </Droppable>
    </div>
  );
}
