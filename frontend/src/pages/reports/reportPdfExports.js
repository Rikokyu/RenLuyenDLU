import { downloadA4Report } from "./reportPdf.js";
import { reportDate, reportMetrics, reportNumber, reportStatuses, reportTimestamp } from "./reportPresentation.js";

const timestamp = () => reportTimestamp.format(new Date());
const statusLabel = (item) => reportStatuses.find(({ code }) => code === (item.evidenceId == null ? -1 : item.status))?.label || "Chưa xác định";

export function downloadEvidenceReport(data, filters) {
  if (!Array.isArray(data.items) || data.items.length !== data.total || !data.total) {
    throw new Error("Dữ liệu xuất PDF chưa đầy đủ hoặc không có hồ sơ phù hợp.");
  }
  const findLabel = (id, key, label) => !id ? "Tất cả" :
    data.classes.find((row) => String(row[key]) === String(id))?.[label] || "—";

  downloadA4Report({
    title: "Danh sách chi tiết minh chứng",
    filename: "bao-cao-minh-chung.pdf",
    landscape: true,
    metadata: [
      data.scopeName + " · " + timestamp(),
      "Tổng số hồ sơ: " + reportNumber.format(data.total) + " · Toàn bộ thời gian",
      "Từ khóa: " + (filters.search?.trim() || "—") + " · Chuyên ngành: " + findLabel(filters.majorId, "majorId", "majorName") +
        " · Lớp: " + findLabel(filters.classId, "id", "name") + " · Trạng thái: " +
        (reportStatuses.find(({ filter }) => filter && filter === filters.status)?.label || "Tất cả"),
    ],
    sections: [{
      columns: ["STT", "Sinh viên / MSSV", "Lớp / Chuyên ngành", "Hoạt động / Mã", "Giờ nộp (UTC+7)", "Trạng thái"],
      widths: [0.05, 0.19, 0.23, 0.25, 0.14, 0.14],
      rows: data.items.map((item, index) => [
        index + 1, [item.studentName, item.studentId].join("\n"), [item.className, item.major].join("\n"),
        [item.eventName, item.activityCode].join("\n"),
        item.submittedAt ? reportTimestamp.format(new Date(item.submittedAt)) : "—", statusLabel(item),
      ]),
    }],
  });
}

export function downloadSummaryReport(report) {
  const { period } = report;
  downloadA4Report({
    title: "Báo cáo tổng hợp minh chứng",
    filename: "bao-cao-tong-hop-" + period.fromDate + "-den-" + period.toDate + ".pdf",
    metadata: [report.scopeName + " · " + timestamp(), "Kỳ báo cáo: " + reportDate(period.fromDate) + " – " + reportDate(period.toDate)],
    cards: reportMetrics(report.classes).map(([label, total]) => ({ label, value: reportNumber.format(total) })),
    sections: [
      {
        title: "Minh chứng theo tháng",
        columns: ["Tháng", "Đã nộp", "Đã duyệt"], widths: [0.5, 0.25, 0.25],
        rows: report.months.map((row) => [reportDate(row.month), row.submitted, row.approved]),
      },
      {
        title: "Trạng thái minh chứng",
        columns: ["Trạng thái", "Hồ sơ"], widths: [0.65, 0.35],
        rows: report.statuses.map((row) => [reportStatuses.find(({ code }) => code === row.status)?.label || "Chưa xác định", row.total]),
      },
      {
        title: "Tổng hợp theo lớp",
        columns: ["Lớp", "Chuyên ngành", "Sinh viên", "Đã nộp", "Đã duyệt"], widths: [0.15, 0.43, 0.14, 0.14, 0.14],
        rows: report.classes.map((row) => [row.name, row.major, row.students, row.submitted, row.approved]),
      },
      {
        title: "Sinh viên đăng ký nhiều nhất",
        columns: ["Sinh viên / MSSV", "Lớp", "Lượt đăng ký", "Đã duyệt"], widths: [0.44, 0.18, 0.2, 0.18],
        rows: report.students.map((row) => [[row.name, row.code].join("\n"), row.className, row.registered, row.approved]),
      },
      {
        title: "Lượt đăng ký theo hoạt động",
        columns: ["Mã HĐ", "Hoạt động", "Ngày tổ chức", "Lượt đăng ký"], widths: [0.15, 0.48, 0.17, 0.2],
        rows: report.events.map((row) => [row.code, row.title, reportDate(row.eventDate), row.registered]),
      },
    ],
  });
}
