import { useEffect, useMemo, useState } from "react";
import { Link, useLocation, useNavigate, useParams } from "react-router-dom";
import {
  getActivity,
  getActivityErrorMessage,
  getActivityAttachments,
  getActivityAttachmentFile,
  getActivityImage,
  getPendingActivityRegistrations,
  registerForActivity,
  reviewActivityRegistration,
  deleteActivity,
} from "../../services/activityService";
import { getCurrentUser } from "../../store/authStore";
import { sanitizeActivityHtml } from "./activityDescription";
import { getActivityFallbackImage } from "../dashboard/activityArtwork";
import "./ActivityDetail.css";

export default function ActivityDetail() {
  const { id } = useParams();
  const location = useLocation();
  const navigate = useNavigate();
  const user = getCurrentUser();
  const canRegister = user?.role === "STUDENT";
  const canReviewAll = user?.role === "ADMIN" || user?.role === "STUDENT_AFFAIRS_ASSISTANT";
  const canEditActivity = user?.role === "ADMIN" ||
    user?.role === "STUDENT_AFFAIRS_ASSISTANT" ||
    (user?.role === "HOMEROOM_TEACHER" && Number(user.id) === Number(activity?.userId));
  const [activity, setActivity] = useState(null);
  const [imageUrl, setImageUrl] = useState("");
  const [attachments, setAttachments] = useState([]);
  const [attachmentError, setAttachmentError] = useState("");
  const [imagePreviews, setImagePreviews] = useState([]);
  const [imagePreviewError, setImagePreviewError] = useState("");
  const [previewImage, setPreviewImage] = useState(null);
  const [pendingRegistrations, setPendingRegistrations] = useState([]);
  const [reviewError, setReviewError] = useState("");
  const [reviewingRegistrationId, setReviewingRegistrationId] = useState(null);
  const [loading, setLoading] = useState(true);
  const [attachmentsLoading, setAttachmentsLoading] = useState(true);
  const [error, setError] = useState("");
  const [registering, setRegistering] = useState(false);
  const [registrationComplete, setRegistrationComplete] = useState(false);
  const [notice, setNotice] = useState("");
  const [toast, setToast] = useState("");
  const isUploadFailureToast = toast.startsWith("Hoạt động đã lưu nhưng có tệp chưa tải lên:");

  useEffect(() => {
    if (!toast || isUploadFailureToast) return undefined;
    const timer = window.setTimeout(() => setToast(""), 3500);
    return () => window.clearTimeout(timer);
  }, [isUploadFailureToast, toast]);

  useEffect(() => {
    if (typeof location.state?.notice !== "string") return;
    setToast(location.state.notice);
    navigate(location.pathname, { replace: true, state: null });
  }, [location.pathname, location.state, navigate]);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError("");
    setActivity(null);
    setRegistrationComplete(false);
    setNotice("");
    getActivity(id, { signal: controller.signal })
      .then(setActivity)
      .catch((requestError) => {
        if (requestError.name !== "AbortError" && requestError.code !== "ERR_CANCELED") {
          setError(requestError.response?.status === 404
            ? "Không tìm thấy hoạt động hoặc hoạt động đã bị ngừng."
            : getActivityErrorMessage(requestError));
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [id]);

  const canReviewRegistrations = Boolean(
    activity?.requiresApproval &&
    !activity?.isDraft &&
    (canReviewAll || (user?.role === "HOMEROOM_TEACHER" && Number(activity.userId) === Number(user.id))),
  );

  useEffect(() => {
    if (!canReviewRegistrations) {
      setPendingRegistrations([]);
      return undefined;
    }
    const controller = new AbortController();
    setReviewError("");
    getPendingActivityRegistrations(id, { signal: controller.signal })
      .then(setPendingRegistrations)
      .catch((requestError) => {
        if (requestError.name !== "AbortError" && requestError.code !== "ERR_CANCELED") {
          setReviewError(getActivityErrorMessage(requestError));
        }
      });
    return () => controller.abort();
  }, [canReviewRegistrations, id]);

  useEffect(() => {
    const controller = new AbortController();
    setAttachments([]);
    setAttachmentError("");
    setAttachmentsLoading(true);
    getActivityAttachments(id, { signal: controller.signal })
      .then(setAttachments)
      .catch((requestError) => {
        if (requestError.name !== "AbortError" && requestError.code !== "ERR_CANCELED") {
          setAttachmentError(formatResourceError(requestError, "danh sách tệp đính kèm"));
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setAttachmentsLoading(false);
      });
    return () => controller.abort();
  }, [id]);

  useEffect(() => {
    const controller = new AbortController();
    let active = true;
    const objectUrls = [];
    setImagePreviews([]);
    setImagePreviewError("");
    const imageAttachments = attachments.filter((attachment) => attachment.contentType?.startsWith("image/"));

    Promise.all(imageAttachments.map(async (attachment) => {
      try {
        const blob = await getActivityAttachmentFile(id, attachment.id, { signal: controller.signal });
        if (!active) return null;
        const url = URL.createObjectURL(blob);
        objectUrls.push(url);
        return { ...attachment, url };
      } catch (requestError) {
        if (requestError.name !== "AbortError" && requestError.code !== "ERR_CANCELED" && active) {
          setImagePreviewError(formatResourceError(requestError, "ảnh đính kèm"));
        }
        return null;
      }
    })).then((previews) => {
      if (active) setImagePreviews(previews.filter(Boolean));
    });

    return () => {
      active = false;
      controller.abort();
      objectUrls.forEach((url) => URL.revokeObjectURL(url));
    };
  }, [attachments, id]);

  useEffect(() => {
    const controller = new AbortController();
    let objectUrl = "";
    setImageUrl("");
    getActivityImage(id, { signal: controller.signal })
      .then((blob) => {
        objectUrl = URL.createObjectURL(blob);
        setImageUrl(objectUrl);
      })
      .catch((requestError) => {
        if (requestError.name === "AbortError" || requestError.code === "ERR_CANCELED") return;
        // A missing cover is normal; uploaded image attachments are shown separately.
      });
    return () => {
      controller.abort();
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [id]);

  const gallery = useMemo(() => (
    imageUrl
      ? [{ id: "cover", filename: `${activity?.title || "Hoạt động"} — ảnh bìa`, url: imageUrl }]
      : imagePreviews
  ), [activity?.title, imagePreviews, imageUrl]);
  const allAttachments = useMemo(() => {
    const combined = new Map(attachments.map((attachment) => [String(attachment.id), attachment]));
    for (const period of activity?.periods || []) {
      for (const attachment of period.attachments || []) {
        if (!combined.has(String(attachment.id))) {
          combined.set(String(attachment.id), attachment);
        }
      }
    }
    return [...combined.values()];
  }, [activity?.periods, attachments]);
  const periodAttachmentsById = useMemo(() => {
    const grouped = new Map();
    for (const attachment of allAttachments) {
      if (attachment.periodId == null) continue;
      const periodId = Number(attachment.periodId);
      grouped.set(periodId, [...(grouped.get(periodId) || []), attachment]);
    }
    return grouped;
  }, [allAttachments]);
  const knownPeriodIds = useMemo(
    () => new Set((activity?.periods || []).map((period) => Number(period.id))),
    [activity?.periods],
  );
  const unmatchedAttachments = useMemo(
    () => allAttachments.filter((attachment) => (
      attachment.periodId == null || !knownPeriodIds.has(Number(attachment.periodId))
    )),
    [allAttachments, knownPeriodIds],
  );
  const attachmentCount = allAttachments.length;
  const studentClassCode = user?.classCode?.toUpperCase();
  const registrationSelection = useMemo(() => {
    if (!activity) return { period: null, error: "" };
    const periods = activity?.periods || [];
    const now = Date.now();
    if (periods.length === 0) {
      if (new Date(activity.timeEnd).getTime() <= now) {
        return { period: null, error: "Hoạt động đã kết thúc." };
      }
      if (!activity.requiresApproval &&
        Number(activity.registeredCount || 0) >= Number(activity.slot || 0)) {
        return { period: null, error: "Hoạt động đã đủ số lượng đăng ký." };
      }
      return { period: null, error: "" };
    }

    const openPeriods = periods.filter((period) => (
      new Date(period.registrationBegin).getTime() <= now &&
      new Date(period.registrationEnd).getTime() >= now &&
      new Date(period.timeEnd).getTime() > now
    ));
    if (openPeriods.length === 0) {
      return { period: null, error: "Hiện chưa có đợt nào đang mở đăng ký." };
    }

    const classEligiblePeriods = openPeriods.filter((period) => (
      !period.classAllocations?.length ||
      period.classAllocations.some((allocation) => allocation.classCode.toUpperCase() === studentClassCode)
    ));
    if (classEligiblePeriods.length === 0) {
      return {
        period: null,
        error: `Lớp ${studentClassCode || "của bạn"} không được phân bổ vào đợt đang mở đăng ký.`,
      };
    }

    const period = classEligiblePeriods.find((candidate) => {
      if (activity.requiresApproval) return true;
      if (Number(candidate.registeredCount || 0) >= Number(candidate.capacity)) return false;
      const allocation = candidate.classAllocations?.find(
        (item) => item.classCode.toUpperCase() === studentClassCode,
      );
      return !allocation || Number(allocation.registeredCount || 0) < Number(allocation.capacity);
    });
    return period
      ? { period, error: "" }
      : { period: null, error: "Các đợt phù hợp đã hết chỉ tiêu." };
  }, [activity, studentClassCode]);
  const selectedPeriod = registrationSelection.period;

  async function submitRegistration(event) {
    event.preventDefault();
    setRegistering(true);
    setError("");
    setNotice("");
    try {
      const periodId = selectedPeriod?.id;
      const result = await registerForActivity(id, periodId);
      const message = result?.message || "Đăng ký hoạt động thành công.";
      if (result?.data?.status === 1) {
        setActivity((current) => ({
          ...current,
          registeredCount: Number(current.registeredCount || 0) + 1,
          periods: current.periods?.map((period) => (
            Number(period.id) === Number(periodId)
              ? {
                ...period,
                registeredCount: Number(period.registeredCount || 0) + 1,
                classAllocations: period.classAllocations?.map((allocation) => (
                  allocation.classCode.toUpperCase() === studentClassCode
                    ? { ...allocation, registeredCount: Number(allocation.registeredCount || 0) + 1 }
                    : allocation
                )),
              }
              : period
          )),
        }));
      }
      setRegistrationComplete(true);
      setNotice(message);
      setToast(message);
    } catch (requestError) {
      setError(getActivityErrorMessage(requestError));
    } finally {
      setRegistering(false);
    }
  }

  async function reviewRegistration(registrationId, status) {
    setReviewingRegistrationId(registrationId);
    setReviewError("");
    try {
      await reviewActivityRegistration(id, registrationId, status);
      setPendingRegistrations((current) => current.filter((registration) => registration.id !== registrationId));
      if (status === 1) {
        setActivity((current) => ({ ...current, registeredCount: Number(current.registeredCount) + 1 }));
      }
    } catch (requestError) {
      setReviewError(getActivityErrorMessage(requestError));
    } finally {
      setReviewingRegistrationId(null);
    }
  }

  async function downloadAttachment(attachment) {
    try {
      const blob = await getActivityAttachmentFile(id, attachment.id);
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = attachment.filename;
      link.click();
      window.setTimeout(() => URL.revokeObjectURL(url), 1000);
    } catch (requestError) {
      setAttachmentError(formatResourceError(requestError, "tệp đính kèm"));
    }
  }

  async function stopActivity() {
    if (!window.confirm(`Ngừng hoạt động "${activity.title}"? Dữ liệu đăng ký sẽ được giữ lại.`)) return;
    try {
      await deleteActivity(id);
      setToast("Đã ngừng hoạt động; dữ liệu đăng ký được giữ lại.");
      setActivity((current) => ({ ...current, status: 0 }));
    } catch (requestError) {
      setError(getActivityErrorMessage(requestError));
    }
  }

  async function previewAttachment(attachment) {
    try {
      const blob = await getActivityAttachmentFile(id, attachment.id);
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.target = "_blank";
      link.rel = "noopener noreferrer";
      link.click();
      window.setTimeout(() => URL.revokeObjectURL(url), 60_000);
    } catch (requestError) {
      setAttachmentError(formatResourceError(requestError, "tệp đính kèm"));
    }
  }

  if (loading) {
    return <section className="activity-detail-page"><p className="activity-detail-feedback">Đang tải thông tin hoạt động...</p></section>;
  }

  if (error && !activity) {
    return (
      <section className="activity-detail-page">
        <div className="activity-detail-feedback is-error" role="alert">{error}</div>
        <Link className="activity-detail-back" to="/activities">← Quay lại danh sách hoạt động</Link>
      </section>
    );
  }

  if (!activity) {
    return <section className="activity-detail-page"><p className="activity-detail-feedback">Không tìm thấy hoạt động.</p></section>;
  }

  return (
    <section className="activity-detail-page">
      {toast && (
        <div className={`activity-detail-toast${isUploadFailureToast ? " is-error" : ""}`} role={isUploadFailureToast ? "alert" : "status"}>
          <span>{toast}</span>
          {isUploadFailureToast && (
            <button type="button" onClick={() => setToast("")} aria-label="Đóng thông báo">×</button>
          )}
        </div>
      )}
      {previewImage && (
        <div className="activity-image-viewer" role="dialog" aria-modal="true" aria-label="Xem ảnh đính kèm" onClick={() => setPreviewImage(null)}>
          <button type="button" className="activity-image-viewer__close" onClick={() => setPreviewImage(null)} aria-label="Đóng ảnh">×</button>
          <img src={previewImage.url} alt={previewImage.filename} onClick={(event) => event.stopPropagation()} />
          <p>{previewImage.filename}</p>
        </div>
      )}
      <div className="activity-detail-shell">
        <Link className="activity-detail-back" to="/activities">
          ← Quay lại danh sách hoạt động
        </Link>
        {attachmentCount > 0 ? null : attachmentsLoading ? (
          <p className="activity-detail-files-status" role="status">Đang kiểm tra tệp đính kèm...</p>
        ) : attachmentError ? (
          <p className="activity-detail-files-status is-error" role="alert">{attachmentError}</p>
        ) : (
          <p className="activity-detail-files-status" role="status">Chưa có tệp đính kèm được lưu cho hoạt động này.</p>
        )}

        <div className="activity-detail-layout">
          <div className="activity-detail-feature">
            {gallery.length > 0 && (
              <section className={`activity-detail-gallery${gallery.length === 1 ? " is-single" : ""}`} aria-label="Ảnh hoạt động">
                {gallery.map((image, index) => (
                  <button
                    type="button"
                    className={index === 0 ? "activity-detail-gallery__item is-featured" : "activity-detail-gallery__item"}
                    key={image.id}
                    onClick={() => setPreviewImage(image)}
                    aria-label={`Xem ảnh ${image.filename}`}
                  >
                    <img src={image.url} alt={image.filename} />
                    <span>{image.filename}</span>
                  </button>
                ))}
              </section>
            )}
            {gallery.length === 0 && (
              <div className="activity-detail-no-images" role="status">
                <img
                  src={getActivityFallbackImage(activity.activityCategory)}
                  alt={`Ảnh minh họa: ${activity.title}`}
                />
                <div>
                  <strong>{attachmentsLoading ? "Đang kiểm tra ảnh hoạt động..." : "Ảnh minh họa hoạt động"}</strong>
                  <p>
                    {attachmentError
                      ? "Ảnh thật chưa tải được; đang hiển thị ảnh minh họa theo loại hoạt động."
                      : "Ảnh bìa đã tải lên sẽ thay thế ảnh minh họa này."}
                  </p>
                </div>
              </div>
            )}
            {imagePreviewError && <p className="activity-detail-error" role="alert">{imagePreviewError}</p>}
          </div>

          <header className="activity-detail-hero">
            <div className="activity-detail-hero__meta">
              <p className="activity-detail-code">{activity.activityCode}</p>
              <div className="activity-detail-hero__badges">
                <span className={`activity-detail-state${activity.isDraft ? " is-draft" : getActivityState(activity) === "Đang diễn ra" ? " is-running" : ""}`}>
                  {activity.isDraft ? "Bản nháp" : getActivityState(activity)}
                </span>
              </div>
            </div>
            <h1>{activity.title}</h1>
            <div
              className="activity-detail-description"
              dangerouslySetInnerHTML={{ __html: sanitizeActivityHtml(activity.detail || "Hoạt động chưa có mô tả.") }}
            />
          </header>

          <main className="activity-detail-main">
            <section className="activity-detail-panel">
              <h2>Thông tin hoạt động</h2>
              <dl className="activity-detail-info">
                <div className="activity-detail-info__organizer">
                  <dt>Đơn vị tổ chức</dt>
                  <dd>{activity.organizer || "Chưa cập nhật"}</dd>
                </div>
                <div><dt>Bắt đầu</dt><dd>{formatDate(activity.timeBegin)}</dd></div>
                <div><dt>Kết thúc</dt><dd>{formatDate(activity.timeEnd)}</dd></div>
                <div>
                  <dt>Loại hoạt động</dt>
                  <dd><span className="activity-detail-info__category">{activity.activityCategory || "Chưa có loại hoạt động"}</span></dd>
                </div>
                <div>
                  <dt>Hình thức tham gia</dt>
                  <dd>
                    <span className={`activity-detail-info__participation${activity.participationType === "Bắt buộc" ? " is-required" : ""}`}>
                      {activity.participationType || "Tự nguyện"}
                    </span>
                  </dd>
                </div>
              </dl>
              <div className="activity-detail-capacity">
                <div>
                  <span>Số lượng đăng ký</span>
                  <strong>{activity.registeredCount}/{activity.slot} đã đăng ký</strong>
                </div>
                <span className="activity-detail-capacity__active">
                  {activity.registeredCount} tham gia
                </span>
                <div
                  className="activity-detail-capacity__track"
                  role="meter"
                  aria-label="Tỷ lệ chỗ đã đăng ký"
                  aria-valuemin="0"
                  aria-valuemax={activity.slot}
                  aria-valuenow={activity.registeredCount}
                >
                  <span
                    style={{
                      width: `${activity.slot > 0
                        ? Math.min(100, (activity.registeredCount / activity.slot) * 100)
                        : 0}%`,
                    }}
                  />
                </div>
              </div>
            </section>

            {activity.periods?.length > 0 && (
              <section id="activity-detail-periods" className="activity-detail-panel activity-detail-periods" aria-label="Các đợt hoạt động">
                <h2>Các đợt hoạt động</h2>
                <div className="activity-detail-periods__list">
                  {activity.periods.map((period) => {
                    const periodAttachments = getPeriodAttachments(period, periodAttachmentsById);
                    return (
                      <article key={period.id}>
                        <div className="activity-detail-periods__heading">
                          <h3>{period.name}</h3>
                          <span>{period.registeredCount || 0}/{period.capacity} chỗ</span>
                        </div>
                        <p><strong>Địa điểm:</strong> {period.location || activity.location || "Chưa cập nhật địa điểm"}</p>
                        <p><strong>Đăng ký:</strong> {formatDate(period.registrationBegin)} – {formatDate(period.registrationEnd)}</p>
                        <p><strong>Tổ chức:</strong> {formatDate(period.timeBegin)} – {formatDate(period.timeEnd)}</p>
                        {period.classAllocations?.length > 0 && (
                          <div className="activity-detail-period__allocations">
                            <strong>Chỉ tiêu theo lớp</strong>
                            <div>{period.classAllocations.map((allocation) => (
                              <span key={allocation.classCode}>
                                {allocation.classCode}: {allocation.registeredCount}/{allocation.capacity}
                              </span>
                            ))}</div>
                          </div>
                        )}
                        {periodAttachments.length > 0 && (
                          <div className="activity-detail-period__files">
                            <strong>Tệp đính kèm ({periodAttachments.length})</strong>
                            <ul aria-label={`Tệp đính kèm ${period.name}`}>
                              {periodAttachments.map((attachment) => {
                                const imagePreview = imagePreviews.find((image) => image.id === attachment.id);
                                return (
                                  <li key={attachment.id}>
                                    <span>{attachment.filename} · {formatFileSize(attachment.size)}</span>
                                    <div className="activity-detail-period__file-actions">
                                      {imagePreview && (
                                        <button type="button" onClick={() => setPreviewImage(imagePreview)}>Xem ảnh</button>
                                      )}
                                      <button type="button" onClick={() => downloadAttachment(attachment)}>Tải xuống</button>
                                    </div>
                                  </li>
                                );
                              })}
                            </ul>
                          </div>
                        )}
                      </article>
                    );
                  })}
                </div>
              </section>
            )}

            {canReviewRegistrations && (
              <section className="activity-detail-panel activity-registration-review">
                <h2>Duyệt đăng ký</h2>
                {reviewError && <p className="activity-detail-error" role="alert">{reviewError}</p>}
                {pendingRegistrations.length === 0 ? (
                  <p className="activity-detail-muted">Không có đăng ký nào đang chờ duyệt.</p>
                ) : (
                  <ul>
                    {pendingRegistrations.map((registration) => (
                      <li key={registration.id}>
                        <div>
                          <strong>{registration.studentName}</strong>
                          <span>{registration.studentCode} · {registration.periodName || "Hoạt động"}</span>
                        </div>
                        <div className="activity-registration-review__actions">
                          <button
                            type="button"
                            disabled={reviewingRegistrationId === registration.id}
                            onClick={() => reviewRegistration(registration.id, 1)}
                          >
                            Duyệt
                          </button>
                          <button
                            type="button"
                            className="is-danger"
                            disabled={reviewingRegistrationId === registration.id}
                            onClick={() => reviewRegistration(registration.id, 3)}
                          >
                            Từ chối
                          </button>
                        </div>
                      </li>
                    ))}
                  </ul>
                )}
              </section>
            )}
          </main>
          <aside className="activity-detail-sidebar">
            {canRegister && !activity.isDraft ? (
              <form className="activity-detail-panel activity-register-card" onSubmit={submitRegistration}>
                <button
                  type="submit"
                  disabled={registering || registrationComplete || Boolean(registrationSelection.error)}
                  aria-busy={registering}
                >
                  Đăng ký hoạt động
                </button>
                <div className="activity-register-card__availability">
                  <span>Còn trống:</span>
                  <strong>{Math.max(0, Number(activity.slot) - Number(activity.registeredCount))} / {activity.slot} chỗ</strong>
                </div>
                {registrationSelection.error && <p className="activity-detail-error" role="status">{registrationSelection.error}</p>}
                {notice && <p className="activity-detail-success" role="status">{notice}</p>}
                {error && <p className="activity-detail-error" role="alert">{error}</p>}
              </form>
            ) : (
              <section className="activity-detail-panel activity-detail-availability">
                <h2>Chỗ còn trống</h2>
                <strong>{Math.max(0, Number(activity.slot) - Number(activity.registeredCount))} / {activity.slot}</strong>
                <span>chỗ có thể đăng ký</span>
                {activity.requiresApproval && (
                  <p>Đăng ký cần được duyệt trước khi xác nhận.</p>
                )}
              </section>
            )}
            {(canReviewAll || canEditActivity) && (
              <section className="activity-detail-panel">
                <h2>Quản lý hoạt động</h2>
                <div style={{ display: "grid", gap: 8 }}>
                  {canEditActivity && (
                    <button type="button" onClick={() => navigate(`/activities/${encodeURIComponent(id)}/edit`)}>
                      Chỉnh sửa hoạt động
                    </button>
                  )}
                  {canReviewAll && Number(activity.status) !== 0 && (
                    <button type="button" onClick={stopActivity}>
                      Ngừng hoạt động
                    </button>
                  )}
                </div>
              </section>
            )}
            {unmatchedAttachments.length > 0 && (
              <section id="activity-detail-unmatched-files" className="activity-detail-panel activity-detail-legacy-files" aria-label="Tệp đính kèm">
                <h2>Tệp đính kèm</h2>
                <ul>
                  {unmatchedAttachments.map((attachment) => {
                    const isImage = attachment.contentType?.startsWith("image/");
                    const canPreview = attachment.contentType === "application/pdf" ||
                      attachment.contentType?.startsWith("text/");
                    const imagePreview = imagePreviews.find((image) => image.id === attachment.id);
                    return (
                      <li key={attachment.id}>
                        <div>
                          <strong>{attachment.filename}</strong>
                          <span>{formatFileSize(attachment.size)} · {attachment.contentType || "Tệp đính kèm"}</span>
                        </div>
                        <div className="activity-detail-legacy-files__actions">
                          {isImage && imagePreview && (
                            <button type="button" onClick={() => setPreviewImage(imagePreview)}>Xem ảnh</button>
                          )}
                          {canPreview && (
                            <button type="button" onClick={() => previewAttachment(attachment)}>Mở xem</button>
                          )}
                          <button type="button" onClick={() => downloadAttachment(attachment)}>Tải xuống</button>
                        </div>
                      </li>
                    );
                  })}
                </ul>
              </section>
            )}
          </aside>
        </div>
        {activity.isDraft && (
          <div className="activity-detail-draft-note">
            <p>Hoạt động này đang ở trạng thái bản nháp.</p>
            {canEditActivity && (
              <Link
                className="activity-detail-draft-edit"
                to={`/activities/${encodeURIComponent(id)}/edit`}
              >
                Chỉnh sửa bản nháp để lưu hoặc đăng hoạt động
              </Link>
            )}
          </div>
        )}
      </div>
    </section>
  );
}

function formatResourceError(error, resourceName) {
  if (error.response?.status === 404) {
    return `Không tìm thấy ${resourceName}. Máy chủ có thể chưa được cập nhật API tệp đính kèm.`;
  }
  return getActivityErrorMessage(error);
}

function getPeriodAttachments(period, attachmentsById) {
  const combined = new Map(
    (period.attachments || []).map((attachment) => [Number(attachment.id), attachment]),
  );
  for (const attachment of attachmentsById.get(Number(period.id)) || []) {
    combined.set(Number(attachment.id), attachment);
  }
  return [...combined.values()];
}

function formatFileSize(size) {
  return size < 1024 * 1024
    ? `${Math.max(1, Math.round(size / 1024))} KB`
    : `${(size / (1024 * 1024)).toFixed(1)} MB`;
}

function formatDate(value) {
  if (!value) return "Chưa xác định";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "Chưa xác định";
  return new Intl.DateTimeFormat("vi-VN", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(date);
}

function getActivityState(activity) {
  const now = Date.now();
  if (Number(activity.status) === 0) return "Đã ngừng";
  if (new Date(activity.timeEnd).getTime() <= now) return "Đã kết thúc";
  if (new Date(activity.timeBegin).getTime() <= now) return "Đang diễn ra";
  if (Number(activity.registeredCount) >= Number(activity.slot)) return "Đã đủ chỗ";
  return "Đang mở đăng ký";
}
