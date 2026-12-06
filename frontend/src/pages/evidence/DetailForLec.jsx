import React, { useEffect, useState } from 'react';
import { evidenceApi } from '../../services/evidenceService';
import './Evidence.css';

const REVIEW_STATUSES = ['Chờ phê duyệt', 'Đã phê duyệt', 'Đã từ chối'];

export default function DetailForLec({ proof, onClose, onApprove, onReject, canReview, reviewError, isSaving }) {
  const [rejectionReason, setRejectionReason] = useState('');
  const [history, setHistory] = useState(null);
  const [historyError, setHistoryError] = useState(false);
  const [imageUrl, setImageUrl] = useState(null);
  const [imageError, setImageError] = useState('');
  const [imageLoading, setImageLoading] = useState(false);
  const evidenceId = proof?.id;

  useEffect(() => {
    if (!evidenceId) return;
    let active = true;
    evidenceApi.getDetail(evidenceId)
      .then((detail) => { if (active) setHistory(detail.review_history ?? []); })
      .catch(() => { if (active) setHistoryError(true); });
    return () => { active = false; };
  }, [evidenceId]);

  useEffect(() => {
    if (!evidenceId) return;
    const controller = new AbortController();
    let objectUrl;
    setImageUrl(null);
    setImageError('');
    setImageLoading(true);
    evidenceApi.getManagerEvidenceFile(evidenceId, controller.signal)
      .then((blob) => {
        if (controller.signal.aborted) return;
        objectUrl = URL.createObjectURL(blob);
        setImageUrl(objectUrl);
      })
      .catch((error) => {
        if (controller.signal.aborted) return;
        setImageError(error.response?.status === 404
          ? 'Minh chứng này chưa có ảnh đính kèm.'
          : 'Không thể tải ảnh minh chứng. Vui lòng mở lại để thử lại.');
      })
      .finally(() => {
        if (!controller.signal.aborted) setImageLoading(false);
      });
    return () => {
      controller.abort();
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [evidenceId]);

  if (!proof) return null;

  const displayValue = (value) => value === undefined || value === null || value === '' ? 'Chưa cập nhật' : value;

  return (
    <div className="modal-backdrop">
      <div className="detail-modal-container">
        {/* Khung 1: Thông tin sinh viên */}
        <div className="detail-card-box">
          <h2 className="text-large font-bold title-margin">Thông tin sinh viên</h2>
          <div className="detail-row">
            <span className="text-large font-bold label-width">Tên đầy đủ:</span>
            <div className="value-placeholder text-small">{proof.name}</div>
          </div>

          <div className="detail-row">
            <span className="text-large font-bold label-width">Mã số sinh viên:</span>
            <div className="value-placeholder text-small">{proof.studentId}</div>
          </div>

          <div className="detail-row">
            <span className="text-large font-bold label-width">Khoa - lớp:</span>
            <div className="value-placeholder text-small">{proof.facultyClass}</div>
          </div>

          <h2 className="text-large font-bold title-margin academic-info-heading">Thông tin học tập</h2>
          <div className="academic-info-grid">
            <div className="academic-info-item"><span>Chuyên ngành</span><strong>{displayValue(proof.major)}</strong></div>
            <div className="academic-info-item"><span>Năm học</span><strong>{displayValue(proof.academicYear)}</strong></div>
            <div className="academic-info-item"><span>Học kỳ</span><strong>{proof.semester != null ? `Học kỳ ${proof.semester}` : 'Chưa cập nhật'}</strong></div>
          </div>
        </div>

        {/* Khung 2: Thông tin sự kiện và minh chứng */}
        <div className="detail-card-box">
          <h2 className="text-large font-bold title-margin">
            Tên sự kiện: {proof.event}
          </h2>
          <p>Mã hoạt động: {displayValue(proof.activityCode)} · Lượt đăng ký: {displayValue(proof.registrationId)}</p>
          {proof.registrationEvidenceCount > 1 && (
            <p className="evidence-duplicate-warning">
              Có {proof.registrationEvidenceCount} hồ sơ cùng lượt đăng ký. Khi ghi nhận điểm, chỉ tính điểm hoạt động một lần cho lượt này.
            </p>
          )}

          <h2 className="text-large font-bold title-margin">
            Tình trạng của minh chứng
          </h2>

          <div className="uploaded-box text-small">
            {proof.status} · Ngày nộp: {proof.submittedAt}
          </div>
          {proof.rejectionReason && <p className="evidence-review-reason"><strong>Lý do từ chối</strong><br />{proof.rejectionReason}</p>}
          <div className="manager-evidence-image">
            {imageLoading && <p role="status">Đang tải ảnh minh chứng...</p>}
            {imageError && <p role="alert">{imageError}</p>}
            {imageUrl && (
              <a href={imageUrl} target="_blank" rel="noopener noreferrer" title="Xem ảnh đầy đủ">
                <img src={imageUrl} alt={`Minh chứng của ${proof.name}`} onError={() => {
                  setImageUrl(null);
                  setImageError('Không thể hiển thị ảnh minh chứng.');
                }} />
              </a>
            )}
          </div>

          <h2 className="text-large font-bold title-margin">
            Điểm của hoạt động: {proof.score}
          </h2>

          <h2 className="text-large font-bold title-margin">
            Thông tin cơ bản của sự kiện
          </h2>

          {/* Các nút hành động bên trong Khung 2 */}
          {reviewError && <p role="alert">{reviewError}</p>}
          {isSaving && <p role="status">Đang lưu kết quả xử lý...</p>}
          {proof.isPending && (
            <form className="evidence-review-form" onSubmit={(event) => {
              event.preventDefault();
              const reason = rejectionReason.trim();
              if (canReview && reason) onReject(proof.id, reason);
            }}>
              <label htmlFor="evidence-rejection-reason">Lý do từ chối (bắt buộc khi từ chối)</label>
              <textarea
                id="evidence-rejection-reason"
                rows={3}
                required
                maxLength={1000}
                placeholder="Nêu rõ vấn đề và nội dung sinh viên cần bổ sung."
                value={rejectionReason}
                disabled={!canReview}
                onChange={(event) => setRejectionReason(event.target.value)}
              />
              <div className="inner-btn-group">
                <button type="submit" className="btn-custom btn-orange btn-white-text" disabled={!canReview || !rejectionReason.trim()}>
                  Từ chối minh chứng
                </button>
                <button type="button" className="btn-custom btn-green btn-white-text" onClick={() => onApprove(proof.id)} disabled={!canReview}>
                  Duyệt
                </button>
              </div>
            </form>
          )}
        </div>

        <section className="detail-card-box">
          <h2 className="text-large font-bold title-margin">Lịch sử xử lý</h2>
          {historyError && <p role="alert">Không thể tải lịch sử xử lý.</p>}
          {!historyError && history === null && <p role="status">Đang tải lịch sử…</p>}
          {history?.length === 0 && <p>Chưa có lịch sử xử lý được ghi nhận.</p>}
          {history?.length > 0 && (
            <ul className="evidence-review-history">
              {history.map((entry) => (
                <li key={entry.id}>
                  <strong>{entry.reviewer_name || `Người dùng #${entry.reviewer_id}`}</strong>
                  {' · '}
                  <time dateTime={entry.reviewed_at}>
                    {new Date(entry.reviewed_at).toLocaleString('vi-VN', { timeZone: 'Asia/Ho_Chi_Minh' })}
                  </time>
                  <div>{REVIEW_STATUSES[entry.previous_status] ?? entry.previous_status} → {REVIEW_STATUSES[entry.new_status] ?? entry.new_status}</div>
                  {entry.reason && <div className="evidence-review-reason">Lý do: {entry.reason}</div>}
                </li>
              ))}
            </ul>
          )}
        </section>

        <div className="outer-btn-group">
          <button className="btn-custom btn-green btn-white-text" onClick={onClose} disabled={isSaving}>
            Xong
          </button>
        </div>
      </div>
    </div>
  );
}
