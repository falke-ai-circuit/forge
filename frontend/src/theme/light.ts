export const lightTheme = {
  name: "light" as const,
  colors: {
    bg: "#f5f5f5",
    surface: "#ffffff",
    surfaceElevated: "#fafafa",
    border: "#dddddd",
    text: "#1a1a1a",
    textSecondary: "#666666",
    textMuted: "#999999",
    accent: "#cc0033",
    accentHover: "#e60039",
    error: "#dc2626",
    success: "#10b981",
    warning: "#f59e0b",
    priority: {
      low: "#9ca3af",
      medium: "#3b82f6",
      high: "#f97316",
      critical: "#dc2626",
    },
  },
};

export type LightTheme = typeof lightTheme;
