import { useEffect, useMemo, useRef, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useCurrentUser } from "../../hooks/useAuth";
import {
  createActivity,
  getActivity,
  getActivityAttachments,
  getActivityErrorMessage,
  getActivitySemesters,
  getActivityAttachmentFile,
  uploadActivityAttachments,
  uploadActivityImage,
  updateActivity,
} from "../../services/activityService";
import { getManagerClasses } from "../../services/managerService";
import { sanitizeActivityHtml } from "./activityDescription";
import "./ActivityList.css";

const locations = [
  "Hội trường Thư viện",
  "Hội trường A32",
  "Hội trường A8",
  "Sân A25",
  "Nhà thi đấu",
  "Tòa A1",
  "Tòa A2",
];
const previousLocationNames = {
  "Thư viện": "Hội trường Thư viện",
  "Tòa A32": "Hội trường A32",
  "Tòa A8": "Hội trường A8",
};

const activityCategories = [
  "Tình nguyện",
  "Học thuật",
  "Văn – Thể – Mỹ",
  "Kỹ năng",
  "Hướng nghiệp",
  "Câu lạc bộ",
  "Cuộc thi",
  "Hội thảo – Tọa đàm",
  "Thể thao",
  "Đoàn – Hội",
];
const participationTypes = [
  "Bắt buộc",
  "Tự nguyện",
];

const managerRoles = ["ADMIN", "STUDENT_AFFAIRS_ASSISTANT", "HOMEROOM_TEACHER"];
const allActivityManagerRoles = ["ADMIN", "STUDENT_AFFAIRS_ASSISTANT"];
const emptyForm = {
  title: "",
  activityCategory: "",
  participationType: "Tự nguyện",
  detail: "",
  location: "",
};

