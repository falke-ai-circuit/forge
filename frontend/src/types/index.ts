// Shared TypeScript types
// TODO: Expand with full type definitions matching Go models

export interface User {
  id: string;
  email: string;
  name: string;
}

export interface Project {
  id: string;
  name: string;
  description: string;
  status: 'active' | 'archived';
  createdAt: string;
}

export interface Task {
  id: string;
  title: string;
  description: string;
  priority: 0 | 1 | 2 | 3;
  status: string;
  assigneeId: string | null;
  dueDate: string | null;
}

export interface Todo {
  id: string;
  title: string;
  completed: boolean;
  dueDate: string | null;
}
