import React, { useEffect, useState } from "react";
import { evidenceApi } from "../../services/evidenceService";
import { sanitizeActivityHtml } from "../activities/activityDescription";
import EvidenceDetailNavigation from "./EvidenceDetailNavigation";
import EvidenceImageGallery from "./EvidenceImageGallery";

const STATUS_LABELS = {
  0: "Chờ phê duyệt",
  1: "Đã phê duyệt",
  2: "Đã từ chối",
  3: "Cần bổ sung",
};
const STATUS_STYLES = ["pending", "approved", "rejected", "supplement"];

export default function DetailForStu({ data, statusFromList, refreshKey, onClose, onCancelled, onEdit, navigation }) {
  const [cancelling, setCancelling] = useState(false);
  const [detail, setDetail] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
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

  const item = detail || data || {};
  const listedStatus = statusFromList ?? item.statusCode ?? item.status ?? 0;
  const statusCode = detail?.statusCode ?? listedStatus;
  const statusLabel = STATUS_LABELS[statusCode] || "Không xác định";
  const canCancel = !loading && !!detail && [0, 3].includes(statusCode) && [0, 3].includes(detail.statusCode);
  const canEdit = !loading && statusCode === 3 && detail?.canEdit;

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

  const doneButton = (
    <button type="button" className="btn-stu btn-orange" onClick={onClose} disabled={cancelling}>
      Xong
    </button>
  );

  return (
    <>
      <header className="evidence-admin-detail-header">
        <div className="evidence-admin-identity">
          <div>
            <h2>{item.studentName || "Chi tiết minh chứng"}</h2>
            <p>{item.studentId || item.student_code || "—"} · {item.facultyClass || "—"}</p>
          </div>
          <span className={`evidence-admin-badge ${STATUS_STYLES[statusCode] ?? ""}`}>{statusLabel}</span>
        </div>
        <EvidenceDetailNavigation {...navigation} disabled={cancelling || navigation.disabled} doneButton={doneButton} />
      </header>
      {error && <p role="alert" className="evidence-admin-message">{error}</p>}
      {loading && <p role="status" className="evidence-admin-message">Đang tải chi tiết.</p>}
      {!loading && (
        <div className="evidence-admin-detail-body">
          <section>
            <h3>Hoạt động</h3>
            <p><strong>{item.event || item.title || "—"}</strong></p>
            <p className="evidence-admin-muted">{item.activityCode || "—"}</p>
            <dl className="evidence-admin-fields">
              <div><dt>Ngày nộp</dt><dd>{item.submitDate || item.submittedAt || "—"}</dd></div>
              <div><dt>Tên tệp</dt><dd>{item.proofName || item.proof_name || "—"}</dd></div>
            </dl>
            {item.description && (
              <>
                <h3>Mô tả hoạt động</h3>
                <div
                  className="evidence-admin-activity-description"
                  dangerouslySetInnerHTML={{ __html: sanitizeActivityHtml(item.description) }}
                />
              </>
            )}
            {statusCode === 3 && (
              <div className="evidence-student-rejection">
                <h3>Yêu cầu bổ sung</h3>
                <p className="evidence-review-reason">{item.rejectionReason || "Vui lòng bổ sung ảnh minh chứng."}</p>
              </div>
            )}
            {statusCode === 2 && (
              <div className="evidence-student-rejection">
                <h3>Lý do từ chối</h3>
                <p className="evidence-review-reason">{item.rejectionReason || "Hồ sơ này chưa có lý do từ chối được lưu."}</p>
                <h3>Hướng dẫn bổ sung</h3>
                <p>Hãy liên hệ người phụ trách hoạt động nếu cần làm rõ lý do từ chối hoặc được hướng dẫn bổ sung.</p>
              </div>
            )}
          </section>
          <section>
            <h3>Ảnh minh chứng</h3>
            {evidenceId && <EvidenceImageGallery key={evidenceId} evidenceId={evidenceId} />}
          </section>
        </div>
      )}
      <footer className="evidence-admin-review">
        <div className="outer-btn-group">
          {canEdit && (
            <button type="button" className="btn-stu btn-orange" disabled={cancelling} onClick={() => onEdit(detail)}>
              Chỉnh sửa minh chứng
            </button>
          )}
          <button type="button" className="btn-stu btn-green" disabled={!canCancel || cancelling} onClick={handleCancel}
            title={statusCode === 1 ? "Minh chứng đã được phê duyệt." : statusCode === 2 ? "Minh chứng đã bị từ chối." : undefined}>
            {cancelling ? "Đang hủy..." : "Hủy minh chứng"}
          </button>
          {doneButton}
        </div>
      </footer>
    </>
  );
}
