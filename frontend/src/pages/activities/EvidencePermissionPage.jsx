import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import {
  getRunningEvidenceActivities,
  getEvidencePermissionCandidates,
  updateEvidencePermission,
  getActivityErrorMessage,
} from "../../services/activityService";
import "./EvidencePermissionPage.css";

export default function EvidencePermissionPage() {
  const navigate = useNavigate();
  const [activities, setActivities] = useState([]);
  const [selectedId, setSelectedId] = useState("");
  const [candidates, setCandidates] = useState({ students: [], lecturers: [], classes: 0 });
  const [search, setSearch] = useState("");
  const [loading, setLoading] = useState(true);
  const [savingId, setSavingId] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    const controller = new AbortController();
    getRunningEvidenceActivities()
      .then((response) => {
        const items = Array.isArray(response?.data) ? response.data : [];
        setActivities(items);
        if (!selectedId && items.length) setSelectedId(String(items[0].id));
      })
      .catch((requestError) => setError(getActivityErrorMessage(requestError)))
      .finally(() => setLoading(false));
    return () => controller.abort();
  }, []);

  useEffect(() => {
    if (!selectedId) return;
    setError("");
    getEvidencePermissionCandidates(selectedId)
      .then((response) => setCandidates(response?.data || { students: [], lecturers: [], classes: 0 }))
      .catch((requestError) => setError(getActivityErrorMessage(requestError)));
  }, [selectedId]);

  const selected = activities.find((activity) => String(activity.id) === String(selectedId));
  const visibleCandidates = useMemo(() => {
    const term = search.trim().toLowerCase();
    const rows = [...(candidates.students || []), ...(candidates.lecturers || [])];
    return term
      ? rows.filter((row) => `${row.name} ${row.studentCode || ""} ${row.classCode}`.toLowerCase().includes(term))
      : rows;
  }, [candidates, search]);

  async function togglePermission(row) {
    setSavingId(`${row.userId}-${row.classId}-${row.stage}`);
    setError("");
    try {
      await updateEvidencePermission(selectedId, {
        stage: row.stage,
        userId: row.userId,
        classId: row.classId,
        isActive: !row.assigned,
      });
      setCandidates((current) => ({
        ...current,
        students: (current.students || []).map((item) =>
          item.userId === row.userId && item.classId === row.classId && item.stage === row.stage
            ? { ...item, assigned: !row.assigned }
            : item),
        lecturers: (current.lecturers || []).map((item) =>
          item.userId === row.userId && item.classId === row.classId && item.stage === row.stage
            ? { ...item, assigned: !row.assigned }
            : item),
      }));
    } catch (requestError) {
      setError(getActivityErrorMessage(requestError));
    } finally {
      setSavingId("");
    }
  }

  return (
    <section className="evidence-permission-page">
      <header className="evidence-permission-header">
        <div>
          <button type="button" className="evidence-permission-back" onClick={() => navigate("/activities")}>← Quay lại hoạt động</button>
          <h1>Cấp quyền duyệt minh chứng</h1>
          <p>Chỉ hiển thị hoạt động đang diễn ra. Ban cán sự duyệt minh chứng cùng lớp; giảng viên duyệt chính thức.</p>
        </div>
      </header>

      {error && <p className="evidence-permission-error" role="alert">{error}</p>}

      <div className="evidence-permission-layout">
        <aside className="evidence-permission-activities">
          <h2>Hoạt động đang diễn ra</h2>
          {loading ? <p>Đang tải...</p> : activities.map((activity) => (
            <button
              type="button"
              key={activity.id}
              className={String(activity.id) === selectedId ? "is-selected" : ""}
              onClick={() => setSelectedId(String(activity.id))}
            >
              <strong>{activity.activityCode}</strong>
              <span>{activity.title}</span>
            </button>
          ))}
        </aside>

        <section className="evidence-permission-candidates">
          {selected ? (
            <>
              <div className="evidence-permission-selected">
                <div>
                  <span>{selected.activityCode}</span>
                  <h2>{selected.title}</h2>
                </div>
                <span className="evidence-permission-scope">
                  {selected.scopeMode === "CLASS" ? "Chỉ lớp được phân bổ" : "Toàn trường"}
                </span>
              </div>
              <label className="evidence-permission-search">
                Tìm sinh viên hoặc giảng viên
                <input value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Tên, MSSV, tên lớp..." />
              </label>
              <div className="evidence-permission-table">
                {visibleCandidates.map((row) => (
                  <article key={`${row.userId}-${row.classId}-${row.stage}`}>
                    <div>
                      <strong>{row.name}</strong>
                      <span>{row.type === "STUDENT_REVIEWER" ? "Ban cán sự" : "Giảng viên chủ nhiệm"} · Lớp {row.classCode}</span>
                      {row.studentCode && <small>MSSV: {row.studentCode}</small>}
                    </div>
                    <button
                      type="button"
                      disabled={savingId === `${row.userId}-${row.classId}-${row.stage}`}
                      onClick={() => togglePermission(row)}
                      className={row.assigned ? "is-revoke" : ""}
                    >
                      {savingId === `${row.userId}-${row.classId}-${row.stage}`
                        ? "Đang lưu..."
                        : row.assigned
                          ? "Thu hồi quyền"
                          : "Cấp quyền"}
                    </button>
                  </article>
                ))}
                {!visibleCandidates.length && <p>Không có người phù hợp trong phạm vi hoạt động.</p>}
              </div>
            </>
          ) : <p>Chọn một hoạt động đang diễn ra.</p>}
        </section>
      </div>
    </section>
  );
}
