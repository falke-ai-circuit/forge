import { useEffect, useState, useCallback } from "react";
import { DragDropContext, type DropResult } from "@hello-pangea/dnd";
import { Plus, ArrowLeft } from "lucide-react";
import { useTheme } from "../theme/ThemeProvider";
import { KanbanColumn } from "./KanbanColumn";
import { projectsApi, tasksApi } from "../services/api";
import type { Project, Task, KanbanColumn as KanbanColumnType } from "../types";

interface KanbanBoardProps {
  projectId: string;
  onBack?: () => void;
}

const defaultColumns: KanbanColumnType[] = [
  { id: "backlog", projectId: "", name: "Backlog", position: 0, createdAt: new Date().toISOString() },
  { id: "in-progress", projectId: "", name: "In Progress", position: 1, createdAt: new Date().toISOString() },
  { id: "done", projectId: "", name: "Done", position: 2, createdAt: new Date().toISOString() },
];

export function KanbanBoard({ projectId, onBack }: KanbanBoardProps) {
  const { colors } = useTheme();
  const [project, setProject] = useState<Project | null>(null);
  const [columns, setColumns] = useState<KanbanColumnType[]>(defaultColumns);
  const [tasks, setTasks] = useState<Task[]>([]);
  const [loading, setLoading] = useState(true);
  const [newTaskColumn, setNewTaskColumn] = useState<string | null>(null);
  const [newTaskTitle, setNewTaskTitle] = useState("");

  const loadData = useCallback(async () => {
    setLoading(true);
    try {
      const [projectData, tasksData] = await Promise.all([
        projectsApi.get(projectId),
        tasksApi.listByProject(projectId),
      ]);

      setProject(projectData);
      setTasks(tasksData);

      const uniqueColumns = new Map<string, KanbanColumnType>();
      tasksData.forEach((task) => {
        if (task.columnId && !uniqueColumns.has(task.columnId)) {
          uniqueColumns.set(task.columnId, {
            id: task.columnId,
            projectId,
            name: task.status === "backlog" ? "Backlog" : task.status === "done" ? "Done" : "In Progress",
            position: uniqueColumns.size,
            createdAt: new Date().toISOString(),
          });
        }
      });

      if (uniqueColumns.size > 0) {
        setColumns(Array.from(uniqueColumns.values()));
      } else {
        setColumns(defaultColumns.map(c => ({ ...c, projectId })));
      }
    } catch (error) {
      console.error("Failed to load data:", error);
    } finally {
      setLoading(false);
    }
  }, [projectId]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  const handleDragEnd = async (result: DropResult) => {
    if (!result.destination) return;

    const { source, destination, draggableId } = result;
    if (source.droppableId === destination.droppableId && source.index === destination.index) {
      return;
    }

    const task = tasks.find((t) => t.id === draggableId);
    if (!task) return;

    const newTasks = [...tasks];
    const taskIndex = newTasks.findIndex((t) => t.id === draggableId);
    if (taskIndex === -1) return;

    newTasks[taskIndex] = {
      ...newTasks[taskIndex],
      columnId: destination.droppableId,
      position: destination.index,
    };
    setTasks(newTasks);

    try {
      await tasksApi.move(draggableId, {
        columnId: destination.droppableId,
        position: destination.index,
      });
      loadData();
    } catch (error) {
      console.error("Failed to move task:", error);
      loadData();
    }
  };

  const createTask = async (columnId: string) => {
    if (!newTaskTitle.trim()) return;

    try {
      await tasksApi.create(projectId, {
        title: newTaskTitle,
        description: "",
        columnId,
        priority: 0,
      });
      setNewTaskTitle("");
      setNewTaskColumn(null);
      loadData();
    } catch (error) {
      console.error("Failed to create task:", error);
    }
  };

  const deleteTask = async (taskId: string) => {
    if (!confirm("Delete this task?")) return;
    try {
      await tasksApi.delete(taskId);
      loadData();
    } catch (error) {
      console.error("Failed to delete task:", error);
    }
  };

  const getTasksForColumn = (columnId: string) => {
    return tasks.filter((t) => t.columnId === columnId || (!t.columnId && columnId === "backlog"));
  };

  if (loading) {
    return (
      <div style={{ color: colors.textSecondary, padding: "2rem" }}>
        Loading kanban board...
      </div>
    );
  }

  return (
    <div>
      <div style={{ display: "flex", alignItems: "center", gap: "1rem", marginBottom: "1.5rem" }}>
        {onBack && (
          <button
            onClick={onBack}
            style={{
              background: "transparent",
              border: `1px solid ${colors.border}`,
              color: colors.text,
              padding: "0.5rem",
              borderRadius: "4px",
              cursor: "pointer",
              display: "flex",
              alignItems: "center",
            }}
          >
            <ArrowLeft size={20} />
          </button>
        )}
        <div>
          <h2 style={{ color: colors.text, margin: 0 }}>{project?.name || "Project"}</h2>
          {project?.description && (
            <p style={{ color: colors.textSecondary, margin: "0.25rem 0 0 0", fontSize: "0.875rem" }}>
              {project.description}
            </p>
          )}
        </div>
      </div>

      {newTaskColumn && (
        <div
          style={{
            marginBottom: "1rem",
            padding: "1rem",
            background: "var(--surface)",
            border: `1px solid ${colors.border}`,
            borderRadius: "8px",
          }}
        >
          <div style={{ display: "flex", gap: "0.5rem" }}>
            <input
              type="text"
              value={newTaskTitle}
              onChange={(e) => setNewTaskTitle(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter" && newTaskColumn) createTask(newTaskColumn);
                if (e.key === "Escape") {
                  setNewTaskColumn(null);
                  setNewTaskTitle("");
                }
              }}
              placeholder="Task title"
              autoFocus
              style={{
                flex: 1,
                padding: "0.5rem",
                background: "var(--bg)",
                border: `1px solid ${colors.border}`,
                borderRadius: "4px",
                color: colors.text,
                fontSize: "0.875rem",
              }}
            />
            <button
              onClick={() => newTaskColumn && createTask(newTaskColumn)}
              style={{
                background: colors.accent,
                color: "#fff",
                border: "none",
                padding: "0.5rem 1rem",
                borderRadius: "4px",
                cursor: "pointer",
              }}
            >
              Add
            </button>
            <button
              onClick={() => {
                setNewTaskColumn(null);
                setNewTaskTitle("");
              }}
              style={{
                background: "transparent",
                color: colors.text,
                border: `1px solid ${colors.border}`,
                padding: "0.5rem 1rem",
                borderRadius: "4px",
                cursor: "pointer",
              }}
            >
              Cancel
            </button>
          </div>
        </div>
      )}

      <DragDropContext onDragEnd={handleDragEnd}>
        <div
          style={{
            display: "flex",
            gap: "1rem",
            overflowX: "auto",
            paddingBottom: "1rem",
            minHeight: "400px",
          }}
        >
          {columns.map((column) => (
            <KanbanColumn
              key={column.id}
              column={column}
              tasks={getTasksForColumn(column.id)}
              onAddTask={setNewTaskColumn}
              onDeleteTask={deleteTask}
            />
          ))}

          <button
            onClick={() => setNewTaskColumn("backlog")}
            style={{
              minWidth: "280px",
              maxWidth: "280px",
              height: "fit-content",
              padding: "1rem",
              background: "transparent",
              border: `2px dashed ${colors.border}`,
              borderRadius: "8px",
              color: colors.textSecondary,
              cursor: "pointer",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
              gap: "0.5rem",
            }}
          >
            <Plus size={16} /> Quick Add Task
          </button>
        </div>
      </DragDropContext>
    </div>
  );
}
