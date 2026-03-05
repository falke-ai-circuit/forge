import { BrowserRouter as Router, Routes, Route, Link } from "react-router-dom";
import { ThemeProvider, useTheme } from "./theme/ThemeProvider";
import { Dashboard } from "./pages/Dashboard";
import { Projects } from "./pages/Projects";
import { ProjectDetail } from "./pages/ProjectDetail";
import { Kanban } from "./pages/Kanban";
import { Analytics } from "./pages/Analytics";
import { ThemeToggle } from "./components/ThemeToggle";
import "./index.css";

function Header() {
  const { colors } = useTheme();

  return (
    <header
      style={{
        display: "flex",
        justifyContent: "space-between",
        alignItems: "center",
        padding: "1rem 0",
        marginBottom: "1.5rem",
        borderBottom: `1px solid ${colors.border}`,
      }}
    >
      <Link to="/" style={{ textDecoration: "none" }}>
        <h1 style={{ color: colors.accent, margin: 0 }}>◈ FORGE</h1>
      </Link>
      <div style={{ display: "flex", gap: "1rem", alignItems: "center" }}>
        <nav style={{ display: "flex", gap: "1rem" }}>
          <Link to="/" style={{ color: colors.text, textDecoration: "none" }}>Dashboard</Link>
          <Link to="/projects" style={{ color: colors.text, textDecoration: "none" }}>Projects</Link>
          <Link to="/kanban" style={{ color: colors.text, textDecoration: "none" }}>Kanban</Link>
          <Link to="/analytics" style={{ color: colors.text, textDecoration: "none" }}>Analytics</Link>
        </nav>
        <ThemeToggle />
      </div>
    </header>
  );
}

function App() {
  return (
    <ThemeProvider>
      <Router>
        <div className="app" style={{ maxWidth: "1400px", margin: "0 auto", padding: "0 1rem" }}>
          <Header />
          <main>
            <Routes>
              <Route path="/" element={<Dashboard />} />
              <Route path="/projects" element={<Projects />} />
              <Route path="/projects/:id" element={<ProjectDetail />} />
              <Route path="/kanban" element={<Kanban />} />
              <Route path="/analytics" element={<Analytics />} />
            </Routes>
          </main>
        </div>
      </Router>
    </ThemeProvider>
  );
}

export default App;
