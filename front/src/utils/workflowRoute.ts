import type { LocationQuery } from 'vue-router';
import type { ResumeVersion } from '@/types/resume';

export interface WorkflowContext {
  taskId?: string;
  resumeId?: string;
  versionId?: string;
  jobDescriptionId?: string;
}

export function workflowContextFromQuery(query: LocationQuery): WorkflowContext {
  return {
    taskId: stringQuery(query.taskId),
    resumeId: stringQuery(query.resumeId),
    versionId: stringQuery(query.versionId),
    jobDescriptionId: stringQuery(query.jobDescriptionId),
  };
}

export function workflowContextFromVersion(version?: ResumeVersion | null, extra: WorkflowContext = {}): WorkflowContext {
  return {
    ...extra,
    resumeId: extra.resumeId || version?.resumeId,
    versionId: extra.versionId || version?.id,
    jobDescriptionId: extra.jobDescriptionId || version?.jobDescriptionId,
  };
}

export function workflowQuery(context: WorkflowContext): Record<string, string> {
  return Object.fromEntries(
    Object.entries(context).filter((entry): entry is [string, string] => typeof entry[1] === 'string' && entry[1] !== ''),
  );
}

export function runPath(taskId?: string) {
  return taskId ? `/workbench/runs/${taskId}` : '/';
}

function stringQuery(value: unknown): string {
  return typeof value === 'string' ? value : '';
}
