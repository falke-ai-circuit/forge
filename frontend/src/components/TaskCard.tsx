import { Draggable } from '@hello-pangea/dnd';
import { X, GripVertical, Calendar, User } from 'lucide-react';
import { useTheme } from '../theme/ThemeProvider';
import type { Task } from '../types';

interface TaskCardProps {
  task: Task;
  index: number;
  onDelete: (taskId: string) => void;
}

const priorityLabels: Record<number, string> = {
  0: 'Low',
  1: 'Medium',
  2: 'High',
  3: 'Critical',
};

const priorityColors: Record<number, string> = {
  0: '#666666',
  1: '#3b82f6',
  2: '#f97316',
  3: '#ff0040',
};

export function TaskCard({ task, index, onDelete }: TaskCardProps) {
  const { colors } = useTheme();

  const formatDate = (dateStr?: string) => {
    if (!dateStr) return null;
    const date = new Date(dateStr);
    return date.toLocaleDateString();
  };

  return (
    <Draggable draggableId={task.id} index={index}>
      {(provided, snapshot) => (
        <div
          ref={provided.innerRef}
          {...provided.draggableProps}
          style={{
            ...provided.draggableProps.style,
            background: snapshot.isDragging ? '#1a1a1a' : 'var(--surface-elevated)',
            border: snapshot.isDragging ? '1px solid #ff0040' : '1px solid var(--border)',
            borderRadius: '4px',
            padding: '0.75rem',
            marginBottom: '0.5rem',
            cursor: snapshot.isDragging ? 'grabbing' : 'grab',
            boxShadow: snapshot.isDragging ? '0 4px 12px rgba(0,0,0,0.3)' : undefined,
          }}
        >
          <div style={{ display: 'flex', alignItems: 'flex-start', gap: '0.5rem' }}>
            <div {...provided.dragHandleProps} style={{ marginTop: '2px' }}>
              <GripVertical size={14} color={colors.textMuted} />
            </div>
            <div style={{ flex: 1 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                <span style={{ color: colors.text, fontSize: '0.875rem', lineHeight: 1.4 }}>
                  {task.title}
                </span>
                <button
                  onClick={() => onDelete(task.id)}
                  style={{
                    background: 'transparent',
                    border: 'none',
                    color: colors.textMuted,
                    cursor: 'pointer',
                    padding: '0.125rem',
                    marginLeft: '0.5rem',
                  }}
                >
                  <X size={14} />
                </button>
              </div>

              {task.description && (
                <p
                  style={{
                    color: colors.textSecondary,
                    fontSize: '0.75rem',
                    marginTop: '0.25rem',
                    lineHeight: 1.4,
                  }}
                >
                  {task.description.slice(0, 100)}{task.description.length > 100 && '...'}
                </p>
              )}

              <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginTop: '0.5rem', flexWrap: 'wrap' }}>
                <div
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: '0.25rem',
                    padding: '0.125rem 0.5rem',
                    background: `${priorityColors[task.priority] || priorityColors[0]}20`,
                    borderRadius: '4px',
                  }}
                >
                  <div
                    style={{
                      width: '6px',
                      height: '6px',
                      borderRadius: '50%',
                      background: priorityColors[task.priority] || priorityColors[0],
                    }}
                  />
                  <span style={{ color: priorityColors[task.priority] || priorityColors[0], fontSize: '0.75rem' }}>
                    {priorityLabels[task.priority] || priorityLabels[0]}
                  </span>
                </div>

                {task.dueDate && (
                  <div style={{ display: 'flex', alignItems: 'center', gap: '0.25rem', color: colors.textMuted }}>
                    <Calendar size={12} />
                    <span style={{ fontSize: '0.75rem' }}>{formatDate(task.dueDate)}</span>
                  </div>
                )}

                {task.assigneeId && (
                  <div style={{ display: 'flex', alignItems: 'center', gap: '0.25rem', color: colors.textMuted }}>
                    <User size={12} />
                    <span style={{ fontSize: '0.75rem' }}>Assigned</span>
                  </div>
                )}
              </div>
            </div>
          </div>
        </div>
      )}
    </Draggable>
  );
}
