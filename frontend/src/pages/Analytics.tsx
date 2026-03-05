import { useEffect, useState } from 'react';
import { useTheme } from '../theme/ThemeProvider';
import { TrendCharts } from '../components/TrendCharts';

interface AnalyticsData {
  totalTasks: number;
  tasksByStatus: Record<string, number>;
  tasksByPriority: Record<string, number>;
}

export function Analytics() {
  const { colors } = useTheme();
  const [data, setData] = useState<AnalyticsData | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetch('/api/analytics')
      .then((r) => r.json())
      .then((data) => {
        setData(data);
        setLoading(false);
      })
      .catch(() => setLoading(false));
  }, []);

  if (loading) {
    return <div style={{ color: colors.textSecondary }}>Loading analytics...</div>;
  }

  if (!data) {
    return <div style={{ color: colors.textSecondary }}>Failed to load analytics</div>;
  }

  const cardStyle = {
    background: 'var(--surface)',
    border: '1px solid var(--border)',
    borderRadius: '8px',
    padding: '1.5rem',
  };

  return (
    <div>
      <h2 style={{ color: colors.text, marginBottom: '1.5rem' }}>Analytics</h2>

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: '1rem', marginBottom: '2rem' }}>
        <div style={cardStyle}>
          <div style={{ fontSize: '2rem', fontWeight: 'bold', color: colors.text }}>{data.totalTasks}</div>
          <div style={{ color: colors.textSecondary, fontSize: '0.875rem' }}>Total Tasks</div>
        </div>
      </div>

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))', gap: '1rem' }}>
        <div style={cardStyle}>
          <h3 style={{ color: colors.text, marginTop: 0 }}>Tasks by Status</h3>
          {Object.entries(data.tasksByStatus).map(([status, count]) => (
            <div key={status} style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '0.5rem', color: colors.text }}>
              <span style={{ textTransform: 'capitalize' }}>{status.replace('_', ' ')}</span>
              <span style={{ fontWeight: 'bold' }}>{count}</span>
            </div>
          ))}
        </div>

        <div style={cardStyle}>
          <h3 style={{ color: colors.text, marginTop: 0 }}>Tasks by Priority</h3>
          {Object.entries(data.tasksByPriority).map(([priority, count]) => (
            <div key={priority} style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '0.5rem', color: colors.text }}>
              <span style={{ textTransform: 'capitalize' }}>{priority}</span>
              <span style={{ fontWeight: 'bold' }}>{count}</span>
            </div>
          ))}
        </div>
      </div>

      <div style={{ marginTop: '2rem' }}>
        <TrendCharts />
      </div>
    </div>
  );
}
