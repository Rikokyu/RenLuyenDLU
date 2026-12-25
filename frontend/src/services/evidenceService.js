import { apiClient } from "./apiClient";
import { API_BASE_URL } from "./apiConfig";

const EVIDENCE_API_URL = `${API_BASE_URL}/evidences`;
const STUDENT_EVIDENCE_URL = `${API_BASE_URL}/student-evidences`;

export const evidenceApi = {
  // === STUDENT EVIDENCE APIs ===

  // Lay danh sach minh chung cua sinh vien
  getStudentEvidences: async (filters, signal) => {
    const response = await apiClient.get(STUDENT_EVIDENCE_URL, { params: filters, signal });
    return response.data;
  },
  submit: async (activityId, data) => {
    const response = await apiClient.post(EVIDENCE_API_URL, {
      activityId,
      data,
    });
    return response.data;
  },
  getStudentEvidence: async (activityId) => {
    const response = await apiClient.get(
      `${EVIDENCE_API_URL}/activity/${encodeURIComponent(activityId)}`,
    );
    return response.data.data;
  },

  // Lay danh sach hoat dong da dang ky (de chon khi nop minh chung)
  getRegisteredActivities: async (userId) => {
    const params = userId ? { user_id: userId } : {};
    const response = await apiClient.get(`${STUDENT_EVIDENCE_URL}/activities`, { params });
    return response.data.data; // [ { registrationId, activityCode, title, score } ]
  },

  // Nop minh chung (multipart/form-data) - thread-safe voi pg_advisory_xact_lock
  submitEvidence: async ({ registrationId, evidenceId, supplementReviewId, requestKey, files, userId, onUploadProgress }) => {
    const formData = new FormData();
    if (evidenceId) formData.append("supplement_review_id", String(supplementReviewId));
    else formData.append("registration_id", String(registrationId));
    formData.append("request_key", requestKey);
    for (const file of files) formData.append("file", file);
    const params = userId ? { user_id: userId } : {};
    const response = evidenceId
      ? await apiClient.put(`${STUDENT_EVIDENCE_URL}/${evidenceId}`, formData, { onUploadProgress })
      : await apiClient.post(STUDENT_EVIDENCE_URL, formData, { params, onUploadProgress });
    return response.data;
  },

  // Lay chi tiet 1 minh chung cua sinh vien (kem hasFile)
  getStudentEvidenceDetail: async (evidenceId) => {
    const response = await apiClient.get(`${STUDENT_EVIDENCE_URL}/${evidenceId}`);
    return response.data.data;
  },

  // Lay URL de xem anh minh chung
  cancelStudentEvidence: async (evidenceId) => {
    const response = await apiClient.delete(`${STUDENT_EVIDENCE_URL}/${evidenceId}`);
    return response.data;
  },

  getEvidenceImageNames: async (evidenceId, forReview, signal) => {
    const baseUrl = forReview ? EVIDENCE_API_URL : STUDENT_EVIDENCE_URL;
    const response = await apiClient.get(`${baseUrl}/${evidenceId}/file`, { params: { list: 1 }, signal });
    return response.data.data;
  },

  // === MANAGER / ADMIN EVIDENCE APIs ===

  checkReviewAccess: (signal) =>
    apiClient.get(`${EVIDENCE_API_URL}/review-access`, { signal }),

  getEvidenceImage: async (evidenceId, forReview, index, signal) => {
    const baseUrl = forReview ? EVIDENCE_API_URL : STUDENT_EVIDENCE_URL;
    const response = await apiClient.get(`${baseUrl}/${evidenceId}/file`, {
      params: { index },
      responseType: "blob",
      signal,
    });
    return response.data;
  },

  // 1. Lay du lieu cho 4 the thong ke
  getStats: async () => {
    const response = await apiClient.get(`${EVIDENCE_API_URL}/stats`);
    return response.data.data;
  },

  // 2. Lay danh sach minh chung len bang (kem bo loc)
  getEvidences: async (filters) => {
    const response = await apiClient.get(EVIDENCE_API_URL, { params: filters });
    return response.data.data;
  },

  // 3. Lay chi tiet 1 minh chung de mo Modal Popup
  getDetail: async (evidenceId) => {
    const response = await apiClient.get(`${EVIDENCE_API_URL}/detail`, {
      params: { evidence_id: evidenceId },
    });
    return response.data.data;
  },

  // 4. Cap nhat trang thai (Duyet hoac Tu choi)
  updateStatus: async (evidenceId, status, rejectionReason) => {
    const response = await apiClient.put(`${EVIDENCE_API_URL}/status`, {
      evidence_id: evidenceId,
      status: status,
      rejection_reason: rejectionReason,
    });
    return response.data;
  },
};
