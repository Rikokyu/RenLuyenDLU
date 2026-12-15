import { apiClient } from "./apiClient";
import { API_BASE_URL } from "./apiConfig";

export async function getManagerStudents(filters = {}) {
  const params = {};

  if (filters.search) {
    params.search = filters.search;
  }

  if (filters.classCode) {
    params.class_code = filters.classCode;
  }
  if (filters.faculty) {
    params.faculty = filters.faculty;
  }
  if (filters.majorCode) {
    params.major_code = filters.majorCode;
  }
  if (filters.status) {
    params.status = filters.status;
  }

  const response = await apiClient.get(`${API_BASE_URL}/manager/students`, {
    params,
  });

  return response.data;
}

export async function getManagerClasses() {
  const response = await apiClient.get(`${API_BASE_URL}/manager/classes`);
  return response.data.data;
}

export async function getManagerAccounts() {
  const response = await apiClient.get(`${API_BASE_URL}/manager/accounts`);
  return response.data.data;
}

export async function getManagerRoles() {
  const response = await apiClient.get(`${API_BASE_URL}/manager/roles`);
  return response.data.data;
}

export async function getManagerPermissions() {
  const response = await apiClient.get(`${API_BASE_URL}/manager/permissions`);
  return response.data.data;
}

export async function getRolePermissions() {
  const response = await apiClient.get(`${API_BASE_URL}/manager/role-permissions`);
  return response.data.data;
}

export async function getManagerFaculties() {
  const response = await apiClient.get(`${API_BASE_URL}/manager/faculties`);
  return response.data.data;
}

export async function saveManagerAccount(account) {
  const { id, ...payload } = account;
  const response = id
    ? await apiClient.put(`${API_BASE_URL}/manager/accounts/${id}`, payload)
    : await apiClient.post(`${API_BASE_URL}/manager/accounts`, payload);
  return response.data;
}

export async function deleteManagerAccount(id) {
  await apiClient.delete(`${API_BASE_URL}/manager/accounts/${id}`);
}

export async function resetManagerAccountPassword(id) {
  const response = await apiClient.post(
    `${API_BASE_URL}/manager/accounts/${id}/reset-password`,
  );
  return response.data;
}

export async function saveManagerClass(classData) {
  const { originalCode, ...payload } = classData;
  const response = originalCode
    ? await apiClient.put(
        `${API_BASE_URL}/manager/classes/${encodeURIComponent(originalCode)}`,
        payload,
      )
    : await apiClient.post(`${API_BASE_URL}/manager/classes`, payload);
  return response.data;
}

export async function deleteManagerClass(code) {
  await apiClient.delete(
    `${API_BASE_URL}/manager/classes/${encodeURIComponent(code)}`,
  );
}

export async function saveManagerStudent(student) {
  const { originalStudentId, ...payload } = student;
  const response = originalStudentId
    ? await apiClient.put(
        `${API_BASE_URL}/manager/students/${encodeURIComponent(originalStudentId)}`,
        payload,
      )
    : await apiClient.post(`${API_BASE_URL}/manager/students`, payload);
  return response.data;
}

export async function updateManagerStudentStatus(studentId, status) {
  const response = await apiClient.put(
    `${API_BASE_URL}/manager/students/${encodeURIComponent(studentId)}/status`,
    { status },
  );
  return response.data;
}

export async function deleteManagerStudent(studentId) {
  await apiClient.delete(
    `${API_BASE_URL}/manager/students/${encodeURIComponent(studentId)}`,
  );
}