export default function ActivityForm() {
  const { id } = useParams();
  const isEditing = Boolean(id);
  const user = useCurrentUser();
  const navigate = useNavigate();
  const editorRef = useRef(null);
  const [activeEditorCommands, setActiveEditorCommands] = useState({});
  const [activity, setActivity] = useState(null);
  const [classes, setClasses] = useState([]);
  const [classesError, setClassesError] = useState("");
  const [schoolYears, setSchoolYears] = useState([]);
  const [schoolYearId, setSchoolYearId] = useState("");
  const [schoolYearsLoading, setSchoolYearsLoading] = useState(true);
  const [schoolYearsError, setSchoolYearsError] = useState("");
  const [form, setForm] = useState(emptyForm);
  const [periods, setPeriods] = useState([emptyPeriod(1)]);
  const [loading, setLoading] = useState(isEditing);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [attachmentLoadError, setAttachmentLoadError] = useState("");
  const coverImageFile = useMemo(
    () => periods.flatMap((period) => period.files).find(isCoverImageFile) || null,
    [periods],
  );
  const selectedSchoolYear = schoolYears.find(
    (item) => String(item.id) === schoolYearId,
  );
  const availableSchoolYears = [...new Set(schoolYears.map((item) => item.year))];

  useEffect(() => {
    const controller = new AbortController();
    getManagerClasses()
      .then((result) => {
        if (!controller.signal.aborted) setClasses(Array.isArray(result) ? result : []);
      })
      .catch((requestError) => {
        if (!controller.signal.aborted) setClassesError(getActivityErrorMessage(requestError));
      });
    return () => controller.abort();
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    getActivitySemesters({ signal: controller.signal })
      .then((items) => setSchoolYears(items.filter((item) => isAcademicYear(item.year))))
      .catch((requestError) => {
        if (requestError.name !== "AbortError" && requestError.code !== "ERR_CANCELED") {
          setSchoolYearsError(getActivityErrorMessage(requestError));
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setSchoolYearsLoading(false);
      });
    return () => controller.abort();
  }, []);

  useEffect(() => {
    if (schoolYears.length === 0 || (isEditing && !activity)) return;
    const savedSemester = schoolYears.find(
      (semester) => Number(semester.id) === Number(activity?.schoolYearId),
    );
    const semester = savedSemester || getSemesterForDate(
      schoolYears,
      isEditing ? activity?.timeBegin : undefined,
    );
    if (semester) setSchoolYearId(String(semester.id));
  }, [activity, isEditing, schoolYears]);

  useEffect(() => {
    if (!isEditing) return undefined;
    const controller = new AbortController();
    setActivity(null);
    setLoading(true);
    setAttachmentLoadError("");
    getActivity(id, { signal: controller.signal })
      .then(async (loadedActivity) => {
        if (!Array.isArray(loadedActivity?.periods)) {
          throw new Error("Máy chủ chưa trả về chi tiết các đợt. Không thể mở chỉnh sửa an toàn để tránh ghi đè dữ liệu đã lưu.");
        }
        if (loadedActivity.periods.some((period) => (
          !period ||
          period.id == null ||
          !Number.isInteger(Number(period.id)) ||
          Number(period.id) <= 0 ||
          !period.name ||
          !period.registrationBegin ||
          !period.registrationEnd ||
          !period.timeBegin ||
          !period.timeEnd ||
          !Number.isInteger(Number(period.capacity)) ||
          Number(period.capacity) < 1 ||
          !Array.isArray(period.classAllocations) ||
          period.classAllocations.some((allocation) => (
            !allocation ||
            typeof allocation.classCode !== "string" ||
            !Number.isInteger(Number(allocation.capacity)) ||
            Number(allocation.capacity) < 1
          ))
        ))) {
          throw new Error("Chi tiết đợt, lịch hoặc phân bổ lớp chưa được tải đầy đủ. Hãy cập nhật API rồi thử lại để tránh mất dữ liệu.");
        }

        let activityAttachments = [];
        let attachmentRequestError = "";
        try {
          activityAttachments = await getActivityAttachments(id, { signal: controller.signal });
        } catch (requestError) {
          if (requestError.name === "AbortError" || requestError.code === "ERR_CANCELED") throw requestError;
          attachmentRequestError = getActivityErrorMessage(requestError);
        }
        if (controller.signal.aborted) return;

        if (
          loadedActivity.periods.length === 0 &&
          activityAttachments.some((attachment) => attachment.periodId != null)
        ) {
          throw new Error("API có tệp gắn với đợt nhưng không trả về danh sách đợt. Không thể mở chỉnh sửa an toàn để tránh ghi đè dữ liệu.");
        }
        if (loadedActivity.periods.length === 0 && attachmentRequestError) {
          throw new Error("Không thể xác minh các tệp/đợt đã lưu. Không thể mở chỉnh sửa an toàn cho hoạt động này.");
        }

        const attachmentsByPeriod = new Map();
        for (const attachment of activityAttachments) {
          if (attachment.periodId == null) continue;
          const periodId = Number(attachment.periodId);
          attachmentsByPeriod.set(periodId, [
            ...(attachmentsByPeriod.get(periodId) || []),
            attachment,
          ]);
        }

        const savedPeriods = loadedActivity.periods.length
          ? loadedActivity.periods.map((period) => {
            const existingAttachments = new Map(
              (period.attachments || []).map((attachment) => [String(attachment.id), attachment]),
            );
            for (const attachment of attachmentsByPeriod.get(Number(period.id)) || []) {
              existingAttachments.set(String(attachment.id), attachment);
            }
            const classAllocations = period.classAllocations.map((allocation) => ({
              classCode: allocation.classCode,
              capacity: String(allocation.capacity),
            }));
            return {
              id: period.id,
              name: period.name,
              location: period.location || loadedActivity.location || "",
              registrationBegin: toDateTimeLocal(period.registrationBegin),
              registrationEnd: toDateTimeLocal(period.registrationEnd),
              timeBegin: toDateTimeLocal(period.timeBegin),
              timeEnd: toDateTimeLocal(period.timeEnd),
              capacity: String(period.capacity),
              wholeSchool: classAllocations.length === 0,
              classAllocations,
              existingAttachments: [...existingAttachments.values()],
              files: [],
            };
          })
          : [periodFromLegacyActivity(
            loadedActivity,
            activityAttachments.filter((attachment) => attachment.periodId == null),
          )];

        setActivity(loadedActivity);
        setForm({
          title: loadedActivity.title || "",
          activityCategory: activityCategories.includes(loadedActivity.activityCategory)
            ? loadedActivity.activityCategory
            : activityCategories[0],
          participationType: participationTypes.includes(loadedActivity.participationType)
            ? loadedActivity.participationType
            : "Tự nguyện",
          detail: loadedActivity.detail || "",
          location: loadedActivity.location || "",
        });
        setPeriods(savedPeriods);
        setAttachmentLoadError(attachmentRequestError);
      })
      .catch((requestError) => {
        if (requestError.name !== "AbortError" && requestError.code !== "ERR_CANCELED") {
          setError(requestError.response?.status === 404
            ? "Không tìm thấy hoạt động hoặc hoạt động đã bị ngừng."
            : getActivityErrorMessage(requestError));
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [id, isEditing]);

  useEffect(() => {
    if (editorRef.current && document.activeElement !== editorRef.current) {
      editorRef.current.innerHTML = sanitizeActivityHtml(form.detail);
    }
  }, [form.detail]);

  useEffect(() => {
    document.addEventListener("selectionchange", syncEditorCommands);
    return () => document.removeEventListener("selectionchange", syncEditorCommands);
  }, []);

  const canManage = managerRoles.includes(user?.role);
  const canEditThisActivity = useMemo(() => (
    allActivityManagerRoles.includes(user?.role) ||
    (user?.role === "HOMEROOM_TEACHER" && Number(activity?.userId) === Number(user?.id))
  ), [activity?.userId, user?.id, user?.role]);

  function updateField(event) {
    setForm((current) => ({ ...current, [event.target.name]: event.target.value }));
  }

  function updatePeriod(index, field, value) {
    setPeriods((current) => current.map((period, periodIndex) => (
      periodIndex === index ? { ...period, [field]: value } : period
    )));
  }

  function updateClassAllocationCapacity(index, classCode, capacity) {
    setPeriods((current) => current.map((period, periodIndex) => (
      periodIndex === index
        ? {
          ...period,
          classAllocations: period.classAllocations.map((allocation) => (
            allocation.classCode === classCode ? { ...allocation, capacity } : allocation
          )),
        }
        : period
    )));
  }

  function updateClassAllocationSelection(index, classCodes, selected) {
    const classCodeSet = new Set(classCodes);
    setPeriods((current) => current.map((period, periodIndex) => {
      if (periodIndex !== index) return period;
      const allocationsByCode = new Map(
        period.classAllocations.map((allocation) => [allocation.classCode, allocation]),
      );
      if (selected) {
        for (const classCode of classCodes) {
          if (!allocationsByCode.has(classCode)) {
            allocationsByCode.set(classCode, { classCode, capacity: "1" });
          }
        }
      }
      return {
        ...period,
        wholeSchool: false,
        classAllocations: selected
          ? [...allocationsByCode.values()]
          : period.classAllocations.filter((allocation) => !classCodeSet.has(allocation.classCode)),
      };
    }));
  }

  function updateWholeSchoolSelection(index, selected) {
    setPeriods((current) => current.map((period, periodIndex) => (
      periodIndex === index
        ? {
          ...period,
          wholeSchool: selected,
          classAllocations: selected ? [] : period.classAllocations,
        }
        : period
    )));
  }

  function applyClassAllocationCapacity(index, classCodes, capacity) {
    setPeriods((current) => current.map((period, periodIndex) => {
      if (periodIndex !== index) return period;
      const allocationsByCode = new Map(
        period.classAllocations.map((allocation) => [allocation.classCode, allocation]),
      );
      for (const classCode of classCodes) {
        allocationsByCode.set(classCode, { classCode, capacity });
      }
      return {
        ...period,
        wholeSchool: false,
        classAllocations: [...allocationsByCode.values()],
      };
    }));
  }

  function applyEditorCommand(command, value) {
    editorRef.current?.focus();
    document.execCommand(command, false, value);
    if (editorRef.current) {
      setForm((current) => ({
        ...current,
        detail: sanitizeActivityHtml(editorRef.current.innerHTML),
      }));
    }
    syncEditorCommands();
  }

  function syncEditorCommands() {
    const editor = editorRef.current;
    const selection = window.getSelection();
    if (!editor || !selection?.anchorNode || !editor.contains(selection.anchorNode)) {
      setActiveEditorCommands({});
      return;
    }
    setActiveEditorCommands({
      bold: document.queryCommandState("bold"),
      italic: document.queryCommandState("italic"),
      underline: document.queryCommandState("underline"),
      unorderedList: document.queryCommandState("insertUnorderedList"),
      orderedList: document.queryCommandState("insertOrderedList"),
    });
  }

  function handleEditorInput(event) {
    const sanitized = sanitizeActivityHtml(event.currentTarget.innerHTML);
    if (sanitized !== event.currentTarget.innerHTML) {
      event.currentTarget.innerHTML = sanitized;
    }
    setForm((current) => ({ ...current, detail: sanitized }));
  }

  async function submitActivity(event) {
    event.preventDefault();
    setError("");
    if (!schoolYearId) {
      setError(schoolYearsError || "Vui lòng chọn năm học và học kỳ.");
      return;
    }
    let periodPayload;
    try {
      periodPayload = periods.map((period) => {
        const registrationBegin = new Date(period.registrationBegin);
        const registrationEnd = new Date(period.registrationEnd);
        const timeBegin = new Date(period.timeBegin);
        const timeEnd = new Date(period.timeEnd);
        const capacity = Number(period.capacity);
        const classAllocations = (period.wholeSchool ? [] : period.classAllocations).map((allocation) => ({
          classCode: allocation.classCode.trim(),
          capacity: Number(allocation.capacity),
        }));
        if (!period.wholeSchool && classAllocations.length === 0) {
          throw new Error(`Chọn “Toàn trường” hoặc phân bổ ít nhất một lớp cho ${period.name || "mỗi đợt"}.`);
        }
        if (
          !period.name.trim() ||
          !period.location.trim() ||
          Number.isNaN(registrationBegin.getTime()) ||
          Number.isNaN(registrationEnd.getTime()) ||
          Number.isNaN(timeBegin.getTime()) ||
          Number.isNaN(timeEnd.getTime()) ||
          registrationEnd < registrationBegin ||
          registrationEnd > timeBegin ||
          timeEnd <= timeBegin ||
          !Number.isInteger(capacity) ||
          capacity < 1 ||
          classAllocations.some((allocation) => (
            !allocation.classCode || !Number.isInteger(allocation.capacity) || allocation.capacity < 1
          )) ||
          classAllocations.reduce((total, allocation) => total + allocation.capacity, 0) > capacity
        ) {
          throw new Error("Mỗi đợt cần có tên, địa điểm, thời gian hợp lệ và số lượng phân bổ theo lớp không vượt quá chỉ tiêu đợt.");
        }
        return {
          ...(period.id ? { id: period.id } : {}),
          name: period.name.trim(),
          location: period.location.trim(),
          registrationBegin: registrationBegin.toISOString(),
          registrationEnd: registrationEnd.toISOString(),
          timeBegin: timeBegin.toISOString(),
          timeEnd: timeEnd.toISOString(),
          capacity,
          classAllocations,
        };
      });
      if (periodPayload.length === 0) throw new Error("Thêm ít nhất một đợt hoạt động.");
    } catch (validationError) {
      setError(validationError.message);
      return;
    }
    if (periods.some((period) => period.files.length > 10 || period.files.some((file) => file.size > 20 * 1024 * 1024))) {
      setError("Mỗi đợt được đính kèm tối đa 10 tệp, mỗi tệp không vượt quá 20 MB.");
      return;
    }
    setSaving(true);
    try {
      const eventStarts = periodPayload.map((period) => new Date(period.timeBegin).getTime());
      const eventEnds = periodPayload.map((period) => new Date(period.timeEnd).getTime());
      const submitAction = event.nativeEvent.submitter?.value || "publish";
      const isDraft = submitAction === "draft";
      const isArchived = submitAction === "archive";
      const payload = {
        ...(isEditing ? { activityCode: activity.activityCode } : {}),
        title: form.title.trim(),
        activityCategory: form.activityCategory,
        participationType: form.participationType,
        schoolYearId: Number(schoolYearId),
        detail: sanitizeActivityHtml(form.detail),
        timeBegin: new Date(Math.min(...eventStarts)).toISOString(),
        timeEnd: new Date(Math.max(...eventEnds)).toISOString(),
        slot: periodPayload.reduce((total, period) => total + period.capacity, 0),
        score: 0,
        location: periodPayload[0].location,
        isDraft,
        isArchived,
        requiresApproval: false,
        periods: periodPayload,
      };
      const result = isEditing
        ? await updateActivity(id, payload)
        : await createActivity(payload);
      const savedActivity = result?.data;
      const activityId = id || savedActivity?.id;
      const periodsWithFiles = periods
        .map((period, index) => ({ period, index }))
        .filter(({ period }) => period.files.length > 0);
      const hasUploads = periodsWithFiles.length > 0;
      if (hasUploads && !activityId) {
        throw new Error("Không nhận được mã hoạt động để tải tệp đính kèm.");
      }

      const periodIndexByInputIndex = getPeriodIndexByInputIndex(periodPayload);

      const uploadFailures = [];
      if (coverImageFile) {
        try {
          await uploadActivityImage(activityId, coverImageFile);
        } catch (uploadError) {
          uploadFailures.push(`Ảnh bìa: ${getAttachmentErrorMessage(uploadError)}`);
        }
      }
      for (const { period, index } of periodsWithFiles) {
        try {
          const uploadedFiles = await uploadActivityAttachments(activityId, period.files, {
            periodId: period.id,
            periodIndex: periodIndexByInputIndex.get(index),
          });
          if (
            uploadedFiles.length !== period.files.length ||
            uploadedFiles.some((file) => file.periodId == null)
          ) {
            throw new Error(`Máy chủ chưa gắn tệp vào "${period.name}". Vui lòng thử tải lại tệp.`);
          }
          const persistedAttachments = await getActivityAttachments(activityId);
          const persistedById = new Map(
            persistedAttachments.map((attachment) => [String(attachment.id), attachment]),
          );
          if (uploadedFiles.some((file) => {
            const persisted = persistedById.get(String(file.id));
            return !persisted || Number(persisted.periodId) !== Number(file.periodId);
          })) {
            throw new Error(`Máy chủ chưa lưu đầy đủ tệp của "${period.name}". Vui lòng thử tải lại tệp.`);
          }
        } catch (uploadError) {
          uploadFailures.push(`Tệp đợt "${period.name}": ${getAttachmentErrorMessage(uploadError)}`);
        }
      }
      if (uploadFailures.length > 0) {
        if (isArchived) {
          navigate("/activities/ended", {
            replace: true,
            state: { notice: `Hoạt động đã lưu trữ nhưng có tệp chưa tải lên: ${uploadFailures.join("; ")}` },
          });
          return;
        }
        navigate(`/activities/${encodeURIComponent(activityId)}`, {
          replace: true,
          state: {
            notice: `Hoạt động đã lưu nhưng có tệp chưa tải lên: ${uploadFailures.join("; ")}`,
          },
        });
        return;
      }
      const uploadedFileCount = periodsWithFiles.reduce(
        (total, { period }) => total + period.files.length,
        0,
      );
      if (uploadedFileCount > 0) {
        if (isArchived) {
          navigate("/activities/ended", {
            replace: true,
            state: { notice: `Đã lưu trữ hoạt động và tải lên ${uploadedFileCount} tệp trong các đợt.` },
          });
          return;
        }
        navigate(`/activities/${encodeURIComponent(activityId)}`, {
          state: { notice: `Đã tải lên ${uploadedFileCount} tệp trong các đợt.` },
        });
        return;
      }
      if (isArchived) {
        navigate("/activities/ended", {
          replace: true,
          state: { notice: "Đã lưu trữ hoạt động." },
        });
        return;
      }
      navigate("/activities", { state: { notice: isEditing ? "Đã cập nhật hoạt động." : "Đã đăng hoạt động mới." } });
    } catch (requestError) {
      setError(getActivityErrorMessage(requestError));
    } finally {
      setSaving(false);
    }
  }

  if (!canManage) return <section className="activity-form-page"><p>Bạn không có quyền quản lý hoạt động.</p></section>;
  if (loading) return <section className="activity-form-page"><p>Đang tải thông tin hoạt động...</p></section>;
  if (isEditing && (!activity || !canEditThisActivity)) {
    return (
      <section className="activity-form-page">
        <p role="alert">{error || "Bạn không có quyền chỉnh sửa hoạt động này."}</p>
        <Link to="/activities">Quay lại danh sách hoạt động</Link>
      </section>
    );
  }

  return (
    <section className="activity-form-page" aria-labelledby="activity-form-heading">
      <Link className="activity-form-back" to="/activities">
        ← Quay lại danh sách hoạt động
      </Link>
      <header className="activity-form-page__title-row">
        <div>
          <h1 id="activity-form-heading">{isEditing ? "Cập nhật hoạt động" : "Tạo hoạt động mới"}</h1>
        </div>
        <span className="activity-form-status">
          {isEditing && activity?.isDraft ? "Bản nháp" : "Đang soạn thảo"}
        </span>
      </header>
      <div className="activity-form-page__card">
        <form className="activity-form" onSubmit={submitActivity}>
          <section className="activity-form__section">
            <h2>Thông tin cơ bản</h2>
            <label className="activity-form__title-field">
              <span className="activity-form__title-label">
                Tên hoạt động <span aria-hidden="true">*</span>
              </span>
              <input name="title" value={form.title} onChange={updateField} required maxLength="300" placeholder="Nhập tên hoạt động sinh viên..." />
            </label>
            <div className="activity-form__basics-grid">
              <label>
                <span className="activity-form__required-label">
                  Loại hoạt động <span aria-hidden="true">*</span>
                </span>
                <select
                  name="activityCategory"
                  value={form.activityCategory}
                  onChange={updateField}
                  required
                >
                  <option value="">Chọn loại hoạt động</option>
                  {activityCategories.map((category) => (
                    <option key={category} value={category}>{category}</option>
                  ))}
                </select>
              </label>
              <label>
                <span className="activity-form__required-label">
                  Hình thức tham gia <span aria-hidden="true">*</span>
                </span>
                <select
                  name="participationType"
                  value={form.participationType}
                  onChange={updateField}
                  required
                >
                  {participationTypes.map((type) => (
                    <option key={type} value={type}>{type}</option>
                  ))}
                </select>
              </label>
              <label>
                <span className="activity-form__required-label">
                  Năm học <span aria-hidden="true">*</span>
                </span>
                <select
                  name="schoolYear"
                  value={selectedSchoolYear?.year || ""}
                  onChange={(event) => {
                    const year = event.target.value;
                    const matchingSemester = schoolYears.find(
                      (item) => item.year === year &&
                        Number(item.semester) === Number(selectedSchoolYear?.semester),
                    ) || schoolYears.find((item) => item.year === year);
                    setSchoolYearId(matchingSemester ? String(matchingSemester.id) : "");
                  }}
                  required
                  disabled={schoolYearsLoading || schoolYears.length === 0}
                >
                  <option value="">Chọn năm học</option>
                  {availableSchoolYears.map((year) => (
                    <option key={year} value={year}>{year}</option>
                  ))}
                </select>
              </label>
              <label>
                <span className="activity-form__required-label">
                  Học kỳ <span aria-hidden="true">*</span>
                </span>
                <select
                  name="semester"
                  value={selectedSchoolYear ? String(selectedSchoolYear.semester) : ""}
                  onChange={(event) => {
                    const matchingSemester = schoolYears.find(
                      (item) => item.year === selectedSchoolYear?.year &&
                        String(item.semester) === event.target.value,
                    );
                    setSchoolYearId(matchingSemester ? String(matchingSemester.id) : "");
                  }}
                  required
                  disabled={schoolYearsLoading || !selectedSchoolYear}
                >
                  <option value="">Chọn học kỳ</option>
                  {schoolYears
                    .filter((item) => item.year === selectedSchoolYear?.year)
                    .map((semester) => (
                      <option key={semester.id} value={semester.semester}>
                        Học kỳ {semester.semester}
                      </option>
                    ))}
                </select>
              </label>
            </div>
            {schoolYearsError && <p className="activity-form__error" role="alert">{schoolYearsError}</p>}
            {!schoolYearsLoading && !schoolYearsError && schoolYears.length === 0 && (
              <p className="activity-form__error" role="alert">Chưa có dữ liệu học kỳ để chọn.</p>
            )}
          </section>

          <section className="activity-form__section activity-form__period-section">
            <div className="activity-form__section-heading">
              <div>
                <h2>Các đợt tổ chức</h2>
                <p>Mỗi đợt có thời gian đăng ký, lịch tổ chức và số lượng riêng.</p>
              </div>
              <button type="button" className="activity-form__add-period" onClick={() => setPeriods((current) => [...current, emptyPeriod(current.length + 1)])}>
                + Thêm đợt
              </button>
            </div>
            {periods.map((period, index) => (
              <fieldset className="activity-period" key={index}>
                <legend>
                  <span>Đợt {index + 1}</span>
                  {periods.length > 1 && (
                    <button type="button" onClick={() => setPeriods((current) => current.filter((_, periodIndex) => periodIndex !== index))}>
                      Xóa đợt
                    </button>
                  )}
                </legend>
                <div className="activity-form__row">
                  <label>
                    Tên đợt
                    <input value={period.name} onChange={(event) => updatePeriod(index, "name", event.target.value)} required maxLength="120" placeholder={`Đợt ${index + 1}`} />
                  </label>
                  <label>
                    Số lượng
                    <input type="number" min="1" value={period.capacity} onChange={(event) => updatePeriod(index, "capacity", event.target.value)} required placeholder="Nhập số lượng, ví dụ: 400" />
                  </label>
                </div>
                <div className="activity-form__row">
                  <label>
                    Địa điểm của đợt
                    <select
                      value={!period.location ? "" : getKnownLocation(period.location) || "Khác"}
                      onChange={(event) => updatePeriod(index, "location", event.target.value === "Khác" ? "" : event.target.value)}
                      required={!period.location}
                    >
                      <option value="">Chọn địa điểm</option>
                      {locations.map((location) => <option key={location}>{location}</option>)}
                      <option value="Khác">Địa điểm khác...</option>
                    </select>
                  </label>
                  {!getKnownLocation(period.location) && (
                    <label>
                      Địa điểm cụ thể
                      <input
                        value={period.location}
                        onChange={(event) => updatePeriod(index, "location", event.target.value)}
                        required
                        maxLength="300"
                        placeholder="Nhập địa điểm tổ chức đợt này"
                      />
                    </label>
                  )}
                </div>
                <div className="activity-period-class-allocation">
                  <label className="activity-period-whole-school">
                    <input
                      type="checkbox"
                      checked={period.wholeSchool}
                      onChange={(event) => updateWholeSchoolSelection(index, event.target.checked)}
                    />
                    <span>
                      <strong>Toàn trường</strong>
                      <small>Bỏ chọn để phân bổ chỉ tiêu theo lớp.</small>
                    </span>
                  </label>
                  {period.wholeSchool ? (
                    <small>Đợt áp dụng cho sinh viên toàn trường với chỉ tiêu chung.</small>
                  ) : (
                    <>
                      <strong>Phân bổ chỗ theo lớp</strong>
                      {classesError && <p className="activity-form__error" role="alert">Không tải được danh sách lớp: {classesError}</p>}
                      {classes.length > 0 ? (
                        <ClassAllocationEditor
                          classes={classes}
                          period={period}
                          periodIndex={index}
                          onToggleClasses={updateClassAllocationSelection}
                          onSetClassCapacity={updateClassAllocationCapacity}
                          onApplyCapacity={applyClassAllocationCapacity}
                        />
                      ) : !classesError ? (
                        <small>Đang tải danh sách lớp...</small>
                      ) : null}
                    </>
                  )}
                </div>
                <p className="activity-period__label">Thời gian đăng ký</p>
                <div className="activity-form__row">
                  <label>Mở đăng ký<input type="datetime-local" value={period.registrationBegin} onChange={(event) => updatePeriod(index, "registrationBegin", event.target.value)} required /></label>
                  <label>Đóng đăng ký<input type="datetime-local" value={period.registrationEnd} onChange={(event) => updatePeriod(index, "registrationEnd", event.target.value)} required /></label>
                </div>
                <p className="activity-period__label">Thời gian tổ chức</p>
                <div className="activity-form__row">
                  <label>Bắt đầu<input type="datetime-local" value={period.timeBegin} onChange={(event) => updatePeriod(index, "timeBegin", event.target.value)} required /></label>
                  <label>Kết thúc<input type="datetime-local" value={period.timeEnd} onChange={(event) => updatePeriod(index, "timeEnd", event.target.value)} required /></label>
                </div>
                <label className="activity-file-upload">
                  Tệp đính kèm của {period.name || `đợt ${index + 1}`}
                  <input
                    type="file"
                    multiple
                    onChange={(event) => {
                      const selectedFiles = Array.from(event.target.files || []);
                      setPeriods((current) => current.map((item, periodIndex) => (
                        periodIndex === index
                          ? {
                            ...item,
                            files: [
                              ...item.files,
                              ...selectedFiles.filter((selected) => !item.files.some((file) => (
                                file.name === selected.name &&
                                file.size === selected.size &&
                                file.lastModified === selected.lastModified
                              ))),
                            ],
                          }
                          : item
                      )));
                      event.target.value = "";
                    }}
                    aria-label={`Chọn tệp đính kèm cho đợt ${index + 1}`}
                  />
                  <small>Hỗ trợ PDF, Word, Excel, hình ảnh và các định dạng khác; có thể chọn nhiều tệp cùng lúc. Tối đa 10 tệp, mỗi tệp không quá 20 MB.</small>
                </label>
                {attachmentLoadError && (
                  <p className="activity-form__error" role="alert">
                    Không tải được danh sách tệp đính kèm hiện có: {attachmentLoadError}
                  </p>
                )}
                {period.files.length > 0 && (
                  <ul className="activity-attachment-list" aria-label="Tệp sắp tải lên">
                    {period.files.map((file, fileIndex) => (
                      <li key={`${file.name}-${file.lastModified}-${fileIndex}`}>
                        <span>{file.name} ({formatFileSize(file.size)})</span>
                        <button
                          type="button"
                          onClick={() => updatePeriod(index, "files", period.files.filter((_, currentIndex) => currentIndex !== fileIndex))}
                          aria-label={`Bỏ tệp ${file.name}`}
                        >
                          ×
                        </button>
                      </li>
                    ))}
                  </ul>
                )}
                {period.existingAttachments.length > 0 && (
                  <div className="activity-period__existing-files">
                    <span className="activity-form__label">Tệp đã đính kèm đợt này</span>
                    <ul className="activity-attachment-list">
                      {period.existingAttachments.map((attachment) => (
                        <li key={attachment.id}>
                          <button
                            type="button"
                            className="activity-attachment-download"
                            onClick={() => downloadAttachment(id, attachment, setError)}
                          >
                            {attachment.filename}
                          </button>
                          <span>{formatFileSize(attachment.size)}</span>
                        </li>
                      ))}
                    </ul>
                  </div>
                )}
              </fieldset>
            ))}
          </section>

          <section className="activity-form__section activity-form__settings-section">
            <h2>Thiết lập &amp; Mô tả</h2>
            <p>Đăng ký hoạt động được xác nhận tự động. Quyền duyệt minh chứng được quản lý tại trang cấp quyền riêng.</p>
            <div className="activity-form__field">
              <span className="activity-form__label">Mô tả hoạt động</span>
              <div className="activity-editor" role="toolbar" aria-label="Định dạng mô tả">
                <button type="button" className={activeEditorCommands.bold ? "is-active" : ""} aria-pressed={Boolean(activeEditorCommands.bold)} onMouseDown={(event) => event.preventDefault()} onClick={() => applyEditorCommand("bold")} aria-label="In đậm"><strong>B</strong></button>
                <button type="button" className={activeEditorCommands.italic ? "is-active" : ""} aria-pressed={Boolean(activeEditorCommands.italic)} onMouseDown={(event) => event.preventDefault()} onClick={() => applyEditorCommand("italic")} aria-label="In nghiêng"><em>I</em></button>
                <button type="button" className={activeEditorCommands.underline ? "is-active" : ""} aria-pressed={Boolean(activeEditorCommands.underline)} onMouseDown={(event) => event.preventDefault()} onClick={() => applyEditorCommand("underline")} aria-label="Gạch chân"><u>U</u></button>
                <button type="button" className={activeEditorCommands.unorderedList ? "is-active" : ""} aria-pressed={Boolean(activeEditorCommands.unorderedList)} onMouseDown={(event) => event.preventDefault()} onClick={() => applyEditorCommand("insertUnorderedList")} aria-label="Danh sách dấu đầu dòng">• Danh sách</button>
                <button type="button" className={activeEditorCommands.orderedList ? "is-active" : ""} aria-pressed={Boolean(activeEditorCommands.orderedList)} onMouseDown={(event) => event.preventDefault()} onClick={() => applyEditorCommand("insertOrderedList")} aria-label="Danh sách đánh số">1. Danh sách</button>
              </div>
              <p className="activity-form__description-hint">
                Mô tả rõ mục đích, đối tượng tham dự, nội dung, thời gian/địa điểm, yêu cầu tham gia, hồ sơ cần chuẩn bị và hạn hoàn thành.
              </p>
              <div
                ref={editorRef}
                className="activity-editor__content"
                contentEditable
                suppressContentEditableWarning
                role="textbox"
                aria-label="Mô tả hoạt động"
                aria-multiline="true"
                onInput={handleEditorInput}
                onBlur={() => setActiveEditorCommands({})}
              />
            </div>
            {error && <p className="activity-form__error" role="alert">{error}</p>}
          </section>

          <footer className="activity-form-footer">
            <div className="activity-form__actions">
              <button type="button" onClick={() => navigate("/activities")}>Hủy</button>
              {(!isEditing || activity.isDraft) && (
                <button type="submit" name="submitAction" value="draft" disabled={saving}>
                  {saving ? "Đang lưu..." : "Lưu nháp"}
                </button>
              )}
              {isEditing && activity && !activity.isDraft && (
                <button type="submit" name="submitAction" value="archive" disabled={saving}>
                  {saving ? "Đang lưu..." : "Lưu trữ"}
                </button>
              )}
              <button type="submit" name="submitAction" value="publish" disabled={saving}>
                {saving ? "Đang lưu..." : isEditing && !activity.isDraft ? "Lưu thay đổi" : "Đăng hoạt động"}
              </button>
            </div>
          </footer>
        </form>
      </div>
    </section>
  );
}

function toDateTimeLocal(value) {
  if (!value) return "";
  const date = new Date(value);
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60_000);
  return local.toISOString().slice(0, 16);
}

function emptyPeriod(index) {
  return {
    name: `Đợt ${index}`,
    location: "",
    registrationBegin: "",
    registrationEnd: "",
    timeBegin: "",
    timeEnd: "",
    capacity: "",
    wholeSchool: true,
    classAllocations: [],
    existingAttachments: [],
    files: [],
  };
}

function ClassAllocationEditor({
  classes,
  period,
  periodIndex,
  onToggleClasses,
  onSetClassCapacity,
  onApplyCapacity,
}) {
  const [filter, setFilter] = useState("");
  const [bulkCapacity, setBulkCapacity] = useState("");
  const normalizedFilter = filter.trim().toLocaleUpperCase("vi");
  const matchingClasses = classes.filter((classItem) => (
    String(classItem.code || "").toLocaleUpperCase("vi").includes(normalizedFilter)
  ));
  const matchingCodes = matchingClasses.map((classItem) => classItem.code);
  const allocationsByCode = new Map(
    period.classAllocations.map((allocation) => [allocation.classCode, allocation]),
  );
  const allMatchingSelected = matchingClasses.length > 0 &&
    matchingClasses.every((classItem) => allocationsByCode.has(classItem.code));
  const allocatedTotal = period.classAllocations.reduce(
    (total, allocation) => total + (Number(allocation.capacity) || 0),
    0,
  );
  const bulkCapacityValue = Number(bulkCapacity);
  const otherAllocatedTotal = period.classAllocations.reduce(
    (total, allocation) => total + (
      matchingCodes.includes(allocation.classCode) ? 0 : Number(allocation.capacity) || 0
    ),
    0,
  );
  const bulkTotal = otherAllocatedTotal + matchingClasses.length * bulkCapacityValue;
  const bulkCapacityValid = Number.isInteger(bulkCapacityValue) && bulkCapacityValue > 0;
  const bulkOverCapacity = bulkCapacityValid &&
    bulkTotal > (Number(period.capacity) || 0);

  return (
    <>
      <div className="activity-period-class-allocation__controls">
        <label>
          <span>Lọc lớp</span>
          <input
            type="search"
            value={filter}
            onChange={(event) => setFilter(event.target.value)}
            placeholder="Ví dụ: ITK48"
            aria-label="Lọc lớp theo mã lớp"
          />
        </label>
        <button
          type="button"
          className="activity-period-class-allocation__action"
          disabled={matchingClasses.length === 0}
          onClick={() => onToggleClasses(periodIndex, matchingCodes, !allMatchingSelected)}
        >
          {allMatchingSelected
            ? `Bỏ chọn lớp đang lọc (${matchingClasses.length})`
            : `Chọn tất cả lớp đang lọc (${matchingClasses.length})`}
        </button>
      </div>
      <div className="activity-period-class-allocation__bulk">
        <label>
          <span>Số chỗ mỗi lớp đang lọc</span>
          <input
            type="number"
            min="1"
            value={bulkCapacity}
            onChange={(event) => setBulkCapacity(event.target.value)}
            aria-label="Số chỗ áp dụng nhanh cho các lớp đang lọc"
          />
        </label>
        <button
          type="button"
          className="activity-period-class-allocation__action"
          disabled={!matchingClasses.length || !bulkCapacityValid || bulkOverCapacity}
          onClick={() => onApplyCapacity(periodIndex, matchingCodes, String(bulkCapacityValue))}
        >
          Áp dụng nhanh ({matchingClasses.length} lớp)
        </button>
      </div>
      {bulkOverCapacity && (
        <small className="activity-period-class-allocation__error" role="alert">
          Tổng chỉ tiêu sau khi áp dụng sẽ vượt số chỗ của đợt.
        </small>
      )}
      <div className="activity-period-class-allocation__list">
        {matchingClasses.map((classItem) => {
          const allocation = allocationsByCode.get(classItem.code);
          return (
            <label key={classItem.code}>
              <span>
                <input
                  type="checkbox"
                  checked={Boolean(allocation)}
                  onChange={(event) => onToggleClasses(
                    periodIndex,
                    [classItem.code],
                    event.target.checked,
                  )}
                />
                {classItem.code} <small>({classItem.studentCount} SV)</small>
              </span>
              {allocation && (
                <input
                  type="number"
                  min="1"
                  aria-label={`Số chỗ cho lớp ${classItem.code}`}
                  value={allocation.capacity}
                  onChange={(event) => onSetClassCapacity(
                    periodIndex,
                    classItem.code,
                    event.target.value,
                  )}
                />
              )}
            </label>
          );
        })}
        {matchingClasses.length === 0 && <small>Không tìm thấy lớp phù hợp.</small>}
      </div>
      <small>
        Đã phân bổ {allocatedTotal}/{Number(period.capacity) || 0} chỗ
      </small>
    </>
  );
}

function isAcademicYear(value) {
  const match = /^(\d{4})-(\d{4})$/.exec(String(value || ""));
  return Boolean(match && Number(match[2]) === Number(match[1]) + 1);
}

function getPeriodIndexByInputIndex(periods) {
  // The upload API resolves period_index by ID order; newly added periods receive later IDs.
  const orderedPeriods = periods.map((period, inputIndex) => ({
    period,
    inputIndex,
    periodId: Number(period.id),
  }));
  orderedPeriods.sort((left, right) => {
    const leftHasId = Number.isInteger(left.periodId) && left.periodId > 0;
    const rightHasId = Number.isInteger(right.periodId) && right.periodId > 0;
    if (leftHasId && rightHasId) return left.periodId - right.periodId;
    if (leftHasId) return -1;
    if (rightHasId) return 1;
    return left.inputIndex - right.inputIndex;
  });
  return new Map(orderedPeriods.map(({ inputIndex }, index) => [inputIndex, index]));
}

function isCoverImageFile(file) {
  return ["image/jpeg", "image/png", "image/gif", "image/webp"].includes(file.type) ||
    /\.(jpe?g|png|gif|webp)$/i.test(file.name);
}

function getKnownLocation(location) {
  return locations.includes(location) ? location : previousLocationNames[location] || "";
}

function getSemesterForDate(semesters, value) {
  const date = value ? new Date(value) : new Date();
  if (Number.isNaN(date.getTime())) return semesters[0];
  const month = date.getMonth() + 1;
  let startYear = date.getFullYear();
  let semester = 1;
  if (month < 2) {
    startYear -= 1;
  } else if (month < 8) {
    startYear -= 1;
    semester = 2;
  }
  const year = `${startYear}-${startYear + 1}`;
  return semesters.find((item) => item.year === year && Number(item.semester) === semester) || semesters[0];
}

function periodFromLegacyActivity(activity, existingAttachments = []) {
  const start = toDateTimeLocal(activity.timeBegin);
  return {
    name: "Đợt 1",
    location: activity.location || "",
    registrationBegin: start,
    registrationEnd: start,
    timeBegin: start,
    timeEnd: toDateTimeLocal(activity.timeEnd),
    capacity: String(activity.slot ?? ""),
    wholeSchool: true,
    classAllocations: [],
    existingAttachments,
    files: [],
  };
}

function formatFileSize(size) {
  return size < 1024 * 1024
    ? `${Math.max(1, Math.round(size / 1024))} KB`
    : `${(size / (1024 * 1024)).toFixed(1)} MB`;
}

async function downloadAttachment(activityId, attachment, setError) {
  setError("");
  try {
    const blob = await getActivityAttachmentFile(activityId, attachment.id);
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = attachment.filename;
    link.click();
    window.setTimeout(() => URL.revokeObjectURL(url), 1000);
  } catch (requestError) {
    setError(getAttachmentErrorMessage(requestError));
  }
}

function getAttachmentErrorMessage(error) {
  if (error.response?.status === 404) {
    return "Backend chưa có API tệp đính kèm. Hãy khởi động lại backend rồi tải tệp lên lại.";
  }
  return getActivityErrorMessage(error);
}