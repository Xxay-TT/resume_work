import type {
  AgentRun,
  AgentRunStatus,
  AnalysisProgressEvent,
  ResumeAnalysisRequest,
  ResumeAnalysisResult,
  SectionSuggestion,
} from '@/types/analysis';

const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL !== undefined
    ? import.meta.env.VITE_API_BASE_URL
    : import.meta.env.DEV
      ? 'http://localhost:8080'
      : '';
const JSON_HEADERS = { 'Content-Type': 'application/json' };

const STREAM_EVENTS = [
  'task_started',
  'jd_parsed',
  'resume_parsed',
  'match_analyzed',
  'keywords_analyzed',
  'sections_optimized',
  'final_resume_generated',
  'task_completed',
  'task_failed',
  'heartbeat',
] as const;

export interface RunAnalysisOptions {
  onProgress?: (event: AnalysisProgressEvent) => void;
  onTaskCreated?: (run: { runId: string; taskId: string }) => void;
}

interface BackendTaskResponse {
  runId?: string;
  taskId: string;
  status?: AgentRunStatus;
  errorMessage?: string;
}

interface BackendResult extends BackendTaskResponse {
  runType?: string;
  resumeId?: string;
  baseVersionId?: string;
  targetJdIds?: string[];
  generatedVersionIds?: string[];
  questions?: ResumeAnalysisResult['questions'];
  answers?: ResumeAnalysisResult['answers'];
  matchReport?: {
    score?: number;
    summary?: string;
    strengths?: string[];
    weaknesses?: string[];
  };
  keywordAnalysis?: {
    jobKeywords?: string[];
    matchedKeywords?: string[];
    missingKeywords?: string[];
  };
  sectionSuggestions?: Array<{
    section?: string;
    problems?: string[];
    suggestions?: string[];
    before?: string;
    after?: string;
  }>;
  optimizedResumeMarkdown?: string;
  createdAt?: string;
  updatedAt?: string;
}

interface StreamPayload {
  event?: string;
  data?: unknown;
  error?: string;
}

async function requestJson<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    ...init,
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
}

