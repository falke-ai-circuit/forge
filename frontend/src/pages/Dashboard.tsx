import { useEffect, useState } from 'react';
import { useTheme } from '../theme/ThemeProvider';
import { FolderKanban, CheckSquare } from 'lucide-react';

interface Stats {
  projectCount: number;
  taskCount: number;
}

export function Dashboard() {
  const { colors } = useTheme();
  const [stats, setStats] = useState<Stats>({ projectCount: 0, taskCount: 0 });
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetch('/api/projects')
      .then(r => r.json())
      .then((projects) => {
        const projectCount = Array.isArray(projects) ? projects.length : 0;
        const taskCount = Array.isArray(projects) 
          ? projects.reduce((acc, p) => acc + (p.taskCount || 0), 0)
          : 0;
        setStats({ projectCount, taskCount });
        setLoading(false);
      })
      .catch(() => setLoading(false));
  }, []);

  const cardStyle = {
    background: 'var(--surface)',
    border: '1px solid var(--border)',
    borderRadius: '8px',
    padding: '1.5rem',
    display: 'flex',
    alignItems: 'center',
    gap: '1rem',
  };

  return (
    <div>
      <h2 style={{ marginBottom: '1.5rem', color: colors.text }}>Dashboard</h2>
      {loading ? (
        <p style={{ color: colors.textSecondary }}>Loading...</p>
      ) : (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: '1rem' }}>
          <div style={cardStyle}>
            <FolderKanban size={32} color={colors.accent} />
            <div>
              <div style={{ fontSize: '2rem', fontWeight: 'bold', color: colors.text }}>{stats.projectCount}</div>
              <div style={{ color: colors.textSecondary, fontSize: '0.875rem' }}>Projects</div>
            </div>
          </div>
          <div style={cardStyle}>
            <CheckSquare size={32} color={colors.success} />
            <div>
              <div style={{ fontSize: '2rem', fontWeight: 'bold', color: colors.text }}>{stats.taskCount}</div>
              <div style={{ color: colors.textSecondary, fontSize: '0.875rem' }}>Total Tasks</div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
