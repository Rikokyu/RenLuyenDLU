import { useCallback, useEffect, useMemo, useState } from "react";
import { Link, useLocation, useNavigate, useSearchParams } from "react-router-dom";
import { useCurrentUser } from "../../hooks/useAuth";
import {
  deleteActivity,
  getActivityErrorMessage,
  getActivityThumbnail,
  getActivities,
} from "../../services/activityService";
import { getActivityFallbackImage } from "../dashboard/activityArtwork";
import { sanitizeActivityHtml } from "./activityDescription";
import "./ActivityList.css";

const statusOptions = [
  "Tất cả trạng thái",
  "Đang mở đăng ký",
  "Đang diễn ra",
  "Sắp diễn ra",
  "Đã đủ chỗ",
  "Đã kết thúc",
  "Đã lưu trữ",
  "Bản nháp",
];

const activityManagerRoles = [
  "ADMIN",
  "STUDENT_AFFAIRS_ASSISTANT",
  "HOMEROOM_TEACHER",
];
const activityManagerAllRoles = ["ADMIN", "STUDENT_AFFAIRS_ASSISTANT"];
const activityCategories = [
  "Tình nguyện",
  "Học thuật",
  "Văn – Thể – Mỹ",
  "Kỹ năng",
  "Hướng nghiệp",
  "Câu lạc bộ",
  "Cuộc thi",
  "Hội thảo – Tọa đàm",
  "Thể thao",
  "Đoàn – Hội",
];