export async function startAnalysisTask(payload: ResumeAnalysisRequest): Promise<{ runId: string; taskId: string }> {
  const response = await requestJson<BackendTaskResponse>('/api/v1/analysis/start', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
  return {
    runId: response.runId || response.taskId,
    taskId: response.taskId,
  };
}

export async function runDirect(payload: ResumeAnalysisRequest): Promise<ResumeAnalysisResult> {
  const result = await requestJson<BackendResult>('/api/v1/analysis/run', {
    method: 'POST',
    body: JSON.stringify(payload),
  });
  return normalizeResult(result);
}

export function getAnalysisTask(taskId: string): Promise<BackendResult> {
  return requestJson(`/api/v1/analysis/${taskId}`);
}

export async function downloadAnalysisReport(taskId: string): Promise<Blob> {
  const response = await fetch(`${API_BASE_URL}/api/v1/analysis/${taskId}/report.pdf`);
  if (!response.ok) {
    const message = await response.text();
    throw new Error(`HTTP ${response.status}: ${message || response.statusText}`);
  }
  return response.blob();
}

export async function listAgentRuns(params: {
  status?: AgentRunStatus | '';
  type?: string;
  resumeId?: string;
} = {}): Promise<AgentRun[]> {
  const search = new URLSearchParams();
  if (params.status) search.set('status', params.status);
  if (params.type) search.set('type', params.type);
  if (params.resumeId) search.set('resumeId', params.resumeId);
  const suffix = search.toString() ? `?${search.toString()}` : '';
  const response = await requestJson<{ items?: AgentRun[] }>(`/api/v1/analysis${suffix}`);
  return response.items || [];
}

export async function restoreAnalysisTask(
  taskId: string,
  onProgress?: (event: AnalysisProgressEvent) => void,
): Promise<ResumeAnalysisResult> {
  const task = await getAnalysisTask(taskId);
  if (isCompletedResult(task)) return normalizeResult(task);
  if (task.status === 'failed') throw new Error(task.errorMessage || '分析失败');
  return streamTask(taskId, onProgress);
}

export async function runResumeAnalysis(
  payload: ResumeAnalysisRequest,
  options: RunAnalysisOptions = {},
): Promise<ResumeAnalysisResult> {
  options.onProgress?.({ step: '提交分析任务', status: 'running' });

  try {
    const run = await startAnalysisTask(payload);
    options.onTaskCreated?.(run);
    options.onProgress?.({ step: `任务已创建：${run.taskId}`, status: 'running' });
    return await streamTask(run.taskId, options.onProgress);
  } catch (taskError) {
    try {
      options.onProgress?.({ step: '任务模式不可用，切换为直接分析接口', status: 'running' });
      return await runDirect(payload);
    } catch (directError) {
      throw directError instanceof Error
        ? directError
        : taskError instanceof Error
          ? taskError
          : new Error('分析请求失败');
    }
  }
}

function parseJSON(raw: string): unknown {
  try {
    return JSON.parse(raw);
  } catch {
    return raw;
  }
}

function handleStreamMessage(
  eventName: string,
  raw: string,
  taskId: string,
  onProgress?: (event: AnalysisProgressEvent) => void,
): ResumeAnalysisResult | undefined {
  const parsed = parseJSON(raw) as StreamPayload;
  const actualEvent = parsed.event || eventName;
  const data = parsed.data ?? parsed;

  if (actualEvent === 'heartbeat') return undefined;

  if (actualEvent === 'task_failed') {
    const message = getErrorMessage(data) || parsed.error || '分析失败';
    onProgress?.({ step: message, message, status: 'failed' });
    throw new Error(message);
  }

  if (actualEvent === 'task_completed') {
    const result = normalizeResult({ ...(data as BackendResult), taskId, status: 'completed' });
    onProgress?.({ step: '分析完成', status: 'done', result });
    return result;
  }

  onProgress?.({
    step: progressLabel(actualEvent),
    status: progressStatus(actualEvent),
  });
  return undefined;
}

function streamTask(taskId: string, onProgress?: (event: AnalysisProgressEvent) => void): Promise<ResumeAnalysisResult> {
  return new Promise((resolve, reject) => {
    const source = new EventSource(`${API_BASE_URL}/api/v1/analysis/${taskId}/stream`);
    let settled = false;

    const settle = (callback: () => void) => {
      if (settled) return;
      settled = true;
      source.close();
      callback();
    };

    const consume = (eventName: string, message: MessageEvent) => {
      try {
        const result = handleStreamMessage(eventName, message.data, taskId, onProgress);
        if (result) settle(() => resolve(result));
      } catch (error) {
        settle(() => reject(error instanceof Error ? error : new Error('SSE 分析失败')));
      }
    };

    source.onmessage = (message) => consume('message', message);
    for (const eventName of STREAM_EVENTS) {
      source.addEventListener(eventName, (message) => consume(eventName, message as MessageEvent));
    }
    source.onerror = () => {
      source.close();
      void pollTaskResult(taskId, onProgress)
        .then((result) => settle(() => resolve(result)))
        .catch((error) => settle(() => reject(error)));
    };
  });
}

async function pollTaskResult(
  taskId: string,
  onProgress?: (event: AnalysisProgressEvent) => void,
): Promise<ResumeAnalysisResult> {
  for (;;) {
    const result = await getAnalysisTask(taskId);
    if (isCompletedResult(result)) return normalizeResult(result);
    if (result.status === 'failed') throw new Error(result.errorMessage || '分析失败');
    onProgress?.({ step: '等待后端完成分析', status: result.status === 'pending' ? 'pending' : 'running' });
    await wait(2_000);
  }
}

function normalizeResult(result: BackendResult): ResumeAnalysisResult {
  const sectionSuggestions = (result.sectionSuggestions || []).map(normalizeSectionSuggestion);
  const beforeAfter = (result.sectionSuggestions || [])
    .filter((item) => item.before || item.after)
    .map((item) => ({
      title: item.section || 'section',
      before: item.before || '',
      after: item.after || '',
    }));

  return {
    taskId: result.taskId,
    runId: result.runId || result.taskId,
    runType: result.runType === 'analysis' ? 'analysis' : undefined,
    status: result.status,
    resumeId: result.resumeId,
    baseVersionId: result.baseVersionId,
    targetJdIds: result.targetJdIds || [],
    generatedVersionIds: result.generatedVersionIds || [],
    questions: result.questions || [],
    answers: result.answers || [],
    matchReport: {
      score: result.matchReport?.score || 0,
      level: scoreLevel(result.matchReport?.score || 0),
      summary: result.matchReport?.summary || '',
      strengths: result.matchReport?.strengths || [],
      risks: result.matchReport?.weaknesses || [],
    },
    keywordAnalysis: {
      jobKeywords: result.keywordAnalysis?.jobKeywords || [],
      coveredKeywords: result.keywordAnalysis?.matchedKeywords || [],
      missingKeywords: result.keywordAnalysis?.missingKeywords || [],
    },
    advantages: result.matchReport?.strengths || [],
    problems: result.matchReport?.weaknesses || [],
    prioritySuggestions: collectPrioritySuggestions(result),
    optimizedResume: {
      markdown: result.optimizedResumeMarkdown || '',
      sectionSuggestions,
      beforeAfter,
    },
    updatedAt: result.updatedAt || new Date().toISOString(),
  };
}

function normalizeSectionSuggestion(item: NonNullable<BackendResult['sectionSuggestions']>[number]): SectionSuggestion {
  return {
    section: normalizeSectionName(item.section),
    title: item.section || '优化建议',
    priority: 'medium',
    suggestions: [...(item.problems || []), ...(item.suggestions || [])],
    before: item.before,
    after: item.after,
  };
}

function normalizeSectionName(section?: string): SectionSuggestion['section'] {
  const value = (section || '').toLowerCase();
  if (value.includes('summary')) return 'summary';
  if (value.includes('work')) return 'workExperience';
  if (value.includes('project')) return 'projectExperience';
  if (value.includes('skill')) return 'skills';
  if (value.includes('education')) return 'education';
  if (value.includes('技能')) return 'skills';
  if (value.includes('项目')) return 'projectExperience';
  if (value.includes('教育')) return 'education';
  if (value.includes('总结') || value.includes('个人')) return 'summary';
  return 'projectExperience';
}

function collectPrioritySuggestions(result: BackendResult): string[] {
  const suggestions = (result.sectionSuggestions || []).flatMap((item) => item.suggestions || []);
  return suggestions.length ? suggestions.slice(0, 8) : result.matchReport?.weaknesses || [];
}

function scoreLevel(score: number): ResumeAnalysisResult['matchReport']['level'] {
  if (score >= 90) return 'excellent';
  if (score >= 75) return 'high';
  if (score >= 55) return 'medium';
  return 'low';
}

function progressStatus(eventName: string): AnalysisProgressEvent['status'] {
  if (eventName === 'task_failed') return 'failed';
  if (eventName === 'task_completed') return 'done';
  return 'running';
}

function progressLabel(eventName: string): string {
  const labels: Record<string, string> = {
    task_started: '任务开始执行',
    jd_parsed: '已解析目标岗位 JD',
    resume_parsed: '已解析原始简历',
    match_analyzed: '已完成岗位匹配度分析',
    keywords_analyzed: '已完成关键词缺口分析',
    sections_optimized: '已生成分段优化建议',
    final_resume_generated: '已生成最终 Markdown 简历',
  };
  return labels[eventName] || 'Agent 正在处理';
}

function getErrorMessage(data: unknown): string {
  if (typeof data === 'string') return data;
  if (data && typeof data === 'object' && 'error' in data) {
    return String((data as { error?: unknown }).error || '');
  }
  return '';
}

function isCompletedResult(result: BackendResult): boolean {
  return result.status === 'completed' || Boolean(result.matchReport || result.optimizedResumeMarkdown);
}

function wait(ms: number): Promise<void> {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}
