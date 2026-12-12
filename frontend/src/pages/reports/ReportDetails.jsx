import { useEffect, useRef, useState } from "react";
import { getReportDetails, getReportExport } from "../../services/reportService";
import { saveReportExcel } from "../../utils/reportExport";
import { reportStatuses, reportTimestamp } from "./reportPresentation";

const emptyFilters = { search: "", majorId: "", classId: "", status: "" };
const headers = ["MSSV", "Sinh viên", "Lớp", "Chuyên ngành", "Mã HĐ", "Hoạt động", "Giờ nộp", "Trạng thái"];

export default function ReportDetails({ classSelection }) {
  const [draft, setDraft] = useState(emptyFilters);
  const [query, setQuery] = useState({ ...emptyFilters, page: 1 });
  const [data, setData] = useState(null);
  const [classes, setClasses] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [exporting, setExporting] = useState("");
  const [notice, setNotice] = useState(null);
  const exportRequest = useRef(null);

  useEffect(() => () => exportRequest.current?.abort(), []);
  useEffect(() => {
    if (!classSelection) return;
    const selection = { ...emptyFilters, classId: String(classSelection.id) };
    setDraft(selection);
    setQuery({ ...selection, page: 1 });
  }, [classSelection]);

  useEffect(() => {
    const request = new AbortController();
    setLoading(true);
    setError("");
    setNotice(null);
    getReportDetails({ ...query, signal: request.signal })
      .then((result) => {
        if (request.signal.aborted) return;
        setData(result);
        setClasses(result.classes);
      })
      .catch((err) => {
        if (!request.signal.aborted) {
          setData(null);
          setError(err.response?.data?.message || "Không thể tải danh sách minh chứng.");
        }
      })
      .finally(() => { if (!request.signal.aborted) setLoading(false); });
    return () => request.abort();
  }, [query]);

  async function exportDetails(format) {
    if (loading || !data?.total || exportRequest.current) return;
    const request = new AbortController();
    exportRequest.current = request;
    setExporting(format);
    setNotice(null);
    try {
      const result = await getReportExport({ ...query, signal: request.signal });
      if (request.signal.aborted) return;
      if (format === "PDF") {
        const { downloadEvidenceReport } = await import("./reportPdfExports");
        if (request.signal.aborted) return;
        downloadEvidenceReport(result, query);
      } else {
        await saveReportExcel(result, query, { signal: request.signal });
      }
      if (!request.signal.aborted) setNotice({ text: "Đã xuất " + result.total + " hồ sơ." });
    } catch (err) {
      if (!request.signal.aborted) {
        setNotice({ error: true, text: err.response?.data?.message || err.message || "Không thể xuất minh chứng." });
      }
    } finally {
      exportRequest.current = null;
      if (!request.signal.aborted) setExporting("");
    }
  }

  const majors = [...new Map(classes.filter((row) => row.majorId).map((row) => [row.majorId, row.majorName])).entries()]
    .sort((a, b) => a[1].localeCompare(b[1], "vi"));
  const classOptions = classes.filter((row) => !draft.majorId || String(row.majorId) === draft.majorId);
  const pages = Math.max(1, Math.ceil((data?.total || 0) / (data?.pageSize || 10)));
  const disabled = loading || !data?.total || Boolean(exporting);

  return (
    <section id="bao-cao-minh-chung" className="report-panel">
      <div className="report-panel-header">
        <div><h2>Chi tiết minh chứng</h2><p>Danh sách toàn bộ thời gian, lọc riêng theo thông tin bên dưới.</p></div>
        <div className="report-actions">
          <button type="button" className="report-button" disabled={disabled} onClick={() => exportDetails("PDF")}>
            {exporting === "PDF" ? "Đang tạo PDF…" : "Tải PDF (A4)"}
          </button>
          <button type="button" className="report-button report-green" disabled={disabled} onClick={() => exportDetails("Excel")}>
            {exporting === "Excel" ? "Đang tạo Excel…" : "Xuất Excel"}
          </button>
        </div>
      </div>
      <form className="report-filter" onSubmit={(event) => { event.preventDefault(); setQuery({ ...draft, page: 1 }); }}>
        <label>Tìm kiếm<input type="search" value={draft.search} maxLength={200} placeholder="Tên, MSSV hoặc mã hoạt động"
          onChange={(event) => setDraft({ ...draft, search: event.target.value })} /></label>
        <label>Chuyên ngành<select value={draft.majorId} onChange={(event) => setDraft({ ...draft, majorId: event.target.value, classId: "" })}>
          <option value="">Tất cả chuyên ngành</option>
          {majors.map(([id, name]) => <option key={id} value={id}>{name}</option>)}
        </select></label>
        <label>Lớp<select value={draft.classId} onChange={(event) => setDraft({ ...draft, classId: event.target.value })}>
          <option value="">Tất cả lớp</option>
          {classOptions.map((row) => <option key={row.id} value={row.id}>{row.name}</option>)}
        </select></label>
        <label>Trạng thái<select value={draft.status} onChange={(event) => setDraft({ ...draft, status: event.target.value })}>
          <option value="">Tất cả trạng thái</option>
          {reportStatuses.filter(({ filter }) => filter).map(({ filter, label }) => <option key={filter} value={filter}>{label}</option>)}
        </select></label>
        <div className="report-actions">
          <button className="report-button report-green">Tìm</button>
          <button type="button" className="report-button" onClick={() => { setDraft(emptyFilters); setQuery({ ...emptyFilters, page: 1 }); }}>Đặt lại</button>
        </div>
      </form>
      {notice && <p role={notice.error ? "alert" : "status"}>{notice.text}</p>}
      {error && <p role="alert">{error} <button type="button" className="report-button" onClick={() => setQuery({ ...query })}>Thử lại</button></p>}
      <div className="report-table-wrap" aria-busy={loading}>
        <table className="report-table" aria-label="Danh sách minh chứng">
          <thead><tr>{headers.map((header) => <th key={header} scope="col">{header}</th>)}</tr></thead>
          <tbody>
            {loading && <tr><td colSpan={headers.length} role="status">Đang tải danh sách…</td></tr>}
            {!loading && !error && !data?.items.length && <tr><td colSpan={headers.length}>Không có hồ sơ phù hợp.</td></tr>}
            {!loading && data?.items.map((row) => {
              const status = reportStatuses.find(({ code }) => code === (row.evidenceId == null ? -1 : row.status));
              return <tr key={row.id}>
                <td>{row.studentId}</td><td><strong>{row.studentName}</strong></td><td>{row.className}</td><td>{row.major}</td>
                <td>{row.activityCode}</td><td>{row.eventName}</td>
                <td>{row.submittedAt ? reportTimestamp.format(new Date(row.submittedAt)) : "—"}</td>
                <td><span className="report-status" data-status={status?.code}>{status?.label || "Chưa xác định"}</span></td>
              </tr>;
            })}
          </tbody>
        </table>
      </div>
      {!loading && Boolean(data?.total) && <div className="report-pager">
        <small>{data.total} hồ sơ</small>
        <div className="report-actions">
          <button type="button" className="report-button" aria-label="Trang minh chứng trước" disabled={query.page <= 1}
            onClick={() => setQuery({ ...query, page: query.page - 1 })}>‹</button>
          <span>Trang {query.page}/{pages}</span>
          <button type="button" className="report-button" aria-label="Trang minh chứng sau" disabled={query.page >= pages}
            onClick={() => setQuery({ ...query, page: query.page + 1 })}>›</button>
        </div>
      </div>}
    </section>
  );
}
