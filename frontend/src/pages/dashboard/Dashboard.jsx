import TeacherDashboard from "./TeacherDashboard";
import StudentDashboard from "./StudentDashboard";
import { useCurrentUser } from "../../hooks/useAuth";
import "./Dashboard.css";

export default function Dashboard() {
  const role = useCurrentUser()?.role;
  const isPersonalDashboard = role === "STUDENT" || role === "CLASS_OFFICER";

  return (
    <section className="dashboard-page" aria-label="Bảng điều khiển">
      {isPersonalDashboard ? <StudentDashboard /> : <TeacherDashboard />}
    </section>
  );
}
