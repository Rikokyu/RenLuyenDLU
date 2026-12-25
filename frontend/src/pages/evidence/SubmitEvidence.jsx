import React, { useCallback, useEffect, useRef, useState } from "react";
import { evidenceApi } from "../../services/evidenceService";
import { getCurrentUser } from "../../store/authStore";
import "./EvidenceImageGallery.css";

// Tao request_key ngau nhien, idempotent: moi lan mo modal la 1 key moi
function generateRequestKey() {
  const arr = new Uint8Array(18);
  crypto.getRandomValues(arr);
  return Array.from(arr, (b) => b.toString(16).padStart(2, "0")).join("");
}

const MAX_SIZE_MB = 5;
const MAX_IMAGES = 5;
const MAX_IMAGE_PIXELS = 20_000_000;
const ACCEPTED_TYPES = ["image/jpeg", "image/png"];
const ACCEPTED_EXT = [".jpg", ".jpeg", ".png"];

export default function SubmitEvidence({ onClose, onSubmitSuccess, targetUserId, editingEvidence }) {
  const user = getCurrentUser();
  const userId = targetUserId || user?.id;

  const [activities, setActivities] = useState([]);
  const [loadingActivities, setLoadingActivities] = useState(true);
  const [activitiesError, setActivitiesError] = useState("");

  const [search, setSearch] = useState("");
  const [selectedActivity, setSelectedActivity] = useState(null);
  const [files, setFiles] = useState([]);
  const [loadingImages, setLoadingImages] = useState(!!editingEvidence);
  const [previews, setPreviews] = useState([]);
  const [dragOver, setDragOver] = useState(false);

  const [uploading, setUploading] = useState(false);
  const [uploadProgress, setUploadProgress] = useState(0);
  const [uploadError, setUploadError] = useState("");

  // request_key: sinh 1 lan khi mo modal, dam bao idempotent
  const requestKeyRef = useRef(generateRequestKey());
  const submittingRef = useRef(false);

  const fileInputRef = useRef(null);

  // Load danh sach hoat dong da dang ky
  useEffect(() => {
    if (editingEvidence) return;
    let cancelled = false;
    setLoadingActivities(true);
    setActivitiesError("");
    evidenceApi
      .getRegisteredActivities(userId)
      .then((data) => {
        if (!cancelled) setActivities(data || []);
      })
      .catch((err) => {
        if (!cancelled)
          setActivitiesError(
            err.response?.data?.message || "Không thể tải danh sách hoạt động."
          );
      })
      .finally(() => {
        if (!cancelled) setLoadingActivities(false);
      });
    return () => { cancelled = true; };
  }, [userId, editingEvidence]);

  useEffect(() => {
    if (!editingEvidence) return;
    const controller = new AbortController();
    const { id } = editingEvidence;
    evidenceApi.getEvidenceImageNames(id, false, controller.signal)
      .then((names) => Promise.all(names.map(async (name, index) => {
        const blob = await evidenceApi.getEvidenceImage(id, false, index, controller.signal);
        return new File([blob], name, { type: blob.type });
      })))
      .then((images) => { if (!controller.signal.aborted) setFiles(images); })
      .catch(() => {
        if (!controller.signal.aborted) setUploadError("Không thể tải ảnh cũ. Bạn có thể chọn ảnh thay thế.");
      })
      .finally(() => { if (!controller.signal.aborted) setLoadingImages(false); });
    return () => controller.abort();
  }, [editingEvidence]);

  // Preview anh khi chon file
  useEffect(() => {
    const items = files.map((file) => ({ file, url: URL.createObjectURL(file) }));
    setPreviews(items);
    return () => items.forEach(({ url }) => URL.revokeObjectURL(url));
  }, [files]);

  const filteredActivities = activities.filter(
    (a) =>
      !search.trim() ||
      a.title.toLowerCase().includes(search.toLowerCase()) ||
      a.activityCode.toLowerCase().includes(search.toLowerCase())
  );

  const validateFile = useCallback((f) => {
    if (!f) return "Vui lòng chọn một ảnh.";
    if (!ACCEPTED_TYPES.includes(f.type)) return "Chỉ chấp nhận ảnh JPG hoặc PNG.";
    const ext = f.name.slice(f.name.lastIndexOf(".")).toLowerCase();
    if (!ACCEPTED_EXT.includes(ext)) return "Tên tệp không hợp lệ.";
    if (f.size > MAX_SIZE_MB * 1024 * 1024) return "Ảnh không được vượt quá 5 MB.";
    return null;
  }, []);

  const handleFileSelect = (newFiles) => {
    if (submittingRef.current || loadingImages || newFiles.length === 0) return;
    if (files.length + newFiles.length > MAX_IMAGES) {
      setUploadError(`Chỉ được đính kèm tối đa ${MAX_IMAGES} ảnh.`);
      return;
    }
    for (const file of newFiles) {
      const error = validateFile(file);
      if (error) {
        setUploadError(`${file.name}: ${error}`);
        return;
      }
    }
    setUploadError("");
    setFiles([...files, ...newFiles]);
    requestKeyRef.current = generateRequestKey();
  };

  const handleInputChange = (event) => {
    handleFileSelect(Array.from(event.target.files));
    event.target.value = "";
  };

  const handleDrop = (event) => {
    event.preventDefault();
    setDragOver(false);
    handleFileSelect(Array.from(event.dataTransfer.files));
  };

  const removeFile = (index) => {
    if (submittingRef.current) return;
    setFiles((current) => current.filter((_, position) => position !== index));
    setUploadError("");
    requestKeyRef.current = generateRequestKey();
  };

  const handleSubmit = async () => {
    if (submittingRef.current || loadingImages) return;
    if (!editingEvidence && !selectedActivity) { setUploadError("Vui lòng chọn hoạt động muốn nộp minh chứng."); return; }
    if (files.length === 0) { setUploadError("Vui lòng chọn ảnh minh chứng."); return; }
    submittingRef.current = true;
    setUploading(true);
    setUploadError("");
    setUploadProgress(0);

    try {
      for (const file of files) {
        let bitmap;
        try {
          bitmap = await createImageBitmap(file);
        } catch {
          setUploadError(`${file.name}: Không đọc được ảnh JPG hoặc PNG.`);
          return;
        }
        const { width, height } = bitmap;
        bitmap.close();
        if (width * height > MAX_IMAGE_PIXELS) {
          setUploadError(`${file.name}: Ảnh có kích thước ${width} × ${height}, vượt giới hạn 20 triệu điểm ảnh.`);
          return;
        }
      }
      const result = await evidenceApi.submitEvidence({
        registrationId: selectedActivity?.registrationId,
        evidenceId: editingEvidence?.id,
        supplementReviewId: editingEvidence?.supplementReviewId,
        requestKey: requestKeyRef.current,
        files,
        userId,
        onUploadProgress: ({ loaded, total }) => {
          if (total) setUploadProgress(Math.min(99, Math.round(loaded * 100 / total)));
        },
      });
      setUploadProgress(100);
      if (onSubmitSuccess) onSubmitSuccess(result);
      onClose();
    } catch (err) {
      setUploadProgress(0);
      if (!editingEvidence && err.response?.data?.code === "evidence_already_submitted") {
        setActivities((current) => current.filter((activity) => activity.activityCode !== selectedActivity.activityCode));
        setSelectedActivity(null);
      }
      const msg =
        err.response?.data?.message ||
        "Không thể lưu minh chứng. Bạn có thể thử gửi lại.";
      setUploadError(msg);
    } finally {
      submittingRef.current = false;
      setUploading(false);
    }
  };

  return (
    <div className="modal-overlay-stu" onClick={(e) => e.target === e.currentTarget && !submittingRef.current && onClose()}>
      <div className="modal-content-stu submit-modal">
        {/* Tieu de */}
        <h2 className="text-large font-bold modal-title-bar">
          <span>{editingEvidence ? "Bổ sung minh chứng" : "Nộp minh chứng"}</span>
          <button className="btn-modal-close" onClick={onClose} disabled={uploading} title="Đóng" aria-label="Đóng hộp nộp minh chứng">&#x2715;</button>
        </h2>

        {/* Buoc 1: Chon hoat dong */}
        {editingEvidence ? (
          <div className="submit-section">
            <p className="submit-section-label">{editingEvidence.event}</p>
            {editingEvidence.rejectionReason && (
              <p className="evidence-review-reason"><strong>Yêu cầu bổ sung:</strong> {editingEvidence.rejectionReason}</p>
            )}
          </div>
        ) : <div className="submit-section">
          <p className="submit-section-label">Bước 1: Chọn hoạt động đã đăng ký</p>
          <input
            type="text"
            className="input-stu"
            placeholder="Tìm kiếm theo tên hoặc mã hoạt động..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            disabled={uploading}
          />
          <div className="activity-list-box">
            {loadingActivities && <p className="activity-hint">Đang tải danh sách...</p>}
            {activitiesError && <p className="activity-hint error-hint">{activitiesError}</p>}
            {!loadingActivities && !activitiesError && filteredActivities.length === 0 && (
              <p className="activity-hint">Không có hoạt động phù hợp để nộp minh chứng.</p>
            )}
            {filteredActivities.map((a) => (
              <div
                key={a.registrationId}
                className={`activity-option ${selectedActivity?.registrationId === a.registrationId ? "selected" : ""}`}
                onClick={() => {
                  if (submittingRef.current) return;
                  if (selectedActivity?.registrationId !== a.registrationId) requestKeyRef.current = generateRequestKey();
                  setSelectedActivity(a);
                }}
                role="option"
                aria-selected={selectedActivity?.registrationId === a.registrationId}
              >
                <span className="activity-option-title">{a.title}</span>
                <span className="activity-option-meta">{a.activityCode}</span>
              </div>
            ))}
          </div>
          {selectedActivity && (
            <div className="selected-activity-badge">
              Đã chọn: <strong>{selectedActivity.title}</strong> ({selectedActivity.activityCode})
            </div>
          )}
        </div>}

        {/* Buoc 2: Tai anh minh chung */}
        <div className="submit-section">
          <p className="submit-section-label">{editingEvidence ? "Chỉnh sửa ảnh đính kèm" : "Bước 2: Tải ảnh minh chứng"}</p>
          {loadingImages && <p role="status">Đang tải ảnh đã nộp...</p>}

          <button
            type="button"
            className={`dropzone-box ${dragOver ? "dragover" : ""} ${files.length ? "has-file" : ""}`}
            onDragOver={(e) => { e.preventDefault(); setDragOver(true); }}
            onDragLeave={() => setDragOver(false)}
            onDrop={handleDrop}
            onClick={() => !uploading && fileInputRef.current?.click()}
            disabled={uploading || loadingImages}
            aria-label="Chọn hoặc kéo thả ảnh minh chứng"
          >
            <span className="dropzone-placeholder">
              <span className="dropzone-icon">&#128247;</span>
              <span className="dropzone-text">
                {dragOver ? "Thả ảnh vào đây" : "Kéo thả hoặc bấm để chọn ảnh"}
              </span>
              <span className="dropzone-hint">JPG hoặc PNG · Tối đa 5 ảnh, mỗi ảnh 5 MB</span>
            </span>
          </button>
          <input
            ref={fileInputRef}
            type="file"
            multiple
            accept=".jpg,.jpeg,.png"
            style={{ display: "none" }}
            onChange={handleInputChange}
          />
          {previews.length > 0 && (
            <div className="evidence-image-gallery">
              {previews.map(({ file, url }, index) => (
                <figure key={url}>
                  <img src={url} alt={file.name} />
                  <figcaption>{file.name}</figcaption>
                  <button type="button" className="btn-stu btn-orange" disabled={uploading}
                    aria-label={`Xóa ảnh ${file.name}`} onClick={() => removeFile(index)}>
                    Xóa ảnh
                  </button>
                </figure>
              ))}
            </div>
          )}
        </div>

        {/* Progress bar */}
        {uploading && (
          <div className="progress-bar-container">
            <div
              className="progress-bar-fill"
              style={{ width: `${uploadProgress}%`, transition: "width 0.15s ease" }}
            />
          </div>
        )}

        {/* Loi */}
        {uploadError && <p role="alert" className="student-evidence-error">{uploadError}</p>}

        {/* Nut hanh dong */}
        <div className="modal-actions-right">
          <button className="btn-stu btn-orange" onClick={onClose} disabled={uploading}>
            Thoát
          </button>
          <button
            className="btn-stu btn-green"
            onClick={handleSubmit}
            disabled={uploading || loadingImages || (!editingEvidence && !selectedActivity) || !files.length}
          >
            {uploading ? "Đang gửi…" : editingEvidence ? "Gửi lại để duyệt" : "Nộp minh chứng"}
          </button>
        </div>
      </div>
    </div>
  );
}
