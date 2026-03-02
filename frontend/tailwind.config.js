/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts_jsx,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        bg: "#0a0a0a",
        surface: "#111111",
        "surface-elevated": "#1a1a1a",
        border: "#222222",
        text: "#e0e0e0",
        "text-secondary": "#a0a0a0",
        "text-muted": "#666666",
        accent: "#ff0040",
      },
    },
  },
  plugins: [],
}
