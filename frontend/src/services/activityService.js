import { apiClient } from "./apiClient.js";
import { API_BASE_URL } from "./apiConfig.js";

export function getActivityErrorMessage(error) {
  const message = error.response?.data?.message;
  return typeof message === "string" && message ? message : error.message;
}

function publishActivityChange() {
  window.dispatchEvent(new Event("renluyen-activities-changed"));
}

export async function getActivities({ search = "", includeDrafts = false, includeArchived = false, signal } = {}) {
  const response = await apiClient.get(`${API_BASE_URL}/activities`, {
    params: {
      ...(search.trim() ? { search: search.trim() } : {}),
      ...(includeDrafts ? { include_drafts: true } : {}),
      ...(includeArchived ? { include_archived: true } : {}),
    },
    signal,
  });
  const result = response.data;
  return {
    items: Array.isArray(result?.data) ? result.data : [],
    total: Number(result?.total || 0),
  };
}

export async function getActivity(id, { signal } = {}) {
  const response = await apiClient.get(
    `${API_BASE_URL}/activities/${encodeURIComponent(id)}`,
    { signal },
  );
  return response.data?.data;
}

export async function getActivitySemesters({ signal } = {}) {
  const response = await apiClient.get(`${API_BASE_URL}/activities/semesters`, { signal });
  return Array.isArray(response.data?.data) ? response.data.data : [];
}

export async function uploadActivityImage(id, file) {
  const form = new FormData();
  form.append("image", file);
  const response = await apiClient.post(
    `${API_BASE_URL}/activities/${encodeURIComponent(id)}/image`,
    form,
  );
  return response.data;
}

export async function uploadActivityAttachments(id, files, { periodId, periodIndex } = {}) {
  let params;
  if (periodId != null && Number.isInteger(Number(periodId)) && Number(periodId) > 0) {
    params = { period_id: Number(periodId) };
  } else if (
    periodIndex != null &&
    Number.isInteger(Number(periodIndex)) &&
    Number(periodIndex) >= 0
  ) {
    params = { period_index: Number(periodIndex) };
  } else {
    throw new Error("Không xác định được đợt hoạt động đã lưu để tải tệp lên.");
  }
  const form = new FormData();
  files.forEach((file) => form.append("files", file));
  const response = await apiClient.post(
    `${API_BASE_URL}/activities/${encodeURIComponent(id)}/attachments`,
    form,
    { params },
  );
  return Array.isArray(response.data?.data) ? response.data.data : [];
}

export async function getActivityAttachments(id, { signal } = {}) {
  const response = await apiClient.get(
    `${API_BASE_URL}/activities/${encodeURIComponent(id)}/attachments`,
    { signal },
  );
  return Array.isArray(response.data?.data) ? response.data.data : [];
}

export async function getActivityAttachmentFile(id, attachmentId, { signal } = {}) {
  const response = await apiClient.get(
    `${API_BASE_URL}/activities/${encodeURIComponent(id)}/attachments/${encodeURIComponent(attachmentId)}`,
    { responseType: "blob", signal },
  );
  return response.data;
}

export async function getActivityImage(id, { signal } = {}) {
  const response = await apiClient.get(
    `${API_BASE_URL}/activities/${encodeURIComponent(id)}/image`,
    { responseType: "blob", signal },
  );
  return response.status === 204 ? null : response.data;
}

export async function getActivityThumbnail(id, { signal } = {}) {
  let image;
  try {
    image = await getActivityImage(id, { signal });
  } catch (requestError) {
    if (requestError.response?.status !== 404) throw requestError;
  }
  if (image) return image;

  const attachments = await getActivityAttachments(id, { signal });
  const attachmentImage = attachments.find((attachment) =>
    attachment.contentType?.startsWith("image/"),
  );
  return attachmentImage
    ? getActivityAttachmentFile(id, attachmentImage.id, { signal })
    : null;
}

export async function createActivity(activity) {
  const response = await apiClient.post(`${API_BASE_URL}/activities`, activity);
  publishActivityChange();
  return response.data;
}

export async function updateActivity(id, activity) {
  const response = await apiClient.put(
    `${API_BASE_URL}/activities/${encodeURIComponent(id)}`,
    activity,
  );
  publishActivityChange();
  return response.data;
}

export async function deleteActivity(id) {
  const response = await apiClient.delete(
    `${API_BASE_URL}/activities/${encodeURIComponent(id)}`,
  );
  publishActivityChange();
  return response.data;
}

export async function registerForActivity(id, periodId) {
  const response = await apiClient.post(
    `${API_BASE_URL}/activities/${encodeURIComponent(id)}/registrations`,
    periodId ? { periodId } : {},
  );
  publishActivityChange();
  return response.data;
}

export async function getPendingActivityRegistrations(id, { signal } = {}) {
  const response = await apiClient.get(
    `${API_BASE_URL}/activities/${encodeURIComponent(id)}/registrations`,
    { signal },
  );
  return Array.isArray(response.data?.data) ? response.data.data : [];
}

export async function reviewActivityRegistration(id, registrationId, status) {
  const response = await apiClient.put(
    `${API_BASE_URL}/activities/${encodeURIComponent(id)}/registrations/${encodeURIComponent(registrationId)}`,
    { status },
  );
  publishActivityChange();
  return response.data;
}

export async function getRunningEvidenceActivities() {
  const response = await apiClient.get(`${API_BASE_URL}/activities/evidence-permissions/running`);
  return response.data;
}

export async function getEvidencePermissionCandidates(id) {
  const response = await apiClient.get(`${API_BASE_URL}/activities/${encodeURIComponent(id)}/evidence-permissions`);
  return response.data;
}

export async function updateEvidencePermission(id, payload) {
  const response = await apiClient.put(
    `${API_BASE_URL}/activities/${encodeURIComponent(id)}/evidence-permissions`,
    payload,
  );
  return response.data;
}