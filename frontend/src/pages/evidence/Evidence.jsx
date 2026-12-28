import React, { useState, useEffect, useRef } from 'react';
import { Link } from 'react-router-dom';
import { apiClient } from '../../services/apiClient';
import { API_BASE_URL } from '../../services/apiConfig';
import { evidenceApi } from '../../services/evidenceService';
import { useCurrentUser } from '../../hooks/useAuth';
import DetailForLec from './DetailForLec';
import './Evidence.css';
import './EvidenceAdmin.css';
import { getRecentSchoolYears } from './evidenceSchoolYears';

const EVIDENCE_API_URL = `${API_BASE_URL}/evidences`;
const DEFAULT_FILTERS = { status: 0, sortBy: 'date', sortDirection: 'asc' };
const FIRST_PAGE = { page: 1, page_size: 20, total: 0 };


const formatDate = (value) => {
  if (!value) return '—';
  const datePart = String(value).slice(0, 10);
  const match = datePart.match(/^(\d{4})-(\d{2})-(\d{2})$/);
  return match ? `${match[3]}/${match[2]}/${match[1]}` : '—';
};

const toApiDate = (value) => {
  const match = String(value).trim().match(/^(\d{2})\/(\d{2})\/(\d{4})$/);
  if (!match) return null;
  const [, day, month, year] = match;
  const date = new Date(Number(year), Number(month) - 1, Number(day));
  if (date.getFullYear() !== Number(year) || date.getMonth() !== Number(month) - 1 || date.getDate() !== Number(day)) return null;
  return `${year}-${month}-${day}`;
};

const toDisplayDate = (value) => {
  if (!value) return '';
  const [year, month, day] = String(value).slice(0, 10).split('-');
  return year && month && day ? `${day}/${month}/${year}` : '';
};

