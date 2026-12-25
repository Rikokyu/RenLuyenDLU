import { useEffect, useState } from "react";
import { useCurrentUser } from "../../hooks/useAuth";
import { getITReport } from "../../services/reportService";
import ReportDetails from "./ReportDetails";
import { reportDate, reportMetrics, reportNumber, reportStatuses } from "./reportPresentation";
import "./Reports.css";

const emptyPeriod = { fromDate: "", toDate: "" };
const format = (value) => reportNumber.format(value);
const eventPageSize = 5;

function ReportTable({ headers, rows }) {
  return <div className="report-table-wrap"><table className="report-table">
    <thead><tr>{headers.map((header) => <th scope="col" key={header}>{header}</th>)}</tr></thead>
    <tbody>{rows.length ? rows.map(({ id, cells }) => <tr key={id}>
      {cells.map((cell, index) => <td key={headers[index]}>{cell}</td>)}
    </tr>) : <tr><td colSpan={headers.length}>Không có dữ liệu trong kỳ.</td></tr>}</tbody>
  </table></div>;
}

function ReportCharts({ months, statuses }) {
  const [activeMonth, setActiveMonth] = useState(null);
  const largestMonth = Math.max(1, ...months.map(({ submitted }) => submitted));
  const total = statuses.reduce((sum, row) => sum + row.total, 0);
  return <div className="report-split">
    <section className="report-panel">
      <h2>Minh chứng theo tháng</h2>
      {months.length ? <div className="report-trend">
        {months.map(({ month, submitted, approved }, index) => <div
          className="report-month"
          key={month}
          onMouseEnter={() => setActiveMonth(index)}
          onMouseLeave={() => setActiveMonth(null)}
          onFocusCapture={() => setActiveMonth(index)}
          onBlurCapture={(event) => {
            if (!event.currentTarget.contains(event.relatedTarget)) setActiveMonth(null);
          }}
        >
          <div className="report-bars" role="group"
            aria-label={reportDate(month) + ": " + submitted + " đã nộp, " + approved + " đã duyệt"}
            title={submitted + " đã nộp · " + approved + " đã duyệt"}>
            <span
              tabIndex="0"
              aria-label={`${reportDate(month)}: ${format(submitted)} minh chứng đã nộp`}
              title={`${reportDate(month)} · Đã nộp: ${format(submitted)} minh chứng`}
              style={{ height: (100 * submitted / largestMonth) + "%" }}
            />
            <span
              tabIndex="0"
              aria-label={`${reportDate(month)}: ${format(approved)} minh chứng đã duyệt`}
              title={`${reportDate(month)} · Đã duyệt: ${format(approved)} minh chứng`}
              style={{ height: (100 * approved / largestMonth) + "%" }}
            />
          </div>
          <small>{reportDate(month)}</small>
        </div>)}
        {activeMonth !== null && months[activeMonth] && (
          <div
            className="report-chart-tooltip"
            role="status"
            style={{ left: `${((activeMonth + 0.5) / months.length) * 100}%` }}
          >
            <strong>{reportDate(months[activeMonth].month)}</strong>
            <span className="report-chart-tooltip__submitted">Đã nộp: {format(months[activeMonth].submitted)}</span>
            <span className="report-chart-tooltip__approved">Đã duyệt: {format(months[activeMonth].approved)}</span>
          </div>
        )}
      </div> : <p>Chưa có minh chứng nộp trong kỳ.</p>}
      <div className="report-legend"><span>Đã nộp</span><span>Đã duyệt</span></div>
    </section>
    <section className="report-panel">
      <h2>Trạng thái minh chứng</h2>
      <div className="report-status-list">
        {reportStatuses.filter(({ code }) => code !== -2 || statuses.some((row) => row.status === code)).map(({ code, label }) => {
          const count = statuses.find((row) => row.status === code)?.total || 0;
          const share = total ? (100 * count / total) : 0;
          return <div className="report-status-line" key={code}>
            <span>{label}</span><div
              aria-label={`${label}: ${format(count)} hồ sơ (${format(share)}%)`}
              role="img"
              tabIndex="0"
              title={`${label}: ${format(count)} hồ sơ (${format(share)}%)`}
            ><span aria-hidden="true" style={{ width: (100 * count / (total || 1)) + "%" }} /></div>
            <strong>{format(count)}</strong>
          </div>;
        })}
      </div>
    </section>
  </div>;
}

function ReportEvents({ events }) {
  const [ascending, setAscending] = useState(false);
  const [page, setPage] = useState(1);
  const pages = Math.max(1, Math.ceil(events.length / eventPageSize));
  const sorted = ascending ? [...events].sort((a, b) => a.registered - b.registered || a.id - b.id) : events;
  return <section id="bao-cao-hoat-dong" className="report-panel">
    <div className="report-panel-header">
      <h2>Lượt đăng ký theo hoạt động</h2>
      <label>Sắp xếp<select value={ascending ? "asc" : "desc"} onChange={(event) => {
        setAscending(event.target.value === "asc");
        setPage(1);
      }}>
        <option value="desc">Nhiều lượt đăng ký nhất</option>
        <option value="asc">Ít lượt đăng ký nhất</option>
      </select></label>
    </div>
    <ReportTable headers={["Mã HĐ", "Hoạt động", "Ngày tổ chức", "Lượt đăng ký"]}
      rows={sorted.slice((page - 1) * eventPageSize, page * eventPageSize).map((row) => ({
        id: row.id, cells: [row.code, row.title, reportDate(row.eventDate), format(row.registered)],
      }))} />
    {events.length > 0 && <div className="report-pager">
      <small>{format(events.length)} hoạt động</small>
      <div className="report-actions">
        <button type="button" className="report-button" aria-label="Trang hoạt động trước" disabled={page <= 1} onClick={() => setPage(page - 1)}>‹</button>
        <span>Trang {page}/{pages}</span>
        <button type="button" className="report-button" aria-label="Trang hoạt động sau" disabled={page >= pages} onClick={() => setPage(page + 1)}>›</button>
      </div>
    </div>}
  </section>;
}

