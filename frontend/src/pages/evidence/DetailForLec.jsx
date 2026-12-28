import React, { useEffect, useState } from 'react';
import { evidenceApi } from '../../services/evidenceService';
import EvidenceDetailNavigation from './EvidenceDetailNavigation';
import EvidenceImageGallery from './EvidenceImageGallery';
import './Evidence.css';

const REVIEW_STATUSES = ['Chờ phê duyệt', 'Đã phê duyệt', 'Đã từ chối', 'Cần bổ sung'];

export default function DetailForLec({ proof, onClose, onApprove, onReviewWithReason, canReview, hasReviewPermission = false, reviewError, isSaving, navigation }) {
  const [rejectionReason, setRejectionReason] = useState('');
  const [history, setHistory] = useState(null);
  const [historyError, setHistoryError] = useState(false);
  const evidenceId = proof?.id;

  useEffect(() => {
    if (!evidenceId) return;
    let active = true;
    evidenceApi.getDetail(evidenceId)
      .then((detail) => { if (active) setHistory(detail.review_history ?? []); })
      .catch(() => { if (active) setHistoryError(true); });
    return () => { active = false; };
  }, [evidenceId]);

  if (!proof) return null;

  const doneButton = (
    <button type="button" className="btn-custom btn-green btn-white-text" onClick={onClose} disabled={isSaving}>
      Xong
    </button>
  );

  const displayValue = (value) => value === undefined || value === null || value === '' ? 'Chưa cập nhật' : value;

  const initials = proof.name.trim().split(/\s+/).slice(-2).map((part) => part[0]).join('').toUpperCase();


  return (
    <>
      <header className="evidence-admin-detail-header">
        <div className="evidence-admin-identity">
          <span className="evidence-admin-avatar" aria-hidden="true">{initials}</span>
          <div>
            <h2>{proof.name}</h2>
            <p>{proof.studentId} · {proof.facultyClass}</p>
          </div>
          <span className={`evidence-admin-badge ${proof.statusStyle}`}>{proof.status}</span>
        </div>
        <EvidenceDetailNavigation {...navigation} disabled={isSaving || navigation.disabled} doneButton={doneButton} />
      </header>
      <div className="evidence-admin-detail-body">
        <section>
          <h3>Hoạt động</h3>
          <p><strong>{proof.event}</strong></p>
          <p className="evidence-admin-muted">{displayValue(proof.activityCode)} · Lượt đăng ký {displayValue(proof.registrationId)}</p>
          <dl className="evidence-admin-fields">
            <div><dt>Ngày nộp</dt><dd>{proof.submittedAt}</dd></div>
            <div><dt>Chuyên ngành</dt><dd>{displayValue(proof.major)}</dd></div>
            <div><dt>Năm học</dt><dd>{displayValue(proof.academicYear)}</dd></div>
            <div><dt>Học kỳ</dt><dd>{displayValue(proof.semester)}</dd></div>
          </dl>
          {proof.registrationEvidenceCount > 1 && <p className="evidence-duplicate-warning">Có {proof.registrationEvidenceCount} hồ sơ cùng lượt đăng ký.</p>}
          {proof.rejectionReason && <p className="evidence-review-reason">
            <strong>{proof.statusStyle === 'supplement' ? 'Yêu cầu bổ sung' : 'Lý do từ chối'}</strong><br />{proof.rejectionReason}
          </p>}
        </section>
        <section>
          <h3>Ảnh minh chứng</h3>
          <EvidenceImageGallery key={evidenceId} evidenceId={evidenceId} forReview />
        </section>
        <section className="evidence-admin-history">
          <h3>Lịch sử xử lý</h3>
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
      </div>
      <footer className="evidence-admin-review">
        {reviewError && <p role="alert">{reviewError}</p>}
        {isSaving && <p role="status">Đang lưu kết quả xử lý...</p>}
        {proof.isPending && hasReviewPermission && (
          <form className="evidence-review-form" onSubmit={(event) => {
            event.preventDefault();
            const reason = rejectionReason.trim();
            const status = Number(event.nativeEvent.submitter?.value);
            if (canReview && reason && [2, 3].includes(status)) onReviewWithReason(proof.id, status, reason);
          }}>
            <label htmlFor="evidence-rejection-reason">Lý do từ chối hoặc nội dung cần bổ sung</label>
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
              <button type="submit" value="2" className="btn-custom btn-orange btn-white-text" disabled={!canReview || !rejectionReason.trim()}>
                Từ chối minh chứng
              </button>
              <button type="submit" value="3" className="btn-custom btn-orange btn-white-text" disabled={!canReview || !rejectionReason.trim()}>
                Yêu cầu bổ sung
              </button>
              <button type="button" className="btn-custom btn-green btn-white-text" onClick={() => onApprove(proof.id)} disabled={!canReview}>
                Duyệt
              </button>
              {doneButton}
            </div>
          </form>
        )}
        {(!proof.isPending || !hasReviewPermission) && <div className="outer-btn-group">{doneButton}</div>}
      </footer>
    </>
  );
}