export default function Evidence({ classReview = false }) {
  const role = useCurrentUser()?.role;
  const searchAfterFilters = classReview && ['STUDENT', 'CLASS_OFFICER'].includes(role);
  const [hasReviewPermission, setHasReviewPermission] = useState(false);
  const [data, setData] = useState([]);
  const [searchQuery, setSearchQuery] = useState('');
  const initialDetailOpened = useRef(false);
  const [filtersOpen, setFiltersOpen] = useState(false);
  const [selectedStatus, setSelectedStatus] = useState('0');
  const [selectedSchoolYear, setSelectedSchoolYear] = useState('');
  const [selectedSemester, setSelectedSemester] = useState('');
  const [schoolYears] = useState(getRecentSchoolYears);
  const [pagination, setPagination] = useState(FIRST_PAGE);
  const [listError, setListError] = useState('');
  const [fromDate, setFromDate] = useState('');
  const [toDate, setToDate] = useState('');
  const fromDatePickerRef = useRef(null);
  const toDatePickerRef = useRef(null);
  const [selectedFacultyId, setSelectedFacultyId] = useState('');
  const [selectedMajorId, setSelectedMajorId] = useState('');
  const [selectedClassId, setSelectedClassId] = useState('');
  const [faculties, setFaculties] = useState([]);
  const [majors, setMajors] = useState([]);
  const [classes, setClasses] = useState([]);
  const [selectedProof, setSelectedProof] = useState(null);
  const [selectedIds, setSelectedIds] = useState([]);
  const latestFilters = useRef(DEFAULT_FILTERS);
  const [appliedStatus, setAppliedStatus] = useState(0);
  const listRequest = useRef(0);
  const [isLoadingList, setIsLoadingList] = useState(false);
  const [isApproving, setIsApproving] = useState(false);
  const [updatingEvidenceId, setUpdatingEvidenceId] = useState(null);
  const [actionMessage, setActionMessage] = useState('');
  const [reviewError, setReviewError] = useState('');
  const [sortBy, setSortBy] = useState('date');
  const [sortDirection, setSortDirection] = useState('asc');

  // State thống kê từ API Backend
  const [stats, setStats] = useState({ total: 0, pending: 0, approved: 0, rejected: 0 });

  useEffect(() => {
    const controller = new AbortController();
    setHasReviewPermission(false);
    evidenceApi.checkReviewAccess(controller.signal)
      .then(() => {
        if (!controller.signal.aborted) setHasReviewPermission(true);
      })
      .catch(() => {
        if (!controller.signal.aborted) setHasReviewPermission(false);
      });
    return () => controller.abort();
  }, [role]);

  // 1. Hàm ánh xạ dữ liệu an toàn từ Backend sang Frontend
const mapBackendToFrontend = (item) => {
  if (!item) return null;

  // Lấy các object con an toàn (hỗ trợ cả chữ hoa và chữ thường)
  const registration = item.registration || item.Registration || {};
  const student = registration.student || registration.Student || {};
  const user = student.user || student.User || {};
  const classObj = student.class || student.Class || {};
  const majorObj = classObj.major || classObj.Major || {};
  const facultyObj = majorObj.faculty || majorObj.Faculty || {};
  const classYears = classObj.class_years || classObj.ClassYears || [];
  const currentClassYear = classYears[0] || {};
  const schoolYear = currentClassYear.school_year || currentClassYear.Year || currentClassYear.SchoolYear || {};
  const activity = registration.activity || registration.Activity || {};

  // Đọc Họ và Tên
  const firstName = user.first_name || user.FirstName || '';
  const lastName = user.last_name || user.LastName || '';
  const fullName = student.full_name || `${firstName} ${lastName}`.trim() || 'Sinh viên';

  // Mã sinh viên
  const studentCode = student.student_code || student.StudentCode || student.studentcode || 'Chưa cập nhật';

  // Tên Khoa & Lớp
  const facultyName = facultyObj.name || facultyObj.Name || '';
  const className = classObj.name || classObj.Name || '';
  const facultyClass = (facultyName && className)
    ? `${facultyName} - ${className}`
    : (facultyName || className || 'Chưa cập nhật');

  // Trạng thái minh chứng
  let statusText = 'Chờ phê duyệt';
  if (item.status === 1) statusText = 'Đã phê duyệt';
  if (item.status === 2) statusText = 'Đã từ chối';
  if (item.status === 3) statusText = 'Cần bổ sung';

  return {
    id: item.id,
    name: fullName,
    studentId: studentCode,
    facultyClass: facultyClass,
    major: majorObj.name || majorObj.Name || '',
    academicYear: schoolYear.year || schoolYear.Year || '',
    semester: schoolYear.semester ?? schoolYear.Semester,
    event: activity.title || activity.Title || 'Không có tên',
    activityCode: activity.activity_code,
    registrationId: item.id_ac_regis ?? registration.id,
    registrationEvidenceCount: item.registration_evidence_count ?? 0,
    proof: item.data ? 'Minh chứng đã tải lên' : 'Chưa nộp',
    submittedAt: formatDate(item.submitted_at),
    status: statusText,
    statusStyle: ({ 0: 'pending', 1: 'approved', 2: 'rejected', 3: 'supplement' })[item.status] ?? 'neutral',
    isPending: item.status === 0,
    rejectionReason: item.rejection_reason,
  };
};

  // 2. Gọi API lấy Thống kê 4 ô
  const fetchStats = async () => {
    try {
      const res = await apiClient.get(`${EVIDENCE_API_URL}/stats`);
      if (res.data?.status === 'success') {
        setStats(res.data.data);
      }
    } catch (err) {
      console.error('Lỗi lấy thống kê:', err);
    }
  };

  const fetchFilterOptions = async () => {
    try {
      const res = await apiClient.get(`${EVIDENCE_API_URL}/filters`);
      if (res.data?.status === 'success') {
        setFaculties(res.data.data.faculties || []);
        setMajors(res.data.data.majors || []);
        setClasses(res.data.data.classes || []);
      }
    } catch (err) {
      console.error('Lỗi khi tải danh sách khoa, chuyên ngành và lớp:', err);
    }
  };

  // 3. Gọi API lấy Danh sách Minh chứng
  const fetchEvidences = async (filters = latestFilters.current, page = 1, onPageLoaded) => {
    latestFilters.current = filters;
    setAppliedStatus(filters.status ?? null);
    const request = ++listRequest.current;
    setSelectedIds([]);
    setIsLoadingList(true);
    setListError('');
    try {
      const params = { page, page_size: FIRST_PAGE.page_size, sort_by: filters.sortBy, sort_direction: filters.sortDirection };
      if (filters.search) params.search = filters.search;
      if (filters.fromDate) params.from_date = filters.fromDate;
      if (filters.toDate) params.to_date = filters.toDate;
      if (filters.status !== undefined) params.status = filters.status;
      if (filters.facultyId) params.faculty_id = filters.facultyId;
      if (filters.majorId) params.major_id = filters.majorId;
      if (filters.classId) params.class_id = filters.classId;
      if (filters.schoolYear) params.school_year = filters.schoolYear;
      if (filters.semester) params.semester = filters.semester;

      const res = await apiClient.get(EVIDENCE_API_URL, { params });
      if (request !== listRequest.current) return;

      const rawList = Array.isArray(res.data?.data) ? res.data.data : [];
      const rows = rawList.map(mapBackendToFrontend).filter(Boolean);
      const nextPagination = res.data?.pagination || { ...FIRST_PAGE, total: rawList.length };
      setData(rows);
      setPagination(nextPagination);
      if (onPageLoaded) {
        onPageLoaded(rows, nextPagination.page);
      } else if (!initialDetailOpened.current && rows.length) {
        initialDetailOpened.current = true;
        setSelectedProof(rows[0]);
      } else {
        setSelectedProof((current) => rows.find((item) => item.id === current?.id) ?? null);
      }
    } catch (err) {
      if (request !== listRequest.current) return;
      console.error('Lỗi khi tải danh sách minh chứng:', err);
      if (onPageLoaded) {
        setReviewError('Không thể chuyển trang minh chứng. Vui lòng thử lại.');
        return;
      }
      setData([]);
      setListError('Không thể tải danh sách minh chứng. Vui lòng thử lại.');
    } finally {
      if (request === listRequest.current) setIsLoadingList(false);
    }
  };

  const handleSearch = () => {
    const normalizedFromDate = fromDate ? toApiDate(fromDate) : '';
    const normalizedToDate = toDate ? toApiDate(toDate) : '';
    if ((fromDate && !normalizedFromDate) || (toDate && !normalizedToDate)) {
      setActionMessage('Nhập ngày theo định dạng dd/MM/yyyy, ví dụ 09/09/2026.');
      return;
    }
    if (normalizedFromDate && normalizedToDate && normalizedFromDate > normalizedToDate) {
      setActionMessage('Ngày bắt đầu không được sau ngày kết thúc.');
      return;
    }
    const filters = {
      search: searchQuery.trim(),
      fromDate: normalizedFromDate,
      toDate: normalizedToDate,
      facultyId: selectedFacultyId,
      majorId: selectedMajorId,
      classId: selectedClassId,
      schoolYear: selectedSchoolYear,
      semester: selectedSemester,
      sortBy,
      sortDirection,
    };
    if (selectedStatus !== '') filters.status = Number(selectedStatus);
    fetchEvidences(filters);
  };

  const openDatePicker = (pickerRef) => {
    const picker = pickerRef.current;
    if (!picker) return;
    if (typeof picker.showPicker === 'function') picker.showPicker();
    else picker.click();
  };

  const handlePickedDate = (value, setDate) => {
    if (value) setDate(toDisplayDate(value));
  };

  const handleResetFilters = () => {
    setSearchQuery('');
    setSelectedStatus('0');
    setSelectedSchoolYear('');
    setSelectedSemester('');
    setSortBy('date');
    setSortDirection('asc');
    setFromDate('');
    setToDate('');
    setSelectedFacultyId('');
    setSelectedMajorId('');
    setSelectedClassId('');
    fetchEvidences(DEFAULT_FILTERS);
  };

  const handleStatsClick = (status) => {
    const filters = { ...latestFilters.current };
    if (status === null || filters.status === status) {
      delete filters.status;
    } else {
      filters.status = status;
    }
    setSelectedStatus(filters.status === undefined ? '' : String(filters.status));
    setSearchQuery(filters.search || '');
    setFromDate(toDisplayDate(filters.fromDate));
    setToDate(toDisplayDate(filters.toDate));
    setSelectedFacultyId(filters.facultyId || '');
    setSelectedMajorId(filters.majorId || '');
    setSelectedClassId(filters.classId || '');
    setSelectedSchoolYear(filters.schoolYear || '');
    setSelectedSemester(filters.semester || '');
    fetchEvidences(filters);
  };

  useEffect(() => {
    fetchStats();
    fetchEvidences(DEFAULT_FILTERS);
    fetchFilterOptions();
  }, []);

  const availableMajors = majors.filter((major) =>
    !selectedFacultyId || String(major.id_faculty ?? major.IdFaculty) === selectedFacultyId
  );
  const availableClasses = classes.filter((classItem) => {
    const classMajorID = classItem.id_major ?? classItem.IdMajor;
    if (selectedMajorId) return String(classMajorID) === selectedMajorId;
    if (selectedFacultyId) {
      const classMajor = majors.find((major) => String(major.id ?? major.ID) === String(classMajorID));
      return String(classMajor?.id_faculty ?? classMajor?.IdFaculty) === selectedFacultyId;
    }
    return true;
  });

  // Thống kê lấy trực tiếp từ Backend API
  const totalCount = stats.total;
  const pendingCount = stats.pending;
  const approvedCount = stats.approved;
  const rejectedCount = stats.rejected;

  // Lọc dữ liệu hiển thị
  const pageCount = Math.max(1, Math.ceil(pagination.total / pagination.page_size));

  // Hàm gọi API cập nhật trạng thái
  const updateStatusApi = async (evidenceId, newStatus, rejectionReason) => {
    if (isApproving || isLoadingList || updatingEvidenceId !== null) return;

    setUpdatingEvidenceId(evidenceId);
    setActionMessage('');
    setReviewError('');
    try {
      const response = await evidenceApi.updateStatus(evidenceId, newStatus, rejectionReason);
      setSelectedProof(null);
      await Promise.all([fetchStats(), fetchEvidences(undefined, pagination.page)]);
      setActionMessage(response.message || (newStatus === 3 ? 'Đã yêu cầu bổ sung minh chứng.' : newStatus === 1
        ? 'Đã duyệt minh chứng và lưu trạng thái.'
        : 'Đã từ chối minh chứng và lưu lý do.'));
    } catch (err) {
      console.error('Lỗi cập nhật trạng thái:', err);
      setReviewError(err.response?.data?.message || 'Không thể lưu trạng thái minh chứng. Vui lòng thử lại.');
    } finally {
      setUpdatingEvidenceId(null);
    }
  };

  const canReview = hasReviewPermission && !isApproving && updatingEvidenceId === null && !isLoadingList;
  const pendingIds = data.filter((item) => item.isPending).map((item) => item.id);
  const allPendingSelected = pendingIds.length > 0 && pendingIds.every((id) => selectedIds.includes(id));

  const toggleSelection = (id) => {
    if (!canReview) return;
    setSelectedIds((ids) => ids.includes(id)
      ? ids.filter((selectedId) => selectedId !== id)
      : [...ids, id]);
  };

  const openEvidenceDetail = (item) => {
    setReviewError('');
    setSelectedProof(item);
  };

  const selectedIndex = data.findIndex((item) => item.id === selectedProof?.id);
  const moveEvidenceDetail = (direction) => {
    if (!canReview || selectedIndex < 0) return;
    const neighbor = data[selectedIndex + direction];
    if (neighbor) {
      openEvidenceDetail(neighbor);
      return;
    }

    const targetPage = pagination.page + direction;
    if (targetPage < 1 || targetPage > pageCount) return;
    const currentId = selectedProof.id;
    setReviewError('');
    fetchEvidences(undefined, targetPage, (rows, loadedPage) => {
      const nextProof = loadedPage === targetPage && (direction > 0 ? rows[0] : rows.at(-1));
      setSelectedProof((current) => current?.id === currentId ? nextProof || null : current);
    });
  };

  const handleApproveSelected = async () => {
    if (!canReview || selectedIds.length === 0) return;
    if (!window.confirm(`Bạn có muốn duyệt ${selectedIds.length} hồ sơ đã chọn?`)) return;

    setIsApproving(true);
    setActionMessage('');
    try {
      const response = await apiClient.put(`${EVIDENCE_API_URL}/approve`, {
        evidence_ids: selectedIds,
      });
      const { updated_count, skipped_count } = response.data.data;
      await Promise.all([fetchStats(), fetchEvidences(undefined, pagination.page)]);
      setActionMessage(`Đã duyệt ${updated_count} hồ sơ. ${skipped_count} hồ sơ đã được xử lý trước đó.`);
    } catch (err) {
      console.error('Lỗi duyệt danh sách minh chứng:', err);
      setActionMessage(err.response?.data?.message || 'Không thể duyệt danh sách minh chứng.');
    } finally {
      setIsApproving(false);
    }
  };

  // Duyệt trong DetailForLec
  const handleDetailApprove = (id) => {
    const item = data.find((i) => i.id === id);
    if (item?.isPending) {
      updateStatusApi(item.id, 1);
    }
  };

  const handleDetailReviewWithReason = (id, status, reason) => {
    const item = data.find((i) => i.id === id);
    if (item?.isPending) {
      updateStatusApi(item.id, status, reason);
    }
  };

  const searchButton = <button type="submit" className="btn-custom btn-green">Tìm</button>;

  return (
    <div className={`evidence-container evidence-workspace${classReview ? ' evidence-class-review' : ''}`}>
      {!classReview && (
        <header className="evidence-admin-heading">
          <h1>Xác nhận minh chứng</h1>
        </header>
      )}
      {!classReview && (
        <div className="stats-container" aria-label="Thống kê minh chứng">
          <button
            type="button"
            className={`stat-box ${appliedStatus === null ? 'stat-box-selected' : ''}`}
            aria-pressed={appliedStatus === null}
            onClick={() => handleStatsClick(null)}
          >
            <span className="text-small text-black font-bold">Tất cả minh chứng</span>
            <span className="text-large text-black font-bold">{totalCount}</span>
          </button>
          <button
            type="button"
            className={`stat-box ${appliedStatus === 0 ? 'stat-box-selected' : ''}`}
            aria-pressed={appliedStatus === 0}
            onClick={() => handleStatsClick(0)}
          >
            <span className="text-small text-orange font-bold">Chờ phê duyệt</span>
            <span className="text-large text-black font-bold">{pendingCount}</span>
          </button>
          <button
            type="button"
            className={`stat-box ${appliedStatus === 1 ? 'stat-box-selected' : ''}`}
            aria-pressed={appliedStatus === 1}
            onClick={() => handleStatsClick(1)}
          >
            <span className="text-small text-green font-bold">Đã phê duyệt</span>
            <span className="text-large text-black font-bold">{approvedCount}</span>
          </button>
          <button
            type="button"
            className={`stat-box ${appliedStatus === 2 ? 'stat-box-selected' : ''}`}
            aria-pressed={appliedStatus === 2}
            onClick={() => handleStatsClick(2)}
          >
            <span className="text-small text-red font-bold">Đã từ chối</span>
            <span className="text-large text-black font-bold">{rejectedCount}</span>
          </button>
        </div>
      )}
      <div className="evidence-admin-grid">
        <section className="evidence-admin-panel evidence-admin-inbox" aria-labelledby="evidence-list-heading">
          <div className="evidence-admin-list-heading">
            <h2 id="evidence-list-heading">Danh sách minh chứng</h2>
            <form className="evidence-admin-search" onSubmit={(event) => {
              event.preventDefault();
              handleSearch();
            }}>
              <input
                type="search"
                className="input-custom"
                aria-label="Tìm minh chứng"
                placeholder="Tên, MSSV hoặc mã hoạt động"
                value={searchQuery}
                onChange={(event) => setSearchQuery(event.target.value)}
              />
              {!searchAfterFilters && searchButton}
              <button type="button" className="btn-custom"
                aria-expanded={filtersOpen} aria-controls="evidence-admin-filters"
                onClick={() => setFiltersOpen((open) => !open)}>Bộ lọc</button>
              {searchAfterFilters && searchButton}
            </form>
            <form className="filter-wrapper evidence-admin-filters" id="evidence-admin-filters"
              hidden={!filtersOpen} onSubmit={(event) => {
                event.preventDefault();
                handleSearch();
              }}>
              <label className="evidence-admin-filter-field">
                <span>Khoa</span>
                <select
                  className="input-custom select-faculty"
                  value={selectedFacultyId}
                  onChange={(e) => {
                    setSelectedFacultyId(e.target.value);
                    setSelectedMajorId('');
                    setSelectedClassId('');
                  }}
                >
                  <option value="">Tất cả khoa</option>
                  {faculties.map((faculty) => (
                    <option key={faculty.id} value={faculty.id}>{faculty.name}</option>
                  ))}
                </select>
              </label>
              <label className="evidence-admin-filter-field">
                <span>Lớp</span>
                <select
                  className="input-custom select-class"
                  value={selectedClassId}
                  onChange={(e) => setSelectedClassId(e.target.value)}
                >
                  <option value="">Tất cả lớp</option>
                  {availableClasses.map((classItem) => (
                    <option key={classItem.id} value={classItem.id}>{classItem.name}</option>
                  ))}
                </select>
              </label>
              <label className="evidence-admin-filter-field">
                <span>Chuyên ngành</span>
                <select
                  className="input-custom select-major"
                  value={selectedMajorId}
                  onChange={(e) => {
                    setSelectedMajorId(e.target.value);
                    setSelectedClassId('');
                  }}
                >
                  <option value="">Tất cả chuyên ngành</option>
                  {availableMajors.map((major) => (
                    <option key={major.id} value={major.id}>{major.name}</option>
                  ))}
                </select>
              </label>
              <label className="evidence-admin-filter-field">
                <span>Trạng thái</span>
                <select
                  className="input-custom select-status font-bold"
                  value={selectedStatus}
                  onChange={(e) => setSelectedStatus(e.target.value)}
                >
                  <option value="">Trạng thái</option>
                  <option value="0">Chờ phê duyệt</option>
                  <option value="1">Đã phê duyệt</option>
                  <option value="2">Đã từ chối</option>
                  <option value="3">Cần bổ sung</option>
                </select>
              </label>
              <label className="evidence-admin-filter-field">
                <span>Năm học</span>
                <select
                  className="input-custom select-major"
                  value={selectedSchoolYear}
                  onChange={(event) => setSelectedSchoolYear(event.target.value)}
                >
                  <option value="">Tất cả năm học</option>
                  {schoolYears.map((year) => (
                    <option key={year} value={year}>{year}</option>
                  ))}
                </select>
              </label>
              <label className="evidence-admin-filter-field">
                <span>Học kỳ</span>
                <select
                  className="input-custom select-major"
                  value={selectedSemester}
                  onChange={(event) => setSelectedSemester(event.target.value)}
                >
                  <option value="">Tất cả học kỳ</option>
                  {[1, 2, 3].map((semester) => (
                    <option key={semester} value={semester}>Học kỳ {semester}</option>
                  ))}
                </select>
              </label>
              <div className="date-picker-group text-small">
                <span>Từ ngày</span>
                <input
                  type="text"
                  inputMode="numeric"
                  className="input-custom date-input"
                  placeholder="dd/MM/yyyy"
                  aria-label="Từ ngày (dd/MM/yyyy)"
                  value={fromDate}
                  onChange={(e) => setFromDate(e.target.value)}
                />
                <span className="date-picker-control">
                  <button type="button" className="date-picker-button" aria-label="Chọn ngày bắt đầu" onClick={() => openDatePicker(fromDatePickerRef)}>▦</button>
                  <input ref={fromDatePickerRef} className="date-picker-native" type="date" value={toApiDate(fromDate) || ''} onChange={(e) => handlePickedDate(e.target.value, setFromDate)} tabIndex={-1} aria-hidden="true" />
                </span>
                <span>Đến ngày</span>
                <input
                  type="text"
                  inputMode="numeric"
                  className="input-custom date-input"
                  placeholder="dd/MM/yyyy"
                  aria-label="Đến ngày (dd/MM/yyyy)"
                  value={toDate}
                  onChange={(e) => setToDate(e.target.value)}
                />
                <span className="date-picker-control">
                  <button type="button" className="date-picker-button" aria-label="Chọn ngày kết thúc" onClick={() => openDatePicker(toDatePickerRef)}>▦</button>
                  <input ref={toDatePickerRef} className="date-picker-native" type="date" value={toApiDate(toDate) || ''} onChange={(e) => handlePickedDate(e.target.value, setToDate)} tabIndex={-1} aria-hidden="true" />
                </span>
              </div>
              <div className="evidence-admin-filter-sort" role="group" aria-label="Sắp xếp minh chứng">
                <label className="evidence-admin-filter-field">
                  <span>Sắp xếp theo</span>
                  <select className="input-custom" value={sortBy} onChange={(event) => setSortBy(event.target.value)}>
                    <option value="name">Tên</option>
                    <option value="date">Ngày nộp</option>
                  </select>
                </label>
                <label className="evidence-admin-filter-field">
                  <span>Thứ tự</span>
                  <select className="input-custom" value={sortDirection} onChange={(event) => setSortDirection(event.target.value)}>
                    <option value="asc">Tăng dần</option>
                    <option value="desc">Giảm dần</option>
                  </select>
                </label>
              </div>
              <div className="filter-actions">
                <button type="button" className="btn-custom btn-orange" onClick={handleResetFilters}>Đặt lại</button>
              </div>
            </form>
          </div>
          {hasReviewPermission && (
            <div className="action-row">
              <button
                type="button"
                className="btn-custom btn-white-bg text-black"
                disabled={!canReview || pendingIds.length === 0}
                aria-pressed={allPendingSelected}
                title="Chọn các hồ sơ chờ phê duyệt trên trang hiện tại"
                onClick={() => setSelectedIds(allPendingSelected ? [] : pendingIds)}
              >
                {allPendingSelected ? 'Bỏ chọn tất cả' : 'Chọn tất cả'}
                {pendingIds.length > 0 && ` (${pendingIds.length})`}
              </button>
              <button
                type="button"
                className="btn-custom btn-green btn-white-text"
                onClick={handleApproveSelected}
                disabled={!canReview || selectedIds.length === 0}
                aria-busy={isApproving}
              >
                {isApproving ? 'Đang duyệt...' : selectedIds.length
                  ? `Duyệt ${selectedIds.length} hồ sơ đã chọn`
                  : 'Duyệt hồ sơ đã chọn'}
              </button>
              {actionMessage && <span className="action-message" role="status">{actionMessage}</span>}
            </div>
          )}

          <p className="evidence-results" role="status">
            {isLoadingList ? 'Đang tải danh sách…' : !listError && `Kết quả theo bộ lọc: ${pagination.total} hồ sơ`}
          </p>
          {listError && <p className="evidence-admin-message" role="alert">{listError}</p>}
          {!listError && (
            <ul className="evidence-admin-list" aria-label="Hồ sơ minh chứng">
              {data.map((item) => {
                const active = selectedProof?.id === item.id;
                const initials = item.name.trim().split(/\s+/).slice(-2).map((part) => part[0]).join('').toUpperCase();
                return (
                  <li key={item.id} className={active ? 'is-current' : undefined}>
                    {hasReviewPermission && item.isPending && <input type="checkbox" aria-label={`Chọn minh chứng của ${item.name}`}
                      checked={selectedIds.includes(item.id)} onChange={() => toggleSelection(item.id)} disabled={!canReview} />}
                    <button type="button" className="evidence-admin-item" aria-current={active ? 'true' : undefined}
                      onClick={() => openEvidenceDetail(item)} title={item.proof} disabled={updatingEvidenceId !== null}>
                      <span className="evidence-admin-avatar" aria-hidden="true">{initials}</span>
                      <span className="evidence-admin-item-content">
                        <strong>{item.name} <small>{item.studentId}</small></strong>
                        <span>{item.event}</span>
                        <small>{item.activityCode || '—'} · Lượt {item.registrationId ?? '—'} · {item.submittedAt}</small>
                        {item.registrationEvidenceCount > 1 && <small>{item.registrationEvidenceCount} hồ sơ cùng lượt</small>}
                      </span>
                      <span className={`evidence-admin-badge ${item.statusStyle}`}>{item.status}</span>
                    </button>
                  </li>
                );
              })}
            </ul>
          )}
          {!data.length && !isLoadingList && !listError && <p className="evidence-admin-empty">Không có minh chứng phù hợp.</p>}
          {pageCount > 1 && !listError && (
            <nav className="evidence-pagination" aria-label="Phân trang minh chứng">
              <button type="button" className="btn-custom" disabled={!canReview || pagination.page === 1}
                onClick={() => fetchEvidences(undefined, pagination.page - 1)}>Trang trước</button>
              <span>Trang {pagination.page} / {pageCount}</span>
              <button type="button" className="btn-custom" disabled={!canReview || pagination.page === pageCount}
                onClick={() => fetchEvidences(undefined, pagination.page + 1)}>Trang sau</button>
            </nav>
          )}
        </section>
        <section className="evidence-admin-panel evidence-admin-preview" aria-label="Chi tiết minh chứng">
          {selectedProof ? (
            <DetailForLec
              key={selectedProof.id}
              proof={selectedProof}
              navigation={{
                disabled: !canReview,
                onPrevious: selectedIndex >= 0 && (selectedIndex > 0 || pagination.page > 1)
                  ? () => moveEvidenceDetail(-1)
                  : undefined,
                onNext: selectedIndex >= 0 && (selectedIndex < data.length - 1 || pagination.page < pageCount)
                  ? () => moveEvidenceDetail(1)
                  : undefined,
              }}
              onClose={() => setSelectedProof(null)}
              onApprove={handleDetailApprove}
              onReviewWithReason={handleDetailReviewWithReason}
              canReview={canReview && data.some((item) => item.id === selectedProof.id && item.isPending)}
              hasReviewPermission={hasReviewPermission}
              reviewError={reviewError}
              isSaving={updatingEvidenceId === selectedProof.id}
            />
          ) : (
            <p className="evidence-admin-empty">Chọn một hồ sơ để xem chi tiết minh chứng.</p>
          )}
        </section>
      </div>
      {classReview && (
        <div className="evidence-admin-heading evidence-class-review-back">
          <Link to="/evidence/student">← Về trang minh chứng cá nhân</Link>
        </div>
      )}
    </div>
  );
}
