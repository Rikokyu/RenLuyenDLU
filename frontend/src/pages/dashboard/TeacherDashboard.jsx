import { useCallback, useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { getActivities } from "../../services/activityService";
import { getDashboardOverview } from "../../services/dashboardService";
import { getCurrentUser } from "../../store/authStore";
import DashboardPanel from "./DashboardPanel";
import ActivityCover from "./ActivityCover";

export default function TeacherDashboard() {
  const user = getCurrentUser();
  const role = user?.role;
  const isAdmin = role === "ADMIN";
  const isAssistant = role === "STUDENT_AFFAIRS_ASSISTANT";
  const isTeacher = role === "HOMEROOM_TEACHER";
  const scopeLabel = role === "ADMIN"
    ? "Toàn trường"
    : isAssistant
      ? `Khoa ${user?.faculty || "được phân công"}`
      : `Lớp ${user?.classCode || "được phân công"}`;
  const [overview, setOverview] = useState(null);
  const [announcementActivities, setAnnouncementActivities] = useState([]);
  const [announcementError, setAnnouncementError] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);

  const loadDashboard = useCallback(async (signal) => {
    setLoading(true);
    setError("");
    try {
      const result = await getDashboardOverview({ signal });
      setOverview(result);
      if (isTeacher) {
        try {
          const activityResult = await getActivities({ signal });
          setAnnouncementActivities(activityResult.items);
          setAnnouncementError("");
        } catch (activityError) {
          if (activityError.name !== "AbortError" && activityError.code !== "ERR_CANCELED") {
            setAnnouncementError(
              activityError.response?.data?.message ||
                "Không thể tải hoạt động để thông báo cho lớp.",
            );
          }
        }
      } else {
        setAnnouncementActivities([]);
      }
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
  }, [isTeacher]);

  useEffect(() => {
    const controller = new AbortController();
    loadDashboard(controller.signal);
    return () => controller.abort();
  }, [loadDashboard, refreshKey]);

  const managedActivities = useMemo(
    () => overview?.activities || [],
    [overview],
  );

  const now = Date.now();
  const upcomingActivities = managedActivities
    .filter((activity) => (
      Number(activity.status) !== 0 &&
      new Date(activity.timeBegin).getTime() > now
    ))
    .sort((left, right) => (
      new Date(left.timeBegin).getTime() - new Date(right.timeBegin).getTime()
    ));
  const months = overview?.months || [];
  const categories = overview?.categories || [];
  const classes = overview?.classes || [];
  const availableActivities = useMemo(() => {
    const published = announcementActivities.filter((activity) => (
      Number(activity.status) !== 0 && !activity.isDraft
    ));
    const upcoming = published
      .filter((activity) => new Date(activity.timeEnd).getTime() >= now)
      .sort((left, right) => (
        new Date(left.timeBegin).getTime() - new Date(right.timeBegin).getTime()
      ));
    return (upcoming.length
      ? upcoming
      : [...published].sort((left, right) => (
          new Date(right.timeBegin).getTime() - new Date(left.timeBegin).getTime()
        ))
    ).slice(0, 4);
  }, [announcementActivities, now]);
  const popularActivities = [...managedActivities]
    .sort((left, right) => Number(right.registeredCount) - Number(left.registeredCount))
    .slice(0, 5);

  const teacherStats = [
    [isAdmin ? "Hoạt động toàn hệ thống" : "Hoạt động trong phạm vi", overview?.activityCount ?? 0, "Đã công bố", "▱", "/activities"],
    ["Sinh viên trong phạm vi", overview?.totalStudents ?? 0, isTeacher ? "Tổng sĩ số lớp" : "Theo phân quyền", "◉", isAdmin || isAssistant ? "/manager" : "/reports"],
    ["Sinh viên có tham gia", overview?.participatingStudents ?? 0, "Có ít nhất một lượt đăng ký", "↗", "/reports"],
    ["Lượt đăng ký", overview?.registrationCount ?? 0, "Đăng ký còn hiệu lực", "↗", "/reports"],
    ["Tỷ lệ hoàn thành", `${overview?.completionRate ?? 0}%`, "Lượt hoàn thành / lượt đủ điều kiện", "✓", "/reports"],
    ["Hoạt động đang diễn ra", overview?.runningActivities ?? 0, "Trong phạm vi dashboard", "◷", "/activities?status=running"],
    ["Minh chứng chờ duyệt", overview?.pendingEvidence ?? 0, "Cần được xác nhận", "▦", "/evidence"],
    ["Lớp trong phạm vi", isTeacher ? 1 : classes.length, "Số lớp thuộc phạm vi của bạn", "▱", isAdmin || isAssistant ? "/manager" : "/reports"],
  ];

  return (
    <div className="dashboard-teacher">
      <section className="dashboard-hero">
        <div className="dashboard-eyebrow">{scopeLabel}</div>
        <h1>
          {isAdmin
            ? "Tổng quan toàn hệ thống"
            : `Tổng quan ${isAssistant ? "khoa" : "lớp"} ${
                (isAssistant ? user?.faculty : overview?.scopeName) ||
                scopeLabel.replace(/^(Khoa|Lớp) /, "")
              }`}
        </h1>
        <p>
          Theo dõi mức độ tham gia hoạt động, kết quả hoàn thành và minh chứng theo phạm vi được phân quyền.
        </p>
        <div className="teacher-stat-grid">
          {teacherStats.map(([label, value, note, icon, to]) => {
            const StatElement = to ? Link : "article";
            const statProps = to
              ? {
                  to,
                  className: "teacher-stat teacher-stat--link",
                  "aria-label": `${label}: ${formatNumber(value)}. Mở phần liên quan`,
                }
              : { className: "teacher-stat" };

            return (
              <StatElement {...statProps} key={label}>
                <div className="teacher-stat__top">
                  <span>{label}</span>
                  <b>{icon}</b>
                </div>
                <strong>{loading ? "…" : error ? "—" : formatNumber(value)}</strong>
                <small>{note}</small>
              </StatElement>
            );
          })}
        </div>
      </section>

      {error && (
        <div className="dashboard-data-error" role="alert">
          <span>{error}</span>
          <button type="button" onClick={() => setRefreshKey((key) => key + 1)}>
            Thử lại
          </button>
        </div>
      )}

      <div className={`dashboard-grid dashboard-grid--teacher${isTeacher ? " dashboard-grid--teacher-homeroom" : ""}`}>
        <DashboardPanel
          title="Lượt tham gia theo tháng"
          subtitle="Lượt đăng ký và lượt hoàn thành trong 12 tháng gần nhất"
        >
          {loading ? (
            <p className="dashboard-empty">Đang tải số liệu...</p>
          ) : months.length ? (
            <ParticipationTrend months={months} />
          ) : (
            <p className="dashboard-empty">Chưa có dữ liệu tham gia trong kỳ thống kê.</p>
          )}
        </DashboardPanel>

        <DashboardPanel
          title="Hoàn thành theo loại hoạt động"
          subtitle="Số lượt có minh chứng được duyệt"
        >
          {loading ? <p className="dashboard-empty">Đang tải số liệu...</p> :
            <CategoryBreakdown categories={categories} />}
        </DashboardPanel>

        <DashboardPanel
          title={isAdmin || isAssistant ? "Mức tham gia theo lớp" : "Mức tham gia của lớp"}
          subtitle="Sinh viên có ít nhất một hoạt động hoàn thành"
          className={isTeacher ? "dashboard-panel--class-single" : ""}
        >
          {loading ? <p className="dashboard-empty">Đang tải số liệu...</p> :
            <ClassParticipation classes={classes} />}
        </DashboardPanel>

        <DashboardPanel
          title="Hoạt động có nhiều lượt tham gia"
          subtitle="Xếp theo số lượt đăng ký trong phạm vi của bạn"
          className={isTeacher ? "dashboard-panel--teacher-popular" : ""}
        >
          {loading ? (
            <p className="dashboard-empty">Đang tải hoạt động...</p>
          ) : popularActivities.length ? (
            popularActivities.map((activity, index) => {
              const percent = activity.slot
                ? Math.min(100, Math.round((activity.registeredCount / activity.slot) * 100))
                : 0;
              return (
                <div className="campaign-row" key={activity.id}>
                  <span>
                    <Link to={`/activities/${activity.id}`}>{activity.title}</Link>
                    <b>{activity.registeredCount}/{activity.slot} đăng ký</b>
                  </span>
                  <i><em style={{ width: `${percent}%` }} /></i>
                  <small>{percent}%</small>
                  {index === 0 && <span className="dashboard-row-note">Đang thu hút nhiều đăng ký nhất</span>}
                </div>
              );
            })
          ) : (
            <p className="dashboard-empty">Chưa có hoạt động để hiển thị.</p>
          )}
        </DashboardPanel>

        <DashboardPanel
          title="Hoạt động sắp tới"
          className="dashboard-panel--feed"
          subtitle={isTeacher
            ? "Hoạt động đã công bố, ưu tiên các chương trình sắp diễn ra"
            : "Các hoạt động trong phạm vi được phân công"}
        >
          {loading ? (
            <p className="dashboard-empty">Đang tải hoạt động...</p>
          ) : isTeacher ? announcementError ? (
            <p className="dashboard-empty" role="alert">{announcementError}</p>
          ) : availableActivities.length ? (
            <div className="dashboard-announcement-grid">
              {availableActivities.map((activity) => (
                <Link
                  className="dashboard-announcement-card"
                  key={activity.id}
                  to={`/activities/${activity.id}`}
                  aria-label={`Xem hoạt động ${activity.title} để thông báo cho lớp`}
                >
                  <ActivityCover activity={activity} />
                  <span className="dashboard-announcement-card__status">
                    {getActivityTimelineStatus(activity, now)}
                  </span>
                  <strong>{activity.title}</strong>
                  <small>{formatDate(activity.timeBegin)}</small>
                  <span>Xem chi tiết hoạt động</span>
                </Link>
              ))}
            </div>
          ) : (
            <p className="dashboard-empty">Chưa có hoạt động được công bố.</p>
          ) : upcomingActivities.length ? (
            upcomingActivities.slice(0, 4).map((activity) => (
              <div className="dashboard-upcoming" key={activity.id}>
                <div>
                  <Link to={`/activities/${activity.id}`}>{activity.title}</Link>
                  <small>{formatDate(activity.timeBegin)}</small>
                </div>
                <b>{activity.registeredCount}/{activity.slot}</b>
              </div>
            ))
          ) : (
            <p className="dashboard-empty">Hiện chưa có hoạt động sắp tới.</p>
          )}
          <Link className="dashboard-panel-link" to="/activities">
            Xem thêm hoạt động
          </Link>
        </DashboardPanel>

        <DashboardPanel
          title="Hoạt động gần đây"
          className="dashboard-panel--feed"
          subtitle="Đăng ký mới nhất trong phạm vi"
        >
          <RecentRegistrations items={overview?.recentRegistrations || []} />
          <Link className="dashboard-panel-link" to="/reports">Xem thêm</Link>
        </DashboardPanel>

        <DashboardPanel
          title="Minh chứng mới nộp"
          className="dashboard-panel--feed"
          subtitle="Hồ sơ gần đây trong phạm vi"
        >
          <RecentEvidence items={overview?.recentEvidence || []} />
          <Link className="dashboard-panel-link" to="/evidence">Xem thêm</Link>
        </DashboardPanel>
      </div>
    </div>
  );
}

function getActivityTimelineStatus(activity, now) {
  const beginsAt = new Date(activity.timeBegin).getTime();
  const endsAt = new Date(activity.timeEnd).getTime();
  if (beginsAt > now) return "Sắp diễn ra";
  if (endsAt > now) return "Đang diễn ra";
  return "Đã kết thúc";
}

function ParticipationTrend({ months }) {
  const [activeMonth, setActiveMonth] = useState(null);
  const width = 720;
  const height = 250;
  const left = 42;
  const right = 12;
  const top = 14;
  const bottom = 34;
  const maxValue = Math.max(0, ...months.flatMap((item) => [item.registrations, item.completed]));
  const max = Math.max(4, Math.ceil(maxValue / 4) * 4);
  const x = (index) => left + index * (width - left - right) / Math.max(1, months.length - 1);
  const y = (value) => height - bottom - (Number(value) / max) * (height - top - bottom);
  const pathFor = (key) => months.map((item, index) =>
    `${index ? "L" : "M"} ${x(index)} ${y(item[key])}`,
  ).join(" ");
  const showTooltip = (index, event, chartSvg = event.currentTarget.ownerSVGElement) => {
    const svg = chartSvg;
    if (!svg) return;
    const bounds = svg.getBoundingClientRect();
    const focus = event.type === "focus";
    const chartX = focus ? x(index) / width * bounds.width : event.clientX - bounds.left;
    const chartY = focus
      ? Math.min(y(months[index].registrations), y(months[index].completed)) / height * bounds.height
      : event.clientY - bounds.top;
    setActiveMonth({
      index,
      left: Math.max(90, Math.min(bounds.width - 90, chartX)),
      top: Math.max(32, chartY),
      below: chartY < 60,
    });
  };
  const handlePointerMove = (event) => {
    const bounds = event.currentTarget.getBoundingClientRect();
    const viewX = (event.clientX - bounds.left) / bounds.width * width;
    const interval = (width - left - right) / Math.max(1, months.length - 1);
    const index = Math.max(0, Math.min(
      months.length - 1,
      Math.round((viewX - left) / interval),
    ));
    showTooltip(index, event, event.currentTarget);
  };
  const activeData = activeMonth ? months[activeMonth.index] : null;

  return (
    <div className="dashboard-trend">
      <svg
        viewBox={`0 0 ${width} ${height}`}
        role="img"
        aria-label="Biểu đồ lượt đăng ký và hoàn thành theo tháng"
        onPointerMove={handlePointerMove}
        onPointerLeave={() => setActiveMonth(null)}
      >
        {[0, 1, 2, 3, 4].map((step) => {
          const value = Math.round(max * (4 - step) / 4);
          const lineY = top + step * (height - top - bottom) / 4;
          return (
            <g key={step}>
              <line x1={left} x2={width - right} y1={lineY} y2={lineY} className="dashboard-chart-gridline" />
              <text x={left - 8} y={lineY + 4} textAnchor="end" className="dashboard-chart-axis">{formatNumber(value)}</text>
            </g>
          );
        })}
        <path d={pathFor("registrations")} className="dashboard-chart-line dashboard-chart-line--green" />
        <path d={pathFor("completed")} className="dashboard-chart-line dashboard-chart-line--orange" />
        {months.map((item, index) => (
          <g
            key={item.month}
            className="dashboard-chart-point-group"
            tabIndex="0"
            role="img"
            aria-label={`${formatMonth(item.month)}: ${formatNumber(item.registrations)} lượt đăng ký, ${formatNumber(item.completed)} lượt hoàn thành`}
            onFocus={(event) => showTooltip(index, event)}
            onBlur={() => setActiveMonth(null)}
          >
            <circle
              cx={x(index)}
              cy={y(item.registrations)}
              r="4"
              className="dashboard-chart-point dashboard-chart-point--green"
            >
              <title>{`${formatMonth(item.month)}: ${formatNumber(item.registrations)} lượt đăng ký`}</title>
            </circle>
            <circle
              cx={x(index)}
              cy={y(item.completed)}
              r="4"
              className="dashboard-chart-point dashboard-chart-point--orange"
            >
              <title>{`${formatMonth(item.month)}: ${formatNumber(item.completed)} lượt hoàn thành`}</title>
            </circle>
            <text x={x(index)} y={height - 10} textAnchor="middle" className="dashboard-chart-axis">
              {formatMonth(item.month)}
            </text>
          </g>
        ))}
      </svg>
      {activeData && (
        <div
          className={`dashboard-chart-tooltip${activeMonth.below ? " dashboard-chart-tooltip--below" : ""}`}
          role="status"
          style={{ left: activeMonth.left, top: activeMonth.top }}
        >
          <strong>{formatMonth(activeData.month)}</strong>
          <span><i className="is-green" />Đăng ký: {formatNumber(activeData.registrations)}</span>
          <span><i className="is-orange" />Hoàn thành: {formatNumber(activeData.completed)}</span>
        </div>
      )}
      <div className="dashboard-chart-legend">
        <span><i className="dashboard-legend-dot dashboard-legend-dot--green" />Lượt đăng ký</span>
        <span><i className="dashboard-legend-dot dashboard-legend-dot--orange" />Đã hoàn thành</span>
      </div>
    </div>
  );
}

function CategoryBreakdown({ categories }) {
  const [activeCategory, setActiveCategory] = useState(null);
  const total = categories.reduce((sum, item) => sum + Number(item.completed || 0), 0);
  if (!total) return <p className="dashboard-empty">Chưa có lượt hoàn thành để phân loại.</p>;
  const palette = ["var(--primary-green)", "var(--accent-orange)", "color-mix(in srgb, var(--primary-green) 62%, white)", "color-mix(in srgb, var(--accent-orange) 62%, white)"];
  let cursor = 0;
  const slices = categories.map((item, index) => {
    const start = cursor;
    cursor += Number(item.completed) / total * 100;
    return {
      item,
      index,
      start,
      end: cursor,
      color: palette[index % palette.length],
      percent: Math.round(Number(item.completed) * 100 / total),
    };
  });
  const showTooltip = (index, event) => {
    const svg = event.currentTarget.ownerSVGElement;
    if (!svg) return;
    const bounds = svg.getBoundingClientRect();
    const focus = event.type === "focus";
    const left = focus ? bounds.width / 2 : event.clientX - bounds.left;
    const top = focus ? 38 : event.clientY - bounds.top;
    setActiveCategory({
      index,
      left: Math.max(88, Math.min(bounds.width - 88, left)),
      top: Math.max(30, top),
      below: top < 60,
    });
  };

  return (
    <div className="dashboard-category">
      <div className="dashboard-donut">
        <svg viewBox="0 0 154 154" role="img" aria-label={`${formatNumber(total)} lượt hoàn thành theo loại hoạt động`}>
          <circle cx="77" cy="77" r="68" fill="none" stroke="var(--divider)" strokeWidth="2" />
          {slices.map(({ item, index, start, end, color, percent }) => (
            <path
              key={item.name}
              d={donutArcPath(start, end)}
              fill={color}
              tabIndex="0"
              aria-label={`${item.name}: ${formatNumber(item.completed)} lượt hoàn thành (${percent}%)`}
              onMouseEnter={(event) => showTooltip(index, event)}
              onMouseMove={(event) => showTooltip(index, event)}
              onMouseLeave={() => setActiveCategory(null)}
              onFocus={(event) => showTooltip(index, event)}
              onBlur={() => setActiveCategory(null)}
            >
              <title>{`${item.name}: ${formatNumber(item.completed)} lượt hoàn thành (${percent}%)`}</title>
            </path>
          ))}
        </svg>
        <strong>{formatNumber(total)}<small>HOÀN THÀNH</small></strong>
        {activeCategory && (
          <div
            className={`dashboard-chart-tooltip${activeCategory.below ? " dashboard-chart-tooltip--below" : ""}`}
            role="status"
            style={{ left: activeCategory.left, top: activeCategory.top }}
          >
            <strong>{slices[activeCategory.index].item.name}</strong>
            <span>
              <i style={{ background: slices[activeCategory.index].color }} />
              {formatNumber(slices[activeCategory.index].item.completed)} lượt · {slices[activeCategory.index].percent}%
            </span>
          </div>
        )}
      </div>
      <ul className="dashboard-category-list">
        {slices.map(({ item, color, percent }) => (
          <li key={item.name}>
            <i style={{ background: color }} />
            <span>{item.name}</span>
            <b>{formatNumber(item.completed)}</b>
            <small>{percent}%</small>
          </li>
        ))}
      </ul>
    </div>
  );
}

function ClassParticipation({ classes }) {
  if (!classes.length) return <p className="dashboard-empty">Chưa có dữ liệu sinh viên theo lớp.</p>;
  return (
    <div className="dashboard-class-list">
      {classes.map((item) => (
        <div className="dashboard-class-row" key={item.code}>
          <div className="dashboard-class-meta">
            <strong>{item.code}</strong>
            <span>{formatNumber(item.participatingStudents)} / {formatNumber(item.totalStudents)} sinh viên</span>
            <b>{item.participationRate}%</b>
          </div>
          <div
            className="dashboard-class-track"
            role="progressbar"
            aria-label={`Tỷ lệ tham gia ${item.code}`}
            aria-valuetext={`${formatNumber(item.participatingStudents)} trên ${formatNumber(item.totalStudents)} sinh viên (${item.participationRate}%)`}
            aria-valuenow={item.participationRate}
            aria-valuemin="0"
            aria-valuemax="100"
            data-tooltip={`${item.code} · ${formatNumber(item.participatingStudents)} / ${formatNumber(item.totalStudents)} sinh viên · ${item.participationRate}%`}
            tabIndex="0"
          >
            <span style={{ width: `${item.participationRate}%` }} />
          </div>
        </div>
      ))}
    </div>
  );
}

function donutArcPath(startPercent, endPercent) {
  const center = 77;
  const outerRadius = 68;
  const innerRadius = 44;
  const safeEnd = endPercent - startPercent >= 99.9 ? startPercent + 99.9 : endPercent;
  const startAngle = (startPercent * 3.6 - 90) * Math.PI / 180;
  const endAngle = (safeEnd * 3.6 - 90) * Math.PI / 180;
  const outerStart = [center + outerRadius * Math.cos(startAngle), center + outerRadius * Math.sin(startAngle)];
  const outerEnd = [center + outerRadius * Math.cos(endAngle), center + outerRadius * Math.sin(endAngle)];
  const innerEnd = [center + innerRadius * Math.cos(endAngle), center + innerRadius * Math.sin(endAngle)];
  const innerStart = [center + innerRadius * Math.cos(startAngle), center + innerRadius * Math.sin(startAngle)];
  const largeArc = safeEnd - startPercent > 50 ? 1 : 0;

  return [
    `M ${outerStart[0]} ${outerStart[1]}`,
    `A ${outerRadius} ${outerRadius} 0 ${largeArc} 1 ${outerEnd[0]} ${outerEnd[1]}`,
    `L ${innerEnd[0]} ${innerEnd[1]}`,
    `A ${innerRadius} ${innerRadius} 0 ${largeArc} 0 ${innerStart[0]} ${innerStart[1]}`,
    "Z",
  ].join(" ");
}

function RecentRegistrations({ items }) {
  if (!items.length) return <p className="dashboard-empty">Chưa có đăng ký gần đây.</p>;
  return (
    <ul className="dashboard-recent-list">
      {items.slice(0, 4).map((item, index) => (
        <li key={`${item.studentId}-${item.activityId}-${index}`}>
          <span><strong>{item.studentName}</strong><small>{item.studentId}</small></span>
          <span>đăng ký <Link to={`/activities/${item.activityId}`}>{item.activity}</Link><small>{formatDate(item.registeredAt)}</small></span>
        </li>
      ))}
    </ul>
  );
}

function RecentEvidence({ items }) {
  if (!items.length) return <p className="dashboard-empty">Chưa có minh chứng gần đây.</p>;
  return (
    <ul className="dashboard-recent-list">
      {items.slice(0, 4).map((item, index) => (
        <li key={`${item.studentId}-${item.activityId}-${index}`}>
          <span><strong>{item.studentName}</strong><small>{item.studentId}</small></span>
          <span>Nộp minh chứng cho <Link to={`/activities/${item.activityId}`}>{item.activity}</Link><small>{formatDate(item.submittedAt)}</small></span>
        </li>
      ))}
    </ul>
  );
}

function formatNumber(value) {
  if (typeof value === "string" && Number.isNaN(Number(value))) return value;
  return new Intl.NumberFormat("vi-VN").format(Number(value) || 0);
}

function formatMonth(value) {
  const [year, month] = String(value).split("-").map(Number);
  if (!year || !month) return value;
  return `T${month}`;
}

function formatDate(value) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "Chưa xác định";
  return new Intl.DateTimeFormat("vi-VN", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}
