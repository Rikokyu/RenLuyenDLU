import { useCallback, useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { getProfile } from "../../services/authService";
import { getActivities } from "../../services/activityService";
import { getCurrentUser } from "../../store/authStore";
import DashboardPanel from "./DashboardPanel";
import ActivityCover from "./ActivityCover";

export default function StudentDashboard() {
  const user = getCurrentUser();
  const [profile, setProfile] = useState(null);
  const [activities, setActivities] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);

  const loadDashboard = useCallback(async (signal) => {
    setLoading(true);
    setError("");
    try {
      const [profileResult, activityResult] = await Promise.all([
        getProfile({ signal }),
        getActivities({ signal }),
      ]);
      setProfile(profileResult);
      setActivities(activityResult.items);
    } catch (requestError) {
      if (requestError.name !== "AbortError" && requestError.code !== "ERR_CANCELED") {
        setError(
          requestError.response?.data?.message ||
            "Không thể tải dữ liệu trang chủ. Vui lòng thử lại.",
        );
      }
    } finally {
      if (!signal.aborted) setLoading(false);
    }
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    loadDashboard(controller.signal);
    return () => controller.abort();
  }, [loadDashboard, refreshKey]);

  const history = profile?.activities || [];
  const now = Date.now();
  const registeredActivities = history.filter(
    (activity) => activity.registrationStatus === "Đã đăng ký",
  );
  const ongoingActivities = registeredActivities.filter((activity) => {
    const beginsAt = new Date(activity.timeBegin).getTime();
    const endsAt = new Date(activity.timeEnd).getTime();
    return beginsAt <= now && endsAt > now;
  });
  const completedActivities = registeredActivities.filter((activity) => (
    new Date(activity.timeEnd).getTime() <= now &&
    activity.evidenceStatus === "Đã duyệt"
  ));
  const pendingEvidence = history.filter(
    (activity) => activity.registrationStatus === "Đã đăng ký" &&
      activity.evidenceStatus === "Chờ duyệt",
  );

  const featuredActivities = useMemo(() => {
    const visible = activities.filter((activity) => (
      Number(activity.status) !== 0 && !activity.isDraft
    ));
    const upcoming = visible
      .filter((activity) => {
        const endsAt = new Date(activity.timeEnd).getTime();
        return endsAt > now &&
          Number(activity.registeredCount) < Number(activity.slot);
      })
      .sort((left, right) => (
        new Date(left.timeBegin).getTime() - new Date(right.timeBegin).getTime()
      ));
    if (upcoming.length) return upcoming.slice(0, 6);
    return visible
      .sort((left, right) => (
        new Date(right.timeBegin).getTime() - new Date(left.timeBegin).getTime()
      ))
      .slice(0, 4);
  }, [activities, now]);

  const stats = [
    ["Hoạt động đã đăng ký", registeredActivities.length, "Các hoạt động đã xác nhận", "◉", "/profile"],
    ["Đang diễn ra", ongoingActivities.length, "Hoạt động trong thời gian tổ chức", "◷", "/activities?status=running"],
    ["Đã hoàn thành", completedActivities.length, "Có minh chứng được duyệt", "✓", "/profile"],
    ["Minh chứng chờ xác nhận", pendingEvidence.length, "Đang chờ giảng viên xem xét", "▦", "/evidence"],
  ];

  return (
    <div className="dashboard-personal">
      <header className="dashboard-personal-hero">
        <div>
          <span className="dashboard-eyebrow">{profile?.user?.classCode || "Khu vực cá nhân"}</span>
          <h1>Xin chào, {profile?.user?.lastName || user?.name || "bạn"}!</h1>
          <p>Theo dõi hoạt động đã đăng ký, tiến độ tham gia và minh chứng của bạn.</p>
        </div>
        <Link className="dashboard-primary-action" to="/activities">Khám phá hoạt động</Link>
      </header>

      {error && (
        <div className="dashboard-data-error" role="alert">
          <span>{error}</span>
          <button type="button" onClick={() => setRefreshKey((key) => key + 1)}>
            Thử lại
          </button>
        </div>
      )}

      <section className="dashboard-personal-stats" aria-label="Tổng quan cá nhân">
        {stats.map(([label, value, note, icon, to]) => (
          <Link
            className="dashboard-personal-stat dashboard-personal-stat--link"
            to={to}
            key={label}
            aria-label={`${label}: ${formatNumber(value)}. Mở phần liên quan`}
          >
            <div><span>{label}</span><b aria-hidden="true">{icon}</b></div>
            <strong>{loading ? "…" : error ? "—" : formatNumber(value)}</strong>
            <small>{note}</small>
          </Link>
        ))}
      </section>

      <div className="dashboard-personal-grid">
        <DashboardPanel
          title="Hoạt động sắp tới"
          subtitle="Ưu tiên hoạt động đang mở; nếu chưa có, xem các hoạt động gần đây"
        >
          {loading ? (
            <p className="dashboard-empty">Đang tải hoạt động...</p>
          ) : featuredActivities.length ? (
            <div className="dashboard-event-grid">
              {featuredActivities.map((activity) => {
                const beginsAt = new Date(activity.timeBegin).getTime();
                const endsAt = new Date(activity.timeEnd).getTime();
                const status = beginsAt <= now && endsAt > now
                  ? "Đang diễn ra"
                  : endsAt <= now ? "Đã kết thúc" : "Sắp diễn ra";
                return (
                  <Link
                    className="dashboard-event-card"
                    key={activity.id}
                    to={`/activities/${activity.id}`}
                    aria-label={`Xem chi tiết hoạt động ${activity.title}`}
                  >
                    <ActivityCover activity={activity} />
                    <span className="dashboard-event-card__status">
                      {status} · {activity.activityCategory || "Hoạt động sinh viên"}
                    </span>
                    <h3>{activity.title}</h3>
                    <p>{formatDate(activity.timeBegin)}</p>
                    <small>{formatNumber(activity.registeredCount)} / {formatNumber(activity.slot)} chỗ đã đăng ký</small>
                    <span className="dashboard-event-card__link-label">Xem chi tiết</span>
                  </Link>
                );
              })}
            </div>
          ) : (
            <p className="dashboard-empty">
              {error ? "Chưa thể tải danh sách hoạt động." : "Hiện chưa có hoạt động để hiển thị."}
            </p>
          )}
          <Link className="dashboard-panel-link" to="/activities">Xem thêm hoạt động</Link>
        </DashboardPanel>

        <div className="dashboard-personal-side">
          <DashboardPanel
            title="Hoạt động gần đây của bạn"
            subtitle="Tình trạng đăng ký và minh chứng"
            className="dashboard-panel--personal-feed"
          >
            {loading ? (
              <p className="dashboard-empty">Đang tải lịch sử...</p>
            ) : history.length ? (
              <ul className="dashboard-personal-history">
                {history.slice(0, 4).map((activity, index) => (
                  <li key={`${activity.activityId}-${activity.registeredAt}-${index}`}>
                    <Link to={`/activities/${activity.activityId}`}>{activity.title}</Link>
                    <span>{activity.registrationStatus}</span>
                    <small>{activity.evidenceStatus}</small>
                  </li>
                ))}
              </ul>
            ) : (
              <p className="dashboard-empty">
                {error
                  ? "Chưa thể tải lịch sử hoạt động."
                  : <>Bạn chưa đăng ký hoạt động nào. <Link to="/activities">Khám phá hoạt động</Link></>}
              </p>
            )}
            <Link className="dashboard-panel-link" to="/profile">Xem thêm hoạt động</Link>
          </DashboardPanel>

          <DashboardPanel
            title="Minh chứng của bạn"
            subtitle="Theo dõi tiến độ xét duyệt"
            className="dashboard-panel--personal-feed"
          >
            <div className="dashboard-evidence-status">
              <strong>{loading ? "…" : error ? "—" : formatNumber(pendingEvidence.length)}</strong>
              <span>minh chứng đang chờ xác nhận</span>
            </div>
            <p className="dashboard-muted">
              Khi hoạt động kết thúc, hãy gửi minh chứng để hoàn tất quá trình tham gia.
            </p>
            <Link className="dashboard-panel-link" to="/evidence">Xem thêm minh chứng</Link>
          </DashboardPanel>
        </div>
      </div>
    </div>
  );
}

function formatNumber(value) {
  return new Intl.NumberFormat("vi-VN").format(Number(value) || 0);
}

function formatDate(value) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "Chưa xác định";
  return new Intl.DateTimeFormat("vi-VN", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}
