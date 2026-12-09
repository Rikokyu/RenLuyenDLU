import { downloadA4Report } from "./reportPdf.js";

const numbers = new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 2 });
const timestamps = new Intl.DateTimeFormat("vi-VN", {
  dateStyle: "short",
  timeStyle: "short",
  timeZone: "Asia/Ho_Chi_Minh",
});
const statuses = { 0: "Chờ duyệt", 1: "Đã duyệt", 2: "Đã từ chối", 3: "Cần bổ sung" };
const number = (value) => value == null ? "—" : numbers.format(value);
const percent = (value) => value == null ? "—" : `${number(value)}%`;
const date = (value) => value.split("-").reverse().join("/");
const range = (value) => `${date(value.fromDate)} – ${date(value.toDate)}`;
const scopeLine = (scope) => `Phạm vi: ${scope} · Thời điểm xuất: ${timestamps.format(new Date())} (UTC+7)`;

export function downloadEvidenceReport(data, filters) {
  if (!Array.isArray(data.items) || data.items.length !== data.total) {
    throw new Error("Dữ liệu xuất PDF chưa đầy đủ. Vui lòng thử lại.");
  }
  if (!data.total) throw new Error("Không có minh chứng phù hợp để xuất PDF.");

  const classes = data.classes ?? [];
  const findLabel = (id, idKey, labelKey) => !id ? "Tất cả" :
    classes.find((item) => String(item[idKey]) === String(id))?.[labelKey] || `ID ${id}`;

  downloadA4Report({
    title: "Danh sách chi tiết minh chứng hoạt động",
    filename: "bao-cao-minh-chung.pdf",
    landscape: true,
    metadata: [
      scopeLine(data.scopeName),
      `Tổng số bản ghi: ${number(data.total)} · Toàn bộ kết quả theo bộ lọc · Toàn bộ thời gian`,
      `Từ khóa: ${filters.search?.trim() || "—"} · Khoa: ${findLabel(filters.facultyId, "facultyId", "facultyName")} · Ngành: ${findLabel(filters.majorId, "majorId", "majorName")} · Lớp: ${findLabel(filters.classId, "id", "name")}`,
    ],
    sections: [{
      columns: ["STT", "Sinh viên / MSSV", "Lớp / Ngành / Khoa", "Hoạt động", "Giờ nộp (UTC+7)", "Điểm", "Trạng thái"],
      widths: [0.05, 0.17, 0.19, 0.25, 0.14, 0.06, 0.14],
      highlights: [5, 6],
      rows: data.items.map((item, index) => [
        index + 1,
        `${item.studentName || "—"}\n${item.studentId || "—"}`,
        `${item.className || "—"}\n${item.major || "—"}\n${item.faculty || "—"}`,
        item.eventName,
        item.submittedAt ? timestamps.format(new Date(item.submittedAt)) : item.evidenceId == null ? "Chưa nộp" : "Chưa ghi nhận",
        number(item.activityScore),
        item.evidenceId == null ? "Chưa nộp" : statuses[item.status] || "Chưa xác định",
      ]),
    }],
  });
}

export function downloadSummaryReport(overview, analytics) {
  const { current, previous, period, previousPeriod } = overview;
  const { scores } = analytics;

  downloadA4Report({
    title: "Báo cáo tổng hợp hoạt động sinh viên",
    filename: `bao-cao-tong-hop-${period.fromDate}-den-${period.toDate}.pdf`,
    metadata: [scopeLine(overview.scopeName), `Kỳ báo cáo: ${range(period)} · Kỳ đối chiếu: ${range(previousPeriod)}`],
    cards: [
      { label: "Sinh viên tham gia", value: number(current.participatingStudents), detail: `${percent(current.participationRate)} trên ${number(current.totalStudents)} sinh viên`, previous: number(previous.participatingStudents) },
      { label: "Sự kiện đã tổ chức", value: number(current.organizedEvents), detail: `${number(current.schoolEvents)} cấp Trường · ${number(current.facultyEvents)} cấp Khoa · ${number(current.unclassifiedEvents)} chưa phân loại`, previous: number(previous.organizedEvents) },
      { label: "Tỷ lệ check-in quy đổi", value: percent(current.checkInRate), detail: `${number(current.confirmedParticipations)} lượt duyệt / ${number(current.registrations)} lượt đăng ký`, previous: percent(previous.checkInRate) },
      { label: "Giờ tình nguyện quy đổi", value: number(current.volunteerHours), detail: "Từ hoạt động có minh chứng đã duyệt", previous: number(previous.volunteerHours) },
    ],
    sections: [
      {
        title: "Phân loại điểm rèn luyện",
        note: `${scores.semester ? `Học kỳ ${scores.semester.semester} · Năm học ${scores.semester.year}` : "Chưa có học kỳ tương ứng"} · ${number(scores.gradedStudents)}/${number(scores.totalStudents)} sinh viên có điểm hợp lệ`,
        columns: ["Xếp loại", "Số sinh viên", "Tỷ lệ"],
        widths: [0.5, 0.25, 0.25],
        highlights: [2],
        rows: scores.bands.map((band) => [band.label, number(band.count), percent(band.percentage)]),
      },
      {
        title: "Sự kiện có nhiều lượt tham gia nhất",
        note: `Hiển thị ${number(analytics.events.length)} trong tổng số ${number(analytics.eventTotal)} sự kiện trong kỳ.`,
        columns: ["Sự kiện", "Đăng ký", "Tham gia", "Check-in", "No-show"],
        widths: [0.45, 0.12, 0.13, 0.13, 0.17],
        highlights: [2, 3],
        rows: analytics.events.map((event) => [`${event.title}\n${event.code}`, number(event.registered), number(event.attended), percent(event.checkInRate), `${number(event.noShow)} (${percent(event.noShowRate)})`]),
      },
      {
        title: "Sinh viên tích cực",
        columns: ["Hạng", "Sinh viên / MSSV", "Lớp / Khoa", "Sự kiện", "Giờ quy đổi"],
        widths: [0.09, 0.30, 0.33, 0.12, 0.16],
        highlights: [0, 4],
        rows: analytics.topStudents.map((student) => [student.rank, `${student.name}\n${student.studentCode}`, `${student.classCode}\n${student.faculty}`, number(student.events), number(student.hours)]),
      },
    ],
  });
}
