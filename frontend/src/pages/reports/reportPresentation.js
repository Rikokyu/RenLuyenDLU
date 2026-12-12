export const reportStatuses = [
  { code: 1, filter: "1", label: "Đã duyệt" },
  { code: 0, filter: "0", label: "Chờ duyệt" },
  { code: 3, filter: "3", label: "Cần bổ sung" },
  { code: 2, filter: "2", label: "Đã từ chối" },
  { code: -1, filter: "unsubmitted", label: "Chưa nộp" },
  { code: -2, label: "Chưa xác định" },
];

export const reportNumber = new Intl.NumberFormat("vi-VN");
export const reportTimestamp = new Intl.DateTimeFormat("vi-VN", {
  dateStyle: "short", timeStyle: "short", timeZone: "Asia/Ho_Chi_Minh",
});
export const reportDate = (value) => value.split("-").reverse().join("/");
export function reportMetrics(classes) {
  const totals = classes.reduce((sum, row) => ({
    students: sum.students + row.students,
    submitted: sum.submitted + row.submitted,
    approved: sum.approved + row.approved,
  }), { students: 0, submitted: 0, approved: 0 });
  return [
    ["Số lớp", classes.length],
    ["Số sinh viên", totals.students],
    ["Minh chứng đã nộp", totals.submitted],
    ["Minh chứng đã duyệt", totals.approved],
  ];
}
