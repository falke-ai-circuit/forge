import type {
  Project,
  Task,
  KanbanColumn,
  CreateProjectRequest,
  UpdateProjectRequest,
  CreateTaskRequest,
  UpdateTaskRequest,
  MoveTaskRequest,
} from '../types';

const API_BASE = '/api';

async function fetchJSON<T>(url: string, options?: RequestInit): Promise<T> {
  const response = await fetch(url, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options?.headers,
    },
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(error || `HTTP ${response.status}`);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return response.json();
}

// Projects API
export const projectsApi = {
  list: (): Promise<Project[]> => fetchJSON(`${API_BASE}/projects`),

  get: (id: string): Promise<Project> => fetchJSON(`${API_BASE}/projects/${id}`),

  create: (data: CreateProjectRequest): Promise<Project> =>
    fetchJSON(`${API_BASE}/projects`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  update: (id: string, data: UpdateProjectRequest): Promise<Project> =>
    fetchJSON(`${API_BASE}/projects/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),

  delete: (id: string): Promise<void> =>
    fetchJSON(`${API_BASE}/projects/${id}`, {
      method: 'DELETE',
    }),
};

// Tasks API
export const tasksApi = {
  listByProject: (projectId: string): Promise<Task[]> =>
    fetchJSON(`${API_BASE}/projects/${projectId}/tasks`),

  get: (id: string): Promise<Task> => fetchJSON(`${API_BASE}/tasks/${id}`),

  create: (projectId: string, data: CreateTaskRequest): Promise<Task> =>
    fetchJSON(`${API_BASE}/projects/${projectId}/tasks`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),

  update: (id: string, data: UpdateTaskRequest): Promise<Task> =>
    fetchJSON(`${API_BASE}/tasks/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),

  delete: (id: string): Promise<void> =>
    fetchJSON(`${API_BASE}/tasks/${id}`, {
      method: 'DELETE',
    }),

  move: (id: string, data: MoveTaskRequest): Promise<void> =>
    fetchJSON(`${API_BASE}/tasks/${id}/move`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
};

// Columns API (derived from project tasks)
export const columnsApi = {
  listByProject: async (projectId: string): Promise<KanbanColumn[]> => {
    const tasks = await tasksApi.listByProject(projectId);
    const uniqueColumns = new Map<string, KanbanColumn>();

    tasks.forEach((task) => {
      if (task.columnId && !uniqueColumns.has(task.columnId)) {
        uniqueColumns.set(task.columnId, {
          id: task.columnId,
          projectId,
          name: task.status === 'backlog' ? 'Backlog' : task.status === 'done' ? 'Done' : 'In Progress',
          position: 0,
          createdAt: new Date().toISOString(),
        });
      }
    });

    if (uniqueColumns.size === 0) {
      return [
        { id: 'backlog', projectId, name: 'Backlog', position: 0, createdAt: new Date().toISOString() },
        { id: 'in-progress', projectId, name: 'In Progress', position: 1, createdAt: new Date().toISOString() },
        { id: 'done', projectId, name: 'Done', position: 2, createdAt: new Date().toISOString() },
      ];
    }

    return Array.from(uniqueColumns.values());
  },
};
