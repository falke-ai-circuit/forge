// Dark theme tokens - DEFAULT and PRIMARY
export const darkTheme = {
  name: 'dark',
  colors: {
    background: '#0a0a0a',
    surface: '#111111',
    surfaceElevated: '#1a1a1a',
    border: '#222222',
    borderHover: '#333333',
    text: '#e0e0e0',
    textSecondary: '#888888',
    textMuted: '#555555',
    accent: '#ff0040',
    accentHover: '#ff3366',
    success: '#00ff88',
    warning: '#ffaa00',
    error: '#ff0040',
    priority: {
      low: '#555555',
      medium: '#3b82f6',
      high: '#f97316',
      critical: '#ff0040',
    }
  }
} as const;

export type DarkTheme = typeof darkTheme;
