import { ThemeProvider } from './theme/ThemeProvider';
import './index.css';

// TODO: Import actual components when implemented
// import { Header } from './components/Header';
// import { Dashboard } from './pages/Dashboard';
// import { KanbanBoard } from './components/KanbanBoard';

function App() {
  return (
    <ThemeProvider>
      <div className="app">
        {/* TODO: Replace with actual layout components */}
        <header className="header">
          <h1>◈ FORGE</h1>
          <p>Project Management Platform</p>
        </header>
        
        <main className="main">
          <div className="placeholder">
            <h2>Blueprints Phase</h2>
            <p>Review blueprints in .project/blueprints/ before implementation.</p>
            <ul>
              <li>forge-overview.md</li>
              <li>forge-architecture.md</li>
              <li>forge-kanban.md</li>
              <li>forge-ui.md</li>
              <li>forge-chatbot.md</li>
            </ul>
          </div>
        </main>
      </div>
    </ThemeProvider>
  );
}

export default App;
