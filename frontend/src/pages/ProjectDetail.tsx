import { useParams, useNavigate } from "react-router-dom";
import { KanbanBoard } from "../components/KanbanBoard";

export function ProjectDetail() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();

  if (!id) {
    return <div>Invalid project ID</div>;
  }

  return <KanbanBoard projectId={id} onBack={() => navigate("/projects")} />;
}