export default function ActivityList() {
  const user = useCurrentUser();
  const navigate = useNavigate();
  const location = useLocation();
  const [searchParams] = useSearchParams();
  const statusParam = searchParams.get("status");
  const canManageActivities = activityManagerRoles.includes(user?.role);
  const canManageAllActivities = activityManagerAllRoles.includes(user?.role);
  const endedPage = location.pathname === "/activities/ended";
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState(() => getStatusFromQuery(statusParam));
  const [category, setCategory] = useState("");
  const [activities, setActivities] = useState([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [viewMode, setViewMode] = useState("grid");
  const [activityImages, setActivityImages] = useState({});
  const [activityImagesError, setActivityImagesError] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);
  const [toast, setToast] = useState("");

  useEffect(() => {
    if (!toast) return undefined;
    const timer = window.setTimeout(() => setToast(""), 3500);
    return () => window.clearTimeout(timer);
  }, [toast]);

  useEffect(() => {
    if (!location.state?.notice) return;
    setToast(location.state.notice);
    navigate(location.pathname, { replace: true, state: null });
  }, [location.pathname, location.state, navigate]);

  const loadActivities = useCallback(async (signal) => {
    setLoading(true);
    setError("");
    try {
      const result = await getActivities({
        search,
        includeDrafts: canManageActivities,
        includeArchived: canManageAllActivities && (endedPage || status === "Đã lưu trữ"),
        signal,
      });
      setActivities(result.items);
      setTotal(result.total);
    } catch (requestError) {
      if (requestError.name !== "AbortError" && requestError.code !== "ERR_CANCELED") {
        setError(getActivityErrorMessage(requestError));
      }
    } finally {
      if (!signal.aborted) setLoading(false);
    }
  }, [canManageActivities, canManageAllActivities, endedPage, search, status]);

  useEffect(() => {
    const controller = new AbortController();
    const timer = window.setTimeout(() => loadActivities(controller.signal), search.trim() ? 250 : 0);
    return () => {
      window.clearTimeout(timer);
      controller.abort();
    };
  }, [loadActivities, refreshKey, search]);

  useEffect(() => {
    setStatus(getStatusFromQuery(statusParam));
  }, [statusParam]);

  const filteredActivities = useMemo(
    () => activities.filter((activity) => {
      const activityStatus = getActivityStatus(activity).label;
      if (!endedPage && activityStatus === "Đã kết thúc") return false;
      if (endedPage && activityStatus !== "Đã kết thúc" && activityStatus !== "Đã lưu trữ") return false;
      if (!canManageAllActivities && activityStatus === "Đã lưu trữ") return false;
      return (status === statusOptions[0] || activityStatus === status) &&
        (!category || activity.activityCategory === category);
    }).sort((left,right) => {
      const leftStatus=getActivityStatus(left).label;
      const rightStatus=getActivityStatus(right).label;
      const rank=(item)=>{
        const label=getActivityStatus(item).label;
        if(label==="Đang diễn ra") return 0;
        if(label==="Đang mở đăng ký") return 1;
        if(label==="Đã đủ chỗ") return 2;
        if(label==="Sắp diễn ra") return 3;
        if(label==="Đã kết thúc") return 4;
        if(label==="Đã lưu trữ") return 5;
        return 6;
      };
      if(rank(left)!==rank(right)) return rank(left)-rank(right);
      return new Date(left.timeBegin).getTime()-new Date(right.timeBegin).getTime();
    }),
    [activities, category, status, endedPage, canManageAllActivities],
  );
  const savedDraftCount = activities.filter((activity) => activity.isDraft).length;

  useEffect(() => {
    const controller = new AbortController();
    const objectUrls = [];

    if (viewMode !== "grid" || filteredActivities.length === 0) {
      setActivityImages({});
      setActivityImagesError("");
      return () => controller.abort();
    }

    setActivityImages({});
    setActivityImagesError("");
    Promise.all(filteredActivities.map(async (activity) => {
      try {
        const image = await getActivityThumbnail(activity.id, { signal: controller.signal });
        if (!image || controller.signal.aborted) return null;
        const url = URL.createObjectURL(image);
        objectUrls.push(url);
        return { id: activity.id, url };
      } catch (requestError) {
        if (requestError.name === "AbortError" || requestError.code === "ERR_CANCELED") return null;
        return { id: activity.id, error: getActivityErrorMessage(requestError) };
      }
    })).then((results) => {
      if (controller.signal.aborted) return;
      setActivityImages(Object.fromEntries(
        results.filter((result) => result?.url).map(({ id, url }) => [id, url]),
      ));
      const failedImage = results.find((result) => result?.error);
      if (failedImage) setActivityImagesError(failedImage.error);
    });

    return () => {
      controller.abort();
      objectUrls.forEach((url) => URL.revokeObjectURL(url));
    };
  }, [filteredActivities, viewMode]);

  function startCreate() {
    navigate("/activities/new");
  }

  async function removeActivity(activity) {
    if (!window.confirm(`Ngừng hoạt động "${activity.title}"?`)) return;
    setError("");
    try {
      await deleteActivity(activity.id);
      setToast("Đã ngừng hoạt động; dữ liệu đăng ký được giữ lại.");
      setRefreshKey((key) => key + 1);
    } catch (requestError) {
      setError(getActivityErrorMessage(requestError));
    }
  }

  return (
    <section className="activities-page" aria-labelledby="activities-heading">
      {toast && <div className="activities-toast" role="status">{toast}</div>}
      <header className="activities-header">
        <div className="activities-heading-group">
          <div className="activities-heading-icon" aria-hidden="true">▦</div>
          <div>
            <h1 id="activities-heading">
              {endedPage
                ? "Hoạt động đã kết thúc"
                : canManageActivities
                ? "Quản lý danh sách hoạt động"
                : "Danh sách hoạt động rèn luyện"}
            </h1>
            <p>{canManageActivities
              ? "Tạo và quản lý hoạt động; dữ liệu được lưu trên hệ thống"
              : "Tìm hiểu và đăng ký tham gia các hoạt động rèn luyện của trường"}
            </p>
          </div>
        </div>
        {endedPage && (
          <button
            className="saved-drafts-button"
            type="button"
            onClick={() => navigate("/activities")}
          >
            ← Quay lại danh sách hoạt động
          </button>
        )}
        {canManageActivities && (
          <div className="activities-header__actions">
            {canManageAllActivities && (
              <button
                className="saved-drafts-button"
                type="button"
                onClick={() => navigate("/activities/ended")}
              >
                Hoạt động đã kết thúc
              </button>
            )}
            {canManageAllActivities && (
              <button
                className="saved-drafts-button"
                type="button"
                onClick={() => navigate("/activities/evidence-permissions")}
              >
                Cấp quyền duyệt minh chứng
              </button>
            )}
            {canManageAllActivities && (
              <button
                className="saved-drafts-button"
                type="button"
                aria-pressed={status === "Bản nháp"}
                onClick={() => setStatus((current) => current === "Bản nháp" ? statusOptions[0] : "Bản nháp")}
              >
                Bản nháp đã lưu <span>{savedDraftCount}</span>
              </button>
            )}
          <button className="create-activity-button" type="button" onClick={startCreate}>
            <span aria-hidden="true">＋</span>
            Tạo hoạt động mới
          </button>
          </div>
        )}
      </header>

      <div className="activities-toolbar">
        <label className="activity-search">
          <span aria-hidden="true">⌕</span>
          <input
            type="search"
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder="Tìm tên HĐ, mã HĐ, địa điểm..."
            aria-label="Tìm hoạt động"
          />
        </label>
        <label className="activity-filter">
          <span className="visually-hidden">Trạng thái</span>
          <select value={status} onChange={(event) => setStatus(event.target.value)}>
            {statusOptions.map((option) => <option key={option}>{option}</option>)}
          </select>
        </label>
        <label className="activity-filter">
          <span className="visually-hidden">Loại hoạt động</span>
          <select value={category} onChange={(event) => setCategory(event.target.value)} aria-label="Lọc theo loại hoạt động">
            <option value="">Tất cả loại hoạt động</option>
            {activityCategories.map((item) => <option key={item} value={item}>{item}</option>)}
          </select>
        </label>
        <div className="activities-view-switch" aria-label="Chuyển chế độ hiển thị">
          <button
            type="button"
            className={viewMode === "list" ? "view-toggle is-active" : "view-toggle"}
            onClick={() => setViewMode("list")}
            aria-label="Hiển thị dạng danh sách"
          >
            <span aria-hidden="true">☰</span>
          </button>
          <button
            type="button"
            className={viewMode === "grid" ? "view-toggle is-active" : "view-toggle"}
            onClick={() => setViewMode("grid")}
            aria-label="Hiển thị dạng lưới"
          >
            <span aria-hidden="true">▦</span>
          </button>
        </div>
      </div>

      {error && (
        <div className="activities-feedback activities-error" role="alert">
          <span>Không tải được danh sách hoạt động: {error}</span>
          <button type="button" onClick={() => setRefreshKey((key) => key + 1)}>Thử lại</button>
        </div>
      )}
      {activityImagesError && viewMode === "grid" && (
        <p className="activities-feedback activities-error" role="status">
          Không tải được một số ảnh hoạt động: {activityImagesError}
        </p>
      )}
      {!error && !loading && (
        <p className="activities-result-count">
          Hiển thị {filteredActivities.length} / {total} hoạt động
        </p>
      )}

      {viewMode === "list" ? (
        <div className="activities-table-wrap">
          <table className="activities-table">
            <thead>
              <tr>
                <th>Mã HĐ</th>
                <th>Tên hoạt động & mô tả</th>
                <th>Loại hoạt động</th>
                <th>Thời gian & địa điểm</th>
                <th>Số lượng</th>
                <th>Trạng thái</th>
                <th>{canManageActivities ? "Thao tác" : "Hình thức tham gia"}</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr><td className="activities-table-message" colSpan="7">Đang tải hoạt động...</td></tr>
              ) : filteredActivities.map((activity) => {
                const activityStatus = getActivityStatus(activity);
                const description = getDescriptionPreview(activity.detail);
                return (
                  <tr
                    key={activity.id}
                    className="activity-table-row-link"
                    role="link"
                    tabIndex={0}
                    aria-label={`Xem chi tiết hoạt động ${activity.title}`}
                    onClick={(event) => {
                      if (!event.target.closest("a, button")) navigate(`/activities/${activity.id}`);
                    }}
                    onKeyDown={(event) => {
                      if (event.target !== event.currentTarget || !["Enter", " "].includes(event.key)) return;
                      event.preventDefault();
                      navigate(`/activities/${activity.id}`);
                    }}
                  >
                    <td>
                      <Link className="activity-code" to={`/activities/${activity.id}`}>
                        {activity.activityCode}
                      </Link>
                    </td>
                    <td>
                      <Link className="activity-name" to={`/activities/${activity.id}`}>{activity.title}</Link>
                      <span className="activity-subtext activity-description-preview">{description}</span>
                      {description.length > 100 && (
                        <Link className="activity-description-more" to={`/activities/${activity.id}`}>Xem thêm</Link>
                      )}
                    </td>
                    <td><span className="activity-category-pill">{activity.activityCategory || "Chưa có loại hoạt động"}</span></td>
                    <td>
                      <span className="activity-date">{formatDate(activity.timeBegin)}</span>
                      <span className="activity-subtext">{activity.location || "Chưa cập nhật địa điểm"}</span>
                    </td>
                    <td><strong className="activity-registered">{activity.registeredCount}/{activity.slot}</strong></td>
                    <td><span className={`activity-status ${activityStatus.className}`}>{activityStatus.label}</span></td>
                    <td>
                      {!canManageActivities ? (
                        <span className={`activity-participation-type${activity.participationType === "Bắt buộc" ? " is-required" : ""}`}>
                          {activity.participationType || "Tự nguyện"}
                        </span>
                      ) : (
                      <div className={`activity-row-actions${canManageThisActivity(activity, user, canManageAllActivities) ? " is-teacher" : ""}`}>
                        <Link
                          to={`/activities/${activity.id}`}
                          className="view-activity"
                          aria-label={`Xem ${activity.title}`}
                          title="Xem chi tiết"
                        >
                          <svg viewBox="0 0 24 24" aria-hidden="true">
                            <path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12Z" />
                            <circle cx="12" cy="12" r="3" />
                          </svg>
                        </Link>
                        {canManageThisActivity(activity, user, canManageAllActivities) && (
                          <>
                            <button
                              type="button"
                              className="activity-action-button"
                              onClick={() => navigate(`/activities/${activity.id}/edit`)}
                              aria-label={`Sửa ${activity.title}`}
                              title="Sửa hoạt động"
                            >
                              <svg viewBox="0 0 24 24" aria-hidden="true">
                                <path d="m14 5 5 5M4 20l4.2-.8L20 7.4 16.6 4 4.8 15.8 4 20Z" />
                              </svg>
                            </button>
                            <button
                              type="button"
                              className="activity-action-button is-danger"
                              onClick={() => removeActivity(activity)}
                              aria-label={`Ngừng ${activity.title}`}
                              title="Ngừng hoạt động"
                            >
                              <svg viewBox="0 0 24 24" aria-hidden="true">
                                <circle cx="12" cy="12" r="9" />
                                <path d="m5.6 5.6 12.8 12.8" />
                              </svg>
                            </button>
                          </>
                        )}
                      </div>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
          {!loading && !error && filteredActivities.length === 0 && (
            <p className="activities-empty">Không tìm thấy hoạt động phù hợp.</p>
          )}
        </div>
      ) : (
        <div className="activities-grid">
          {loading ? (
            <p className="activities-empty">Đang tải hoạt động...</p>
          ) : filteredActivities.map((activity) => {
            const activityStatus = getActivityStatus(activity);
            const description = getDescriptionPreview(activity.detail);
            return (
              <article
                className="activity-card"
                key={activity.id}
                role="link"
                tabIndex={0}
                aria-label={`Xem chi tiết hoạt động ${activity.title}`}
                onClick={(event) => {
                  if (!event.target.closest("a, button")) navigate(`/activities/${activity.id}`);
                }}
                onKeyDown={(event) => {
                  if (event.target !== event.currentTarget || !["Enter", " "].includes(event.key)) return;
                  event.preventDefault();
                  navigate(`/activities/${activity.id}`);
                }}
              >
                <div className="activity-card__image">
                  <img
                    src={activityImages[activity.id] || getActivityFallbackImage(activity.activityCategory)}
                    alt={`Ảnh minh họa: ${activity.title}`}
                    loading="lazy"
                  />
                </div>
                <div className={`activity-card__badge ${activityStatus.className}`}>{activityStatus.label}</div>
                <div className={`activity-card__participation${activity.participationType === "Bắt buộc" ? " is-required" : ""}`}>
                  {activity.participationType || "Tự nguyện"}
                </div>
                <div className="activity-card__body">
                  <h3>{activity.title}</h3>
                  <p className="activity-card__description-preview">{description}</p>
                  {description.length > 100 && (
                    <Link className="activity-description-more" to={`/activities/${activity.id}`}>Xem thêm</Link>
                  )}
                  <div className="activity-card__meta">
                    <span>{formatDate(activity.timeBegin)} – {formatDate(activity.timeEnd)}</span>
                    <span>{activity.activityCategory || "Chưa có loại hoạt động"}</span>
                    <span>{activity.periods?.[0]?.location || activity.location || "Chưa cập nhật địa điểm"}</span>
                  </div>
                  <div className="activity-card__footer">
                    <span>{activity.registeredCount}/{activity.slot} đăng ký</span>
                    <div className="activity-card__actions">
                      <Link to={`/activities/${activity.id}`}>Chi tiết</Link>
                      {canManageThisActivity(activity, user, canManageAllActivities) && (
                        <>
                          <button type="button" onClick={() => navigate(`/activities/${activity.id}/edit`)}>Sửa</button>
                          <button
                            className="is-danger"
                            type="button"
                            onClick={() => removeActivity(activity)}
                          >
                            Ngừng
                          </button>
                        </>
                      )}
                    </div>
                  </div>
                </div>
              </article>
            );
          })}
          {!loading && !error && filteredActivities.length === 0 && (
            <p className="activities-empty">Không tìm thấy hoạt động phù hợp.</p>
          )}
        </div>
      )}

    </section>
  );
}

function getStatusFromQuery(statusParam) {
  if (statusParam === "running") return "Đang diễn ra";
  if (statusParam === "draft") return "Bản nháp";
  return statusOptions[0];
}

function getDescriptionPreview(description) {
  if (!description) return "Chưa có mô tả";
  const parsed = new DOMParser().parseFromString(sanitizeActivityHtml(description), "text/html");
  return (parsed.body.innerText || parsed.body.textContent || "")
    .replace(/\s+/g, " ")
    .trim() || "Chưa có mô tả";
}

function getActivityStatus(activity) {
  if (activity.isDraft) return { label: "Bản nháp", className: "is-draft" };
  const now = Date.now();
  const start = new Date(activity.timeBegin).getTime();
  const end = new Date(activity.timeEnd).getTime();
  if (Number(activity.status) === 0) return { label: "Đã lưu trữ", className: "is-ended" };
  if (end <= now) return { label: "Đã kết thúc", className: "is-ended" };
  if (start <= now) return { label: "Đang diễn ra", className: "is-open" };
  if (Number(activity.registeredCount) >= Number(activity.slot)) {
    return { label: "Đã đủ chỗ", className: "is-ended" };
  }
  if (start > now) return { label: "Sắp diễn ra", className: "is-registering" };
  return { label: "Đang mở đăng ký", className: "is-registering" };
}

function canManageThisActivity(activity, user, canManageAllActivities) {
  return canManageAllActivities ||
    (user?.role === "HOMEROOM_TEACHER" && Number(activity.userId) === Number(user.id));
}

function formatDate(value) {
  if (!value) return "Chưa xác định";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "Chưa xác định";
  return new Intl.DateTimeFormat("vi-VN", { dateStyle: "medium" }).format(date);
}
