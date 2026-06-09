import { defineStore } from 'pinia';
import { restoreAnalysisTask, runResumeAnalysis } from '@/api/analysis';
import type {
  AgentRun,
  AnalysisLanguage,
  AnalysisProgressEvent,
  OptimizationGoal,
  ResumeAnalysisRequest,
  ResumeAnalysisResult,
} from '@/types/analysis';

const RECENT_RUNS_KEY = 'resume-agent:recent-runs';

interface AnalysisState {
  request: ResumeAnalysisRequest;
  currentTaskId: string;
  result: ResumeAnalysisResult | null;
  loading: boolean;
  error: string;
  progressSteps: AnalysisProgressEvent[];
  recentRuns: AgentRun[];
}

export const useAnalysisStore = defineStore('analysis', {
  state: (): AnalysisState => ({
    request: {
      resumeText: '',
      jobDescription: '',
      language: 'zh',
      goals: ['match'],
    },
    currentTaskId: '',
    result: null,
    loading: false,
    error: '',
    progressSteps: [],
    recentRuns: loadRecentRuns(),
  }),
  getters: {
    latestStep: (state) => state.progressSteps.at(-1)?.step || '',
  },
  actions: {
    setResumeText(value: string) {
      this.request.resumeText = value;
    },
    setJobDescription(value: string) {
      this.request.jobDescription = value;
    },
    setLanguage(value: AnalysisLanguage) {
      this.request.language = value;
    },
    setGoals(value: OptimizationGoal[]) {
      this.request.goals = value;
    },
    resetResult() {
      this.currentTaskId = '';
      this.result = null;
      this.error = '';
      this.progressSteps = [];
    },
    async submit(options: { onTaskCreated?: (taskId: string) => void } = {}) {
      this.loading = true;
      this.error = '';
      this.result = null;
      this.progressSteps = [];

      try {
        const result = await runResumeAnalysis(this.request, {
          onTaskCreated: (run) => {
            this.currentTaskId = run.taskId;
            this.rememberRun({
              runId: run.runId,
              taskId: run.taskId,
              runType: 'analysis',
              status: 'running',
              targetJdIds: [],
              generatedVersionIds: [],
              questions: [],
              answers: [],
              createdAt: new Date().toISOString(),
              updatedAt: new Date().toISOString(),
            });
            options.onTaskCreated?.(run.taskId);
          },
          onProgress: (event) => {
            this.progressSteps.push(event);
          },
        });
        this.currentTaskId = result.taskId || this.currentTaskId;
        this.result = result;
        if (this.currentTaskId) this.markRecentRunStatus(this.currentTaskId, 'completed', result.generatedVersionIds);
      } catch (error) {
        this.error = error instanceof Error ? error.message : '分析失败，请稍后重试';
        if (this.currentTaskId) this.markRecentRunStatus(this.currentTaskId, 'failed');
        throw error;
      } finally {
        this.loading = false;
      }
    },
    async restore(taskId: string) {
      if (!taskId) return;
      this.loading = true;
      this.error = '';
      this.currentTaskId = taskId;
      this.progressSteps = [];

      try {
        const result = await restoreAnalysisTask(taskId, (event) => {
          this.progressSteps.push(event);
        });
        this.result = result;
        this.markRecentRunStatus(taskId, 'completed', result.generatedVersionIds);
      } catch (error) {
        this.error = error instanceof Error ? error.message : '恢复任务失败';
        this.markRecentRunStatus(taskId, 'failed');
        throw error;
      } finally {
        this.loading = false;
      }
    },
    rememberRun(run: AgentRun) {
      const existing = this.recentRuns.filter((item) => item.taskId !== run.taskId);
      this.recentRuns = [run, ...existing].slice(0, 10);
      saveRecentRuns(this.recentRuns);
    },
    markRecentRunStatus(taskId: string, status: AgentRun['status'], generatedVersionIds?: string[]) {
      this.recentRuns = this.recentRuns.map((run) =>
        run.taskId === taskId
          ? {
              ...run,
              status,
              generatedVersionIds: generatedVersionIds || run.generatedVersionIds,
              updatedAt: new Date().toISOString(),
            }
          : run,
      );
      saveRecentRuns(this.recentRuns);
    },
  },
});

function loadRecentRuns(): AgentRun[] {
  try {
    const raw = window.localStorage.getItem(RECENT_RUNS_KEY);
    return raw ? (JSON.parse(raw) as AgentRun[]) : [];
  } catch {
    return [];
  }
}

function saveRecentRuns(runs: AgentRun[]) {
  window.localStorage.setItem(RECENT_RUNS_KEY, JSON.stringify(runs));
}
