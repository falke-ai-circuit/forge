import { useState } from 'react';
import { useTheme } from '../theme/ThemeProvider';
import { KanbanBoard } from '../components/KanbanBoard';
import { projectsApi } from '../services/api';
import type { Project } from '../types';

export function Kanban() {
  const { colors } = useTheme();
  const [selectedProject, setSelectedProject] = useState<string | null>(null);
  const [projects, setProjects] = useState<Project[]>([]);
  const [loading, setLoading] = useState(true);

  useState(() => {
    projectsApi.list()
      .then((data) => {
        setProjects(data);
        if (data.length > 0) {
          setSelectedProject(data[0].id);
        }
        setLoading(false);
      })
      .catch(() => setLoading(false));
  });

  if (loading) {
    return <div style={{ color: colors.textSecondary }}>Loading...</div>;
  }

  if (projects.length === 0) {
    return (
      <div style={{ color: colors.textSecondary }}>
        <h2 style={{ color: colors.text }}>Kanban Board</h2>
        <p>No projects available. Create a project first.</p>
      </div>
    );
  }

  return (
    <div>
      <div style={{ marginBottom: '1rem', display: 'flex', alignItems: 'center', gap: '1rem' }}>
        <h2 style={{ color: colors.text, margin: 0 }}>Kanban Board</h2>
        <select
          value={selectedProject || ''}
          onChange={(e) => setSelectedProject(e.target.value)}
          style={{
            padding: '0.5rem',
            background: 'var(--surface)',
            border: `1px solid ${colors.border}`,
            color: colors.text,
            borderRadius: '4px',
          }}
        >
          {projects.map((p) => (
            <option key={p.id} value={p.id}>{p.name}</option>
          ))}
        </select>
      </div>
      {selectedProject && <KanbanBoard projectId={selectedProject} />}
    </div>
  );
}