export default function Reports() {
  const user = useCurrentUser();
  const [draft, setDraft] = useState(emptyPeriod);
  const [query, setQuery] = useState(emptyPeriod);
  const [report, setReport] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState("");
  const [classSelection, setClassSelection] = useState(null);

  useEffect(() => {
    const request = new AbortController();
    setLoading(true);
    setError("");
    setExportError("");
    getITReport({ ...query, signal: request.signal })
      .then((result) => {
        if (request.signal.aborted) return;
        setReport(result);
        if (!query.fromDate) setDraft(result.period);
      })
      .catch((err) => {
        if (!request.signal.aborted) setError(err.response?.data?.message || "Không thể tải dữ liệu báo cáo.");
      })
      .finally(() => { if (!request.signal.aborted) setLoading(false); });
    return () => request.abort();
  }, [query]);

  async function exportSummary() {
    setExporting(true);
    setExportError("");
    try {
      const { downloadSummaryReport } = await import("./reportPdfExports");
      downloadSummaryReport(report);
    } catch {
      setExportError("Không thể xuất báo cáo tổng hợp. Vui lòng thử lại.");
    } finally {
      setExporting(false);
    }
  }

  return <div className="reports-dashboard">
    <header className="report-hero">
      <div><p>{report?.scopeName || (user?.role === "HOMEROOM_TEACHER" ? "Lớp phụ trách" : "Khoa Công nghệ thông tin")}</p><h1>Báo cáo minh chứng</h1></div>
      <button type="button" className="report-button report-green" onClick={exportSummary}
        disabled={!report || loading || Boolean(error) || exporting}>{exporting ? "Đang tạo PDF…" : "Xuất PDF tổng hợp"}</button>
    </header>
    <nav className="report-nav" aria-label="Mục báo cáo">
      <a href="#bao-cao-tong-quan">Tổng quan</a>
      {report && <><a href="#bao-cao-lop">Lớp và sinh viên</a><a href="#bao-cao-hoat-dong">Hoạt động</a></>}
      <a href="#bao-cao-minh-chung">Minh chứng</a>
    </nav>
    {exportError && <p role="alert">{exportError}</p>}
    <section id="bao-cao-tong-quan" className="report-panel">
      <div className="report-panel-header"><h2>Kỳ báo cáo</h2>
        {report && <small>{reportDate(report.period.fromDate)} – {reportDate(report.period.toDate)}</small>}
      </div>
      <form className="report-filter report-period" onSubmit={(event) => { event.preventDefault(); setQuery({ ...draft }); }}>
        <label>Từ ngày<input type="date" required value={draft.fromDate} max={draft.toDate || undefined}
          onChange={(event) => setDraft({ ...draft, fromDate: event.target.value })} /></label>
        <label>Đến ngày<input type="date" required value={draft.toDate} min={draft.fromDate || undefined}
          onChange={(event) => setDraft({ ...draft, toDate: event.target.value })} /></label>
        <button className="report-button report-orange" disabled={loading}>Áp dụng</button>
      </form>
      {loading && <p role="status">Đang tải báo cáo…</p>}
      {error && <p role="alert">{error} <button type="button" className="report-button" onClick={() => setQuery({ ...query })}>Thử lại</button></p>}
    </section>
    {report && <>
      {user?.role === "HOMEROOM_TEACHER" && !report.classes.length && <p role="status">Bạn chưa được phân công phụ trách lớp nào.</p>}
      <div className="report-metrics">
        {reportMetrics(report.classes).map(([label, total]) => <div className="report-panel" key={label}>
          <h2>{label}</h2><strong>{format(total)}</strong>
        </div>)}
      </div>
      <ReportCharts months={report.months} statuses={report.statuses} />
      <div id="bao-cao-lop" className="report-split">
        <section className="report-panel">
          <div className="report-panel-header"><h2>Tổng hợp theo lớp</h2><small>Bấm mã lớp để lọc minh chứng</small></div>
          <ReportTable headers={["Lớp", "Chuyên ngành", "Sinh viên", "Đã nộp", "Đã duyệt"]}
            rows={report.classes.map((row) => ({
              id: row.id, cells: [<a href="#bao-cao-minh-chung" onClick={() => setClassSelection({ id: row.id })}>{row.name}</a>,
                row.major, format(row.students), format(row.submitted), format(row.approved)],
            }))} />
        </section>
        <section className="report-panel">
          <h2>Sinh viên đăng ký nhiều nhất</h2>
          <ReportTable headers={["Sinh viên", "Lớp", "Lượt đăng ký", "Đã duyệt"]}
            rows={report.students.map((row) => ({
              id: row.id, cells: [<>{row.name} <small>{row.code}</small></>, row.className, format(row.registered), format(row.approved)],
            }))} />
        </section>
      </div>
      <ReportEvents key={report.period.fromDate + "/" + report.period.toDate} events={report.events} />
    </>}
    <ReportDetails classSelection={classSelection} />
  </div>;
}
