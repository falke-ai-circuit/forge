import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { useTheme } from '../theme/ThemeProvider';
import { Plus, FolderKanban, ArrowRight } from 'lucide-react';

interface Project {
  id: string;
  name: string;
  description: string;
  status: string;
  taskCount?: number;
}

export function Projects() {
  const { colors } = useTheme();
  const [projects, setProjects] = useState<Project[]>([]);
  const [loading, setLoading] = useState(true);
  const [newProjectName, setNewProjectName] = useState('');
  const [isCreating, setIsCreating] = useState(false);

  useEffect(() => {
    loadProjects();
  }, []);

  const loadProjects = () => {
    fetch('/api/projects')
      .then(r => r.json())
      .then((data) => {
        setProjects(Array.isArray(data) ? data : []);
        setLoading(false);
      })
      .catch(() => setLoading(false));
  };

  const createProject = (e: React.FormEvent) => {
    e.preventDefault();
    if (!newProjectName.trim()) return;

    fetch('/api/projects', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name: newProjectName, description: '' }),
    })
      .then(r => r.json())
      .then(() => {
        setNewProjectName('');
        setIsCreating(false);
        loadProjects();
      });
  };

  const deleteProject = (id: string) => {
    if (!confirm('Delete this project?')) return;
    fetch(`/api/projects/${id}`, { method: 'DELETE' })
      .then(() => loadProjects());
  };

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1.5rem' }}>
        <h2 style={{ color: colors.text }}>Projects</h2>
        <button
          onClick={() => setIsCreating(!isCreating)}
          style={{
            background: colors.accent,
            color: '#fff',
            border: 'none',
            padding: '0.5rem 1rem',
            borderRadius: '4px',
            cursor: 'pointer',
            display: 'flex',
            alignItems: 'center',
            gap: '0.5rem',
          }}
        >
          <Plus size={16} /> New Project
        </button>
      </div>

      {isCreating && (
        <form onSubmit={createProject} style={{ marginBottom: '1rem', display: 'flex', gap: '0.5rem' }}>
          <input
            type="text"
            value={newProjectName}
            onChange={(e) => setNewProjectName(e.target.value)}
            placeholder="Project name"
            autoFocus
            style={{
              flex: 1,
              padding: '0.5rem',
              background: 'var(--surface)',
              border: '1px solid var(--border)',
              borderRadius: '4px',
              color: colors.text,
            }}
          />
          <button type="submit" style={{ padding: '0.5rem 1rem', background: colors.accent, color: '#fff', border: 'none', borderRadius: '4px' }}>Create</button>
          <button type="button" onClick={() => setIsCreating(false)} style={{ padding: '0.5rem 1rem', background: 'var(--surface)', color: colors.text, border: '1px solid var(--border)', borderRadius: '4px' }}>Cancel</button>
        </form>
      )}

      {loading ? (
        <p style={{ color: colors.textSecondary }}>Loading...</p>
      ) : projects.length === 0 ? (
        <p style={{ color: colors.textSecondary }}>No projects yet. Create one to get started.</p>
      ) : (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(300px, 1fr))', gap: '1rem' }}>
          {projects.map((p) => (
            <div
              key={p.id}
              style={{
                background: 'var(--surface)',
                border: '1px solid var(--border)',
                borderRadius: '8px',
                padding: '1rem',
              }}
            >
              <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '0.5rem' }}>
                <FolderKanban size={20} color={colors.accent} />
                <span style={{ fontWeight: 600, color: colors.text }}>{p.name}</span>
              </div>
              {p.description && (
                <p style={{ color: colors.textSecondary, fontSize: '0.875rem', marginBottom: '0.5rem' }}>{p.description}</p>
              )}
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: '1rem' }}>
                <span style={{ color: colors.textMuted, fontSize: '0.75rem' }}>{p.taskCount || 0} tasks</span>
                <div style={{ display: 'flex', gap: '0.5rem' }}>
                  <button
                    onClick={() => deleteProject(p.id)}
                    style={{
                      background: 'transparent',
                      border: 'none',
                      color: colors.error,
                      cursor: 'pointer',
                      fontSize: '0.75rem',
                    }}
                  >
                    Delete
                  </button>
                  <Link
                    to={`/projects/${p.id}`}
                    style={{
                      background: colors.accent,
                      color: '#fff',
                      padding: '0.25rem 0.75rem',
                      borderRadius: '4px',
                      textDecoration: 'none',
                      fontSize: '0.875rem',
                      display: 'flex',
                      alignItems: 'center',
                      gap: '0.25rem',
                    }}
                  >
                    Open <ArrowRight size={14} />
                  </Link>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
