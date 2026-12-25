import { Link } from "react-router-dom";
import "./activityBackLink.css";

export default function ActivityBackLink({ children = "← Quay lại danh sách hoạt động" }) {
  return (
    <Link className="activity-back-link" to="/activities">
      {children}
    </Link>
  );
}
