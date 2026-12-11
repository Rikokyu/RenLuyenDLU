import { useEffect, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { useCurrentUser } from "../../hooks/useAuth";
import { setSession } from "../../store/authStore";
import {
  getDevAccountSessions,
  isDevAccountSwitcherEnabled,
  removeDevAccountSession,
} from "../../utils/devAccountSessions";
import "./DevAccountSwitcher.css";

const roleLabels = {
  ADMIN: "Admin",
  STUDENT_AFFAIRS_ASSISTANT: "Trợ lý công tác sinh viên",
  HOMEROOM_TEACHER: "Giảng viên",
  CLASS_OFFICER: "Ban cán sự",
  HOMEROOM_CLASS_OFFICER: "Giảng viên / Ban cán sự",
  STUDENT: "Sinh viên",
};

function sessionLabel(session) {
  const user = session.user;
  return `${roleLabels[user.role] || user.roleLabel || "Tài khoản"} · ${user.name || user.username || user.email || user.id}`;
}

export default function DevAccountSwitcher() {
  const enabled = isDevAccountSwitcherEnabled();
  const user = useCurrentUser();
  const navigate = useNavigate();
  const location = useLocation();
  const [sessions, setSessions] = useState(getDevAccountSessions);
  const [isOpen, setIsOpen] = useState(false);

  useEffect(() => {
    if (!enabled) return undefined;
    const refresh = () => setSessions(getDevAccountSessions());
    window.addEventListener("renluyen-session-change", refresh);
    return () =>
      window.removeEventListener("renluyen-session-change", refresh);
  }, [enabled]);

  if (!enabled) return null;

  function activate(session) {
    setSession(session);
    setIsOpen(false);
    if (location.pathname === "/login") {
      navigate("/dashboard", { replace: true });
    } else {
      navigate("/dashboard");
    }
  }

  function forget(session) {
    removeDevAccountSession(session);
    setSessions(getDevAccountSessions());
  }

  return (
    <aside className="dev-account-switcher">
      <button
        className="dev-account-switcher__toggle"
        type="button"
        aria-expanded={isOpen}
        onClick={() => setIsOpen((open) => !open)}
      >
        DEV · Tài khoản test ({sessions.length})
      </button>
      {isOpen && (
        <section
          className="dev-account-switcher__panel"
          aria-label="Chuyển tài khoản development"
        >
          <strong>Chuyển tài khoản đã đăng nhập</strong>
          <p>
            Đăng nhập bình thường từng tài khoản một lần. Phiên được lưu trong
            sessionStorage của tab này; mật khẩu không được lưu.
          </p>
          {sessions.length === 0 ? (
            <p className="dev-account-switcher__empty">
              Chưa có phiên test. Hãy đăng nhập bằng tài khoản cần kiểm tra.
            </p>
          ) : (
            <ul>
              {sessions.map((session) => {
                const isCurrent =
                  String(session.user.id) === String(user?.id);
                return (
                  <li key={session.user.id || session.user.email}>
                    <button
                      type="button"
                      className="dev-account-switcher__account"
                      disabled={isCurrent}
                      onClick={() => activate(session)}
                    >
                      <span>{sessionLabel(session)}</span>
                      {isCurrent && <small>Đang dùng</small>}
                    </button>
                    <button
                      type="button"
                      className="dev-account-switcher__forget"
                      aria-label={`Quên ${sessionLabel(session)}`}
                      title="Xóa phiên đã lưu"
                      onClick={() => forget(session)}
                    >
                      Xóa
                    </button>
                  </li>
                );
              })}
            </ul>
          )}
        </section>
      )}
    </aside>
  );
}
