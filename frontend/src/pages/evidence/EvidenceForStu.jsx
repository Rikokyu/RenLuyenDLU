import React, { useCallback, useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { evidenceApi } from '../../services/evidenceService';
import { useCurrentUser } from '../../hooks/useAuth';
import DetailForStu from './DetailForStu';
import SubmitEvidence from './SubmitEvidence';
import './EvidenceStu.css';
import './EvidenceAdmin.css';
import { getRecentSchoolYears } from './evidenceSchoolYears';
import { parseFilterDate } from '../../utils/parseFilterDate';
import StudentDateInput from './StudentDateInput';
import { formatDate } from '../../utils/formatDate';

const REFRESH_INTERVAL_MS = 15_000;
const DEFAULT_SORT = { by: 'date', order: 'asc' };
const STATUS_LABELS = ['Chờ phê duyệt', 'Đã phê duyệt', 'Đã từ chối', 'Cần bổ sung'];

export default function EvidenceForStu() {
  const [selectedEvidence, setSelectedEvidence] = useState(null);
  const [showSubmitModal, setShowSubmitModal] = useState(false);
  const [editingEvidence, setEditingEvidence] = useState(null);

  const [searchQuery, setSearchQuery] = useState('');
  const [filtersOpen, setFiltersOpen] = useState(true);
  const [schoolYears] = useState(getRecentSchoolYears);
  const [schoolYear, setSchoolYear] = useState('');
  const [semester, setSemester] = useState('');
  const [fromDate, setFromDate] = useState('');
  const [toDate, setToDate] = useState('');
  const [sortOrder, setSortOrder] = useState('asc');

  const user = useCurrentUser();
  const [reviewerId, setReviewerId] = useState(null);
  const userId = ['ADMIN', 'STUDENT_AFFAIRS_ASSISTANT'].includes(user?.role) ? 27 : user?.id;
  const [evidenceList, setEvidenceList] = useState([]);
  const [stats, setStats] = useState({ total: 0, pending: 0, approved: 0, rejected: 0, needMore: 0 });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [loadError, setLoadError] = useState('');
  const [appliedSort, setAppliedSort] = useState(DEFAULT_SORT);
  const [appliedFilters, setAppliedFilters] = useState({});
  const activeRequest = useRef(null);
  const initialDetailOpened = useRef(false);

  useEffect(() => {
    if (!user?.id || !['STUDENT', 'CLASS_OFFICER', 'HOMEROOM_TEACHER'].includes(user.role)) return;
    const controller = new AbortController();
    setReviewerId(null);
    evidenceApi.checkReviewAccess(controller.signal)
      .then(() => {
        if (!controller.signal.aborted) setReviewerId(user.id);
      })
      .catch(() => {
        if (!controller.signal.aborted) setReviewerId(null);
      });
    return () => controller.abort();
  }, [user?.id, user?.role]);

  const loadEvidence = useCallback(async (filters, sort, background = false) => {
    if (!userId || (background && activeRequest.current)) return;
    activeRequest.current?.abort();
    const controller = new AbortController();
    activeRequest.current = controller;
    if (!background) {
      setLoading(true);
      setEvidenceList([]);
      setError('');
      setLoadError('');
    }
    try {
      const result = await evidenceApi.getStudentEvidences(
        { user_id: userId, ...filters, sort_by: sort.by, sort_order: sort.order },
        controller.signal,
      );
      if (controller.signal.aborted) return;
      const rows = result.data.map((item) => ({
        ...item,
        status: STATUS_LABELS[item.statusCode] || 'Không xác định',
      }));
      setEvidenceList(rows);
      if (!background) {
        if (!initialDetailOpened.current && rows.length) {
          initialDetailOpened.current = true;
          setSelectedEvidence(rows[0]);
        } else {
          setSelectedEvidence((current) => rows.find((row) => row.id === current?.id) ?? null);
        }
      }
      setStats(result.stats);
      setLoadError('');
    } catch (err) {
      if (!controller.signal.aborted && !background) {
        setLoadError(err.response?.data?.message || 'Không thể tải minh chứng. Vui lòng thử lại.');
      }
    } finally {
      if (activeRequest.current === controller) {
        activeRequest.current = null;
        if (!background) setLoading(false);
      }
    }
  }, [userId]);

  useEffect(() => {
    initialDetailOpened.current = false;
    setSelectedEvidence(null);
    setAppliedSort(DEFAULT_SORT);
    setAppliedFilters({});
    loadEvidence({}, DEFAULT_SORT);
    return () => {
      activeRequest.current?.abort();
      activeRequest.current = null;
    };
  }, [loadEvidence]);

  useEffect(() => {
    const refresh = () => {
      if (document.visibilityState === 'visible') loadEvidence(appliedFilters, appliedSort, true);
    };
    const timer = window.setInterval(refresh, REFRESH_INTERVAL_MS);
    document.addEventListener('visibilitychange', refresh);
    window.addEventListener('focus', refresh);
    return () => {
      window.clearInterval(timer);
      document.removeEventListener('visibilitychange', refresh);
      window.removeEventListener('focus', refresh);
    };
  }, [loadEvidence, appliedFilters, appliedSort]);

  function handleSearch(applySort = false, status = appliedFilters.status ?? '') {
    const from = parseFilterDate(fromDate);
    const to = parseFilterDate(toDate);
    if (from === null || to === null) {
      setError('Vui lòng nhập ngày hợp lệ theo định dạng dd/mm/yyyy.');
      return;
    }
    if (from && to && from > to) {
      setError('Ngày bắt đầu không được sau ngày kết thúc.');
      return;
    }
    const sort = applySort ? { by: DEFAULT_SORT.by, order: sortOrder } : appliedSort;
    if (applySort) setAppliedSort(sort);
    const filters = { search: searchQuery.trim(), from_date: from, to_date: to };
    if (schoolYear) filters.school_year = schoolYear;
    if (semester) filters.semester = Number(semester);
    if (status !== '') filters.status = status;
    setAppliedFilters(filters);
    loadEvidence(filters, sort);
  }

  function handleSubmitSuccess() {
    // Reload danh sach sau khi nop thanh cong
    loadEvidence(appliedFilters, appliedSort);
  }

  function handleReset() {
    const sort = DEFAULT_SORT;
    setSearchQuery('');
    setSchoolYear('');
    setSemester('');
    setFromDate('');
    setToDate('');
    setSortOrder(sort.order);
    setAppliedFilters({});
    setAppliedSort(sort);
    loadEvidence({}, sort);
  }

  const selectedIndex = evidenceList.findIndex((item) => item.id === selectedEvidence?.id);
  const selectedRow = evidenceList[selectedIndex];
  const cards = [
    { status: '', title: 'Tất cả minh chứng', count: stats.total },
    { status: 0, title: STATUS_LABELS[0], count: stats.pending, style: 'pending' },
    { status: 1, title: STATUS_LABELS[1], count: stats.approved, style: 'approved' },
    { status: 2, title: STATUS_LABELS[2], count: stats.rejected, style: 'rejected' },
    { status: 3, title: STATUS_LABELS[3], count: stats.needMore, style: 'supplement' },
  ];
  const canOpenClassReview = reviewerId !== null && reviewerId === user?.id;
  const applyFilters = (event) => {
    event.preventDefault();
    handleSearch(true);
  };

  return (
    <div className="evidence-stu-container evidence-container evidence-workspace evidence-student-workspace">
      <header className="evidence-admin-heading evidence-student-heading">
        <div>
          <h1>Minh chứng của tôi</h1>
          <p className="evidence-admin-muted">Nộp ảnh minh chứng và theo dõi kết quả xử lý.</p>
        </div>
        <button type="button" id="btn-submit-evidence" className="btn-custom btn-orange"
          onClick={() => setShowSubmitModal(true)}>+ Nộp minh chứng</button>
      </header>

      <div className="stats-container" aria-label="Thống kê minh chứng cá nhân">
        {cards.map(({ status, title, count, style }) => {
          const active = (appliedFilters.status ?? '') === status;
          return (
            <button key={status} type="button" className={`stat-box${active ? ' stat-box-selected' : ''}`}
              aria-pressed={active} onClick={() => handleSearch(false, active ? '' : status)} disabled={loading}>
              <span className={style ? `evidence-admin-badge ${style}` : 'evidence-admin-muted'}>{title}</span>
              <strong className="text-large">{count ?? 0}</strong>
            </button>
          );
        })}
      </div>

      <div className="evidence-admin-grid">
        <section className="evidence-admin-panel" aria-labelledby="student-evidence-list">
          <div className="evidence-admin-list-heading">
            <h2 id="student-evidence-list">Danh sách minh chứng</h2>
            <form className="evidence-admin-search evidence-student-search" onSubmit={applyFilters}>
              <input type="search" className="input-custom" aria-label="Tên hoặc mã hoạt động"
                placeholder="Tìm theo tên hoặc mã hoạt động" value={searchQuery}
                onChange={(event) => setSearchQuery(event.target.value)} />
              <button type="submit" className="btn-custom btn-green" disabled={loading}>Tìm</button>
              <button type="button" className="btn-custom" aria-expanded={filtersOpen}
                aria-controls="student-evidence-filters" onClick={() => setFiltersOpen((open) => !open)}>
                Bộ lọc
              </button>
            </form>
            <form className="filter-wrapper evidence-admin-filters" id="student-evidence-filters"
              hidden={!filtersOpen} onSubmit={applyFilters}>
              <label className="evidence-admin-filter-field">
                <span>Năm học</span>
                <select className="input-custom" value={schoolYear} onChange={(event) => setSchoolYear(event.target.value)}>
                  <option value="">Tất cả năm học</option>
                  {schoolYears.map((year) => <option key={year} value={year}>{year}</option>)}
                </select>
              </label>
              <label className="evidence-admin-filter-field">
                <span>Học kỳ</span>
                <select className="input-custom" value={semester} onChange={(event) => setSemester(event.target.value)}>
                  <option value="">Tất cả học kỳ</option>
                  {[1, 2, 3].map((term) => <option key={term} value={term}>Học kỳ {term}</option>)}
                </select>
              </label>
              <div className="evidence-admin-filter-field">
                <span>Từ ngày nộp</span>
                <StudentDateInput label="Từ ngày nộp" value={fromDate} onChange={setFromDate} />
              </div>
              <div className="evidence-admin-filter-field">
                <span>Đến ngày nộp</span>
                <StudentDateInput label="Đến ngày nộp" value={toDate} onChange={setToDate} />
              </div>
              <label className="evidence-admin-filter-field">
                <span>Sắp xếp theo ngày nộp</span>
                <select className="input-custom" value={sortOrder} onChange={(event) => setSortOrder(event.target.value)}>
                  <option value="asc">Cũ nhất trước</option>
                  <option value="desc">Mới nhất trước</option>
                </select>
              </label>
              <div className="filter-actions">
                <button type="button" className="btn-custom btn-orange" disabled={loading} onClick={handleReset}>Đặt lại</button>
              </div>
            </form>
          </div>
          {canOpenClassReview && (
            <div className="evidence-student-review-actions">
              <Link className="btn-custom btn-green evidence-review-link" to="/evidence/review">
                Duyệt minh chứng
              </Link>
            </div>
          )}
          {(error || loadError) && <p role="alert" className="evidence-admin-message">{error || loadError}</p>}
          {loading && <p role="status" className="evidence-admin-message">Đang tải minh chứng...</p>}
          {!loading && !loadError && evidenceList.length === 0 && (
            <p className="evidence-admin-empty">Không có minh chứng phù hợp.</p>
          )}
          <ul className="evidence-admin-list evidence-student-list" aria-label="Hồ sơ minh chứng">
            {evidenceList.map((item) => {
              const active = selectedEvidence?.id === item.id;
              const statusStyle = cards.find(({ status }) => status === item.statusCode)?.style ?? '';
              return (
                <li key={item.id} className={active ? 'is-current' : undefined}>
                  <button type="button" className="evidence-admin-item" aria-current={active ? 'true' : undefined}
                    onClick={() => setSelectedEvidence(item)}>
                    <span className="evidence-admin-item-content">
                      <strong>{item.event}</strong>
                      <small>{item.activityCode || '—'} · {formatDate(item.submitDate) || '—'}</small>
                      <small>{item.proofName || '—'}</small>
                    </span>
                    <span className={`evidence-admin-badge ${statusStyle}`}>{item.status}</span>
                  </button>
                </li>
              );
            })}
          </ul>
        </section>
        <section className="evidence-admin-panel" aria-label="Chi tiết minh chứng">
          {selectedEvidence ? (
            <DetailForStu
              key={selectedEvidence.id}
              data={selectedRow || selectedEvidence}
              navigation={{
                disabled: showSubmitModal || !!editingEvidence || loading,
                onPrevious: selectedIndex > 0 ? () => setSelectedEvidence(evidenceList[selectedIndex - 1]) : undefined,
                onNext: selectedIndex >= 0 && selectedIndex < evidenceList.length - 1
                  ? () => setSelectedEvidence(evidenceList[selectedIndex + 1])
                  : undefined,
              }}
              statusFromList={selectedRow?.statusCode}
              refreshKey={selectedRow?.statusCode ?? selectedEvidence.statusCode}
              onCancelled={() => {
                setSelectedEvidence((current) => current?.id === selectedEvidence.id ? null : current);
                loadEvidence(appliedFilters, appliedSort);
              }}
              onClose={() => setSelectedEvidence(null)}
              onEdit={setEditingEvidence}
            />
          ) : (
            <p className="evidence-admin-empty">Chọn một hồ sơ để xem chi tiết minh chứng.</p>
          )}
        </section>
      </div>

      {/* Modal Nop Minh Chung */}
      {(showSubmitModal || editingEvidence) && (
        <SubmitEvidence
          editingEvidence={editingEvidence}
          onClose={() => {
            setShowSubmitModal(false);
            setEditingEvidence(null);
          }}
          onSubmitSuccess={handleSubmitSuccess}
          targetUserId={userId}
        />
      )}
    </div>
  );
}
