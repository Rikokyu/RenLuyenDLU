import React, { useEffect, useRef, useState } from "react";
import { getReportAnalytics } from "../../services/reportService";
import "./Reports.css";
import ReportOverview from "./ReportOverview";
import ReportAnalytics from "./ReportAnalytics";
import ReportDetails from "./ReportDetails";
import "./ReportsTypography.css";

function Reports() {
  const [reportQuery, setReportQuery] = useState({});

  const [overview, setOverview] = useState(null);
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState("");
  const exportRequest = useRef(null);

  useEffect(() => () => exportRequest.current?.abort(), []);

  async function exportSummary() {
    if (!overview || exportRequest.current) return;
    const request = new AbortController();
    exportRequest.current = request;
    setExporting(true);
    setExportError("");

    try {
      const [analytics, { downloadSummaryReport }] = await Promise.all([
        getReportAnalytics({ ...overview.period, signal: request.signal }),
        import("./reportPdfExports"),
      ]);
      if (!request.signal.aborted) downloadSummaryReport(overview, analytics);
    } catch (err) {
      if (!request.signal.aborted) {
        setExportError(err.response?.data?.message || "Không thể xuất báo cáo tổng hợp. Vui lòng thử lại.");
      }
    } finally {
      exportRequest.current = null;
      if (!request.signal.aborted) setExporting(false);
      request.abort();
    }
  }

  return (
    <main className="reports-dashboard">
      {/* HEADER SECTION */}
      <header className="dashboard-header">
        <div>
          <h2>Báo Cáo & Thống Kê Hoạt Động Sinh Viên</h2>
          <p>
            Hệ thống theo dõi, đánh giá sự tham gia phong trào và quản lý minh chứng tích lũy
          </p>
        </div>
        <div className="header-actions">
          <button type="button" className="btn btn-primary" onClick={exportSummary} disabled={!overview || exporting}>
            {exporting ? "Đang chuẩn bị báo cáo…" : "Xuất báo cáo tổng hợp (PDF)"}
          </button>
        </div>
      </header>

      {/* ================= TẦNG 1: OVERVIEW & KPIS ================= */}
      {exportError && <p role="alert">{exportError}</p>}
      <ReportOverview onPeriodChange={setReportQuery} onOverviewChange={setOverview} />

      {/* ================= TẦNG 2: PHÂN TÍCH & PHÂN KHÚC ================= */}
      <ReportAnalytics key={JSON.stringify(reportQuery)} periodQuery={reportQuery} />

      {/* ================= TẦNG 3: CHI TIẾT & VẬN HÀNH ================= */}
      <ReportDetails />
    </main>
  );
}

export default Reports;
