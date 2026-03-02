export const darkTheme = {
  name: "dark" as const,
  colors: {
    bg: "#0a0a0a",
    surface: "#111111",
    surfaceElevated: "#1a1a1a",
    border: "#222222",
    text: "#e0e0e0",
    textSecondary: "#a0a0a0",
    textMuted: "#666666",
    accent: "#ff0040",
    accentHover: "#e60039",
    error: "#ff4444",
    success: "#44ff44",
    warning: "#ffaa00",
    priority: {
      low: "#666666",
      medium: "#3b82f6",
      high: "#f97316",
      critical: "#ff0040",
    },
  },
};

export type DarkTheme = typeof darkTheme;
