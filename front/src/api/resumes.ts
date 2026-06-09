import { resumeMockApi } from '@/api/resumeMock';
import type {
  AdoptAnalysisPayload,
  AdoptAnalysisResponse,
  CreateResumePayload,
  CreateResumeVersionPayload,
  ResumeContent,
  ResumeDocument,
  ResumeVersion,
  UpdateResumeVersionPayload,
} from '@/types/resume';

const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL !== undefined
    ? import.meta.env.VITE_API_BASE_URL
    : import.meta.env.DEV
      ? 'http://localhost:8080'
      : '';
const JSON_HEADERS = { 'Content-Type': 'application/json' };

async function requestJson<T>(path: string, init?: RequestInit): Promise<T> {
  const controller = new AbortController();
  const timeout = window.setTimeout(() => controller.abort(), 2500);

  try {
    const response = await fetch(`${API_BASE_URL}${path}`, {
      ...init,
      signal: controller.signal,
      headers: {
        ...(init?.body ? JSON_HEADERS : {}),
        ...init?.headers,
      },
    });

    if (!response.ok) {
      const message = await response.text();
      throw new Error(`HTTP ${response.status}: ${message || response.statusText}`);
    }

    return response.json() as Promise<T>;
  } finally {
    window.clearTimeout(timeout);
  }
}

async function withMock<T>(request: () => Promise<T>, mock: () => Promise<T>): Promise<T> {
  try {
    return await request();
  } catch (error) {
    if (import.meta.env.VITE_ENABLE_MOCKS === 'true') return mock();
    throw error;
  }
}

export function createResume(payload: CreateResumePayload): Promise<ResumeDocument> {
  return withMock(
    () =>
      requestJson('/api/v1/resumes', {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    () => resumeMockApi.getResume('resume-001'),
  );
}

export function getResume(resumeId: string): Promise<ResumeDocument> {
  return withMock(
    () => requestJson(`/api/v1/resumes/${resumeId}`),
    () => resumeMockApi.getResume(resumeId),
  );
}

export async function listResumeVersions(resumeId: string): Promise<ResumeVersion[]> {
  return withMock(
    async () => {
      const response = await requestJson<{ items?: ResumeVersion[] } | ResumeVersion[]>(
        `/api/v1/resumes/${resumeId}/versions`,
      );
      return Array.isArray(response) ? response : response.items || [];
    },
    () => resumeMockApi.listVersions(resumeId),
  );
}

export function createResumeVersion(resumeId: string, payload: CreateResumeVersionPayload): Promise<ResumeVersion> {
  return withMock(
    () =>
      requestJson(`/api/v1/resumes/${resumeId}/versions`, {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    () =>
      resumeMockApi.createVersion(resumeId, {
        ...payload,
        versionName: payload.versionName || '未命名版本',
        matchScore: payload.matchScore ?? 0,
        contentMarkdown: payload.contentMarkdown || '',
      }),
  );
}

export function getResumeVersion(versionId: string): Promise<ResumeVersion> {
  return withMock(
    () => requestJson(`/api/v1/resume-versions/${versionId}`),
    () => resumeMockApi.getVersion(versionId),
  );
}

export function updateResumeVersion(versionId: string, payload: UpdateResumeVersionPayload): Promise<ResumeVersion> {
  return withMock(
    () =>
      requestJson(`/api/v1/resume-versions/${versionId}`, {
        method: 'PUT',
        body: JSON.stringify(payload),
      }),
    () =>
      resumeMockApi.updateVersion(versionId, {
        ...payload,
        contentMarkdown: payload.contentMarkdown || '',
      }),
  );
}

export function duplicateResumeVersion(versionId: string, versionName?: string): Promise<ResumeVersion> {
  return withMock(
    () =>
      requestJson(`/api/v1/resume-versions/${versionId}/duplicate`, {
        method: 'POST',
        body: JSON.stringify({ versionName }),
      }),
    () => resumeMockApi.duplicateVersion(versionId),
  );
}

export function setCurrentResumeVersion(versionId: string): Promise<ResumeDocument> {
  return withMock(
    () =>
      requestJson(`/api/v1/resume-versions/${versionId}/set-current`, {
        method: 'POST',
      }),
    () => resumeMockApi.setCurrentVersion(versionId),
  );
}

export async function renderResumeMarkdown(content: ResumeContent): Promise<string> {
  return withMock(
    async () => {
      const response = await requestJson<{ contentMarkdown: string }>('/api/v1/resume-versions/render-markdown', {
        method: 'POST',
        body: JSON.stringify(content),
      });
      return response.contentMarkdown;
    },
    async () => '',
  );
}

export function adoptAnalysisResult(
  taskId: string,
  payload: AdoptAnalysisPayload = {},
): Promise<AdoptAnalysisResponse> {
  return withMock(
    () =>
      requestJson(`/api/v1/analysis/${taskId}/adopt`, {
        method: 'POST',
        body: JSON.stringify(payload),
      }),
    async () => {
      const version = await resumeMockApi.duplicateVersion('version-optimized');
      return { resumeId: version.resumeId, versionId: version.id, jobDescriptionId: version.jobDescriptionId };
    },
  );
}
