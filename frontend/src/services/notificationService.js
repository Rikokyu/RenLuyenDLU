import { apiClient } from "./apiClient";
import { API_BASE_URL } from "./apiConfig";

export async function getNotifications(signal) {
  const response = await apiClient.get(`${API_BASE_URL}/notifications`, { signal });
  return Array.isArray(response.data?.data) ? response.data.data : [];
}

export function markNotificationRead(id) {
  return apiClient.put(`${API_BASE_URL}/notifications/${encodeURIComponent(id)}/read`);
}

export function markAllNotificationsRead() {
  return apiClient.put(`${API_BASE_URL}/notifications/read-all`);
}
