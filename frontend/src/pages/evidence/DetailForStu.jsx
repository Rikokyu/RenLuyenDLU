import React, { useEffect, useState } from "react";
import { evidenceApi } from "../../services/evidenceService";
import { getAuthToken } from "../../store/authStore";

const STATUS_LABELS = {
  0: "Chờ phê duyệt",
  1: "Đã phê duyệt",
  2: "Đã từ chối",
  3: "Cần bổ sung",
};
const STATUS_COLORS = {
  0: "light-dark(#ff6a38, #ffad83)",
  1: "light-dark(#00a859, #75e2af)",
  2: "light-dark(#ff0000, #ff9898)",
  3: "light-dark(#a855f7, #d8b4fe)",
};

export default function DetailForStu({ data, statusFromList, refreshKey, onClose, onCancelled }) {
  const [cancelling, setCancelling] = useState(false);
  const [detail, setDetail] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [imgSrc, setImgSrc] = useState(null);
  const [imgLoading, setImgLoading] = useState(false);
  const [imgError, setImgError] = useState(false);

  const evidenceId = data?.id;

  // Load chi tiet tu API
  useEffect(() => {
    if (!evidenceId) {
      setDetail(data);
      setLoading(false);
      return;
    }
    let cancelled = false;
    evidenceApi
      .getStudentEvidenceDetail(evidenceId)
      .then((d) => {
        if (!cancelled) {
          setDetail(d);
          setError("");
        }
      })
      .catch((err) => {
        if (!cancelled)
          setError(err.response?.data?.message || "Không thể tải chi tiết minh chứng.");
      })
      .finally(() => { if (!cancelled) setLoading(false); });
    return () => { cancelled = true; };
  }, [evidenceId, refreshKey]);

  // Load anh minh chung (can Bearer token, dung fetch manual)
  useEffect(() => {
    if (!evidenceId) return;
    // Chi load khi co anh
    let objectUrl = null;
    let cancelled = false;
    setImgSrc(null);
    setImgLoading(true);
    setImgError(false);
    const fileUrl = evidenceApi.getEvidenceFileUrl(evidenceId);
    const token = getAuthToken();
    fetch(fileUrl, { headers: token ? { Authorization: `Bearer ${token}` } : {} })
      .then((res) => {
        if (!res.ok) throw new Error("no_file");
        return res.blob();
      })
      .then((blob) => {
        if (cancelled) return;
        objectUrl = URL.createObjectURL(blob);
        setImgSrc(objectUrl);
      })
      .catch(() => {
        if (!cancelled) setImgError(true);
      })
      .finally(() => { if (!cancelled) setImgLoading(false); });
    return () => {
      cancelled = true;
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [evidenceId]);

  const item = detail || data || {};
  const listedStatus = statusFromList ?? item.statusCode ?? item.status ?? 0;
  const statusCode = [1, 2].includes(detail?.statusCode) ? detail.statusCode : listedStatus;
  const statusLabel = STATUS_LABELS[statusCode] || "Không xác định";
  const statusColor = STATUS_COLORS[statusCode] || "light-dark(#888, var(--text-muted))";
  const canCancel = !loading && !!detail && [0, 3].includes(statusCode) && [0, 3].includes(detail.statusCode);

  async function handleCancel() {
    if (!canCancel || cancelling) return;
    setCancelling(true);
    setError('');
    try {
      await evidenceApi.cancelStudentEvidence(evidenceId);
      onCancelled();
    } catch (err) {
      setError(err.response?.data?.message || 'Không thể hủy minh chứng. Vui lòng thử lại.');
      if (err.response?.status === 409) {
        setDetail(current => ({ ...current, statusCode: err.response.data.statusCode ?? null }));
      }
    } finally {
      setCancelling(false);
    }
  }

  return (
    <div className="modal-overlay-stu" onClick={(e) => e.target === e.currentTarget && onClose()}>
      <div className="modal-content-stu detail-modal">
        {/* Header */}
        <div className="modal-title-bar">
          <h2 className="text-large font-bold">Chi tiết minh chứng</h2>
          <button className="btn-modal-close" onClick={onClose} title="Đóng" aria-label="Đóng cửa sổ chi tiết minh chứng">&#x2715;</button>
        </div>

        {error && <p role="alert" className="student-evidence-error">{error}</p>}
        {loading && <p role="status" style={{ textAlign: "center", padding: "20px" }}>Đang tải chi tiết…</p>}

        {!loading && (
          <>
            {/* Khung 1: Thông tin sinh viên */}
            <div className="detail-box-border">
              <p className="detail-section-title">Thông tin sinh viên</p>
              <div className="info-row-stu">
                <span className="info-label-stu">Họ tên:</span>
                <div className="pill-placeholder">{item.studentName || "—"}</div>
              </div>
              <div className="info-row-stu">
                <span className="info-label-stu">Mã số sinh viên:</span>
                <div className="pill-placeholder">{item.studentId || item.student_code || "—"}</div>
              </div>
              <div className="info-row-stu">
                <span className="info-label-stu">Lớp:</span>
                <div className="pill-placeholder">{item.facultyClass || "—"}</div>
              </div>
            </div>

            {/* Khung 2: Thong tin Hoat dong */}
            <div className="detail-box-border">
              <p className="detail-section-title">Hoạt động</p>
              <h3 className="text-large font-bold">{item.event || item.title || "—"}</h3>
              {item.activityCode && (
                <p style={{ color: "light-dark(#555, var(--text-muted))", fontSize: "14px" }}>Mã hoạt động: {item.activityCode}</p>
              )}
              <div className="info-row-stu">
                <span className="info-label-stu">Điểm rèn luyện:</span>
                <div className="pill-placeholder score-pill">{item.score ?? 0} điểm</div>
              </div>
              <div className="info-row-stu">
                <span className="info-label-stu">Ngày nộp:</span>
                <div className="pill-placeholder">{item.submitDate || item.submittedAt || "—"}</div>
              </div>
              {item.description && (
                <div className="info-row-stu">
                  <span className="info-label-stu">Mô tả:</span>
                  <div className="pill-placeholder" style={{ height: "auto", minHeight: "40px", padding: "10px 20px" }}>
                    {item.description}
                  </div>
                </div>
              )}
            </div>

            {/* Khung 3: Minh chung & Anh */}
            <div className="detail-box-border">
              <p className="detail-section-title">Minh chứng</p>
              <div className="info-row-stu">
                <span className="info-label-stu">Tên tệp:</span>
                <div className="pill-placeholder">{item.proofName || item.proof_name || "—"}</div>
              </div>
              <div className="info-row-stu">
                <span className="info-label-stu">Trạng thái:</span>
                <div className="pill-placeholder" style={{ color: statusColor, fontWeight: "bold" }}>
                  {statusLabel}
                </div>
              </div>

              {statusCode === 2 && (
                <section>
                  <p className="detail-section-title">Lý do từ chối</p>
                  <p style={{ whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}>
                    {item.rejectionReason || "Hồ sơ này chưa có lý do từ chối được lưu."}
                  </p>
                  <p className="detail-section-title">Hướng dẫn bổ sung</p>
                  <p>Hãy liên hệ người phụ trách hoạt động nếu cần làm rõ lý do từ chối hoặc được hướng dẫn bổ sung.</p>
                </section>
              )}

              {/* Hien thi anh */}
              <div className="evidence-image-box">
                {imgLoading && (
                  <div className="img-loading-placeholder">Đang tải ảnh minh chứng…</div>
                )}
                {!imgLoading && imgError && (
                  <div className="img-loading-placeholder img-no-file">
                    Minh chứng này chưa có ảnh đính kèm.
                  </div>
                )}
                {!imgLoading && imgSrc && (
                  <a href={imgSrc} target="_blank" rel="noopener noreferrer" title="Xem ảnh kích thước đầy đủ">
                    <img
                      src={imgSrc}
                      alt={`Minh chứng: ${item.proofName || "ảnh minh chứng"}`}
                      className="evidence-preview-img"
                    />
                  </a>
                )}
              </div>
            </div>
          </>
        )}

        {/* Nut hanh dong */}
        <div className="modal-actions-right">
          <button className="btn-stu btn-orange" onClick={onClose}>Thoát</button>
          <button className="btn-stu btn-green" disabled={!canCancel || cancelling} onClick={handleCancel}
            title={statusCode === 1 ? 'Minh chứng đã được phê duyệt, không thể hủy.' : statusCode === 2 ? 'Minh chứng đã bị từ chối, không thể hủy.' : undefined}>
            {cancelling ? 'Đang hủy...' : 'Hủy minh chứng'}
          </button>
        </div>
      </div>
    </div>
  );
}
