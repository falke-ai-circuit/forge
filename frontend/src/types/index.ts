// TypeScript types matching Go models

export interface User {
  id: string;
  email: string;
  name: string;
  provider?: string;
  providerId?: string;
  createdAt: string;
}

export interface Project {
  id: string;
  name: string;
  description: string;
  ownerId?: string;
  status: 'active' | 'archived';
  createdAt: string;
  updatedAt: string;
  taskCount?: number;
}

export interface KanbanColumn {
  id: string;
  projectId: string;
  name: string;
  position: number;
  wipLimit?: number;
  createdAt: string;
}

export interface Task {
  id: string;
  projectId: string;
  columnId?: string;
  title: string;
  description: string;
  priority: number;
  status: string;
  assigneeId?: string;
  dueDate?: string;
  position: number;
  createdAt: string;
  updatedAt: string;
  completedAt?: string;
}

export interface TaskDependency {
  id: string;
  taskId: string;
  dependsOnTaskId: string;
  type: string;
  createdAt: string;
}

export interface Todo {
  id: string;
  userId: string;
  title: string;
  completed: boolean;
  dueDate?: string;
  position: number;
  createdAt: string;
  completedAt?: string;
}

export interface ActivityLog {
  id: number;
  userId?: string;
  entityType?: string;
  entityId?: string;
  action?: string;
  metadata?: Record<string, unknown>;
  createdAt: string;
}

// Request types
export interface CreateProjectRequest {
  name: string;
  description?: string;
}

export interface UpdateProjectRequest {
  name?: string;
  description?: string;
  status?: string;
}

export interface CreateTaskRequest {
  title: string;
  description?: string;
  priority?: number;
  columnId?: string;
  assigneeId?: string;
  dueDate?: string;
}

export interface UpdateTaskRequest {
  title?: string;
  description?: string;
  priority?: number;
  status?: string;
  columnId?: string;
  position?: number;
  assigneeId?: string;
  dueDate?: string;
}

export interface MoveTaskRequest {
  columnId: string;
  position: number;
}
