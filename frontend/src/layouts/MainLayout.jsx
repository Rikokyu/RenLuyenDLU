import { Outlet, useLocation } from "react-router-dom";
import Sidebar from "../components/sidebar/Sidebar";
import Topbar from "../components/topbar/Topbar";
import { useCurrentUser } from "../hooks/useAuth";

const titles = {
  "/dashboard": "Trang chủ",
  "/activities": "Danh sách hoạt động",
  "/evidence": "Minh chứng sinh viên",
  "/evidence/review": "Duyệt minh chứng lớp",
  "/reports": "Báo cáo và thống kê",
  "/profile": "Hồ sơ và lịch sử",
  "/manager": "Quản lý người dùng",
};

export default function MainLayout() {
  const location = useLocation();
  const user = useCurrentUser();
  const title =
    (location.pathname === "/manager" &&
    user?.role === "STUDENT_AFFAIRS_ASSISTANT"
      ? "Quản lý sinh viên & lớp"
      : titles[location.pathname]) ||
    (location.pathname.startsWith("/activities/")
      ? "Chi tiết hoạt động"
      : "Rèn Luyện DLU");

  return (
    <div className="app">
      <Sidebar />

      <div className="workspace">
        <Topbar title={title} />

        <main className="content" aria-label="Nội dung chính">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
