export type AnalysisLanguage = 'zh' | 'en';

export type OptimizationGoal =
  | 'match'
  | 'professional'
  | 'quantify';

export interface ResumeAnalysisRequest {
  resumeText: string;
  jobDescription: string;
  language: AnalysisLanguage;
  goals: OptimizationGoal[];
  resumeId?: string;
  baseVersionId?: string;
  targetJdIds?: string[];
}

export interface MatchReport {
  score: number;
  level: 'low' | 'medium' | 'high' | 'excellent';
  summary: string;
  strengths: string[];
  risks: string[];
}

export interface KeywordAnalysis {
  jobKeywords: string[];
  coveredKeywords: string[];
  missingKeywords: string[];
}

export interface SectionSuggestion {
  section:
    | 'summary'
    | 'workExperience'
    | 'projectExperience'
    | 'skills'
    | 'education';
  title: string;
  priority: 'high' | 'medium' | 'low';
  suggestions: string[];
  before?: string;
  after?: string;
}

export interface OptimizedResume {
  markdown: string;
  sectionSuggestions: SectionSuggestion[];
  beforeAfter: Array<{
    title: string;
    before: string;
    after: string;
  }>;
}

export interface ResumeAnalysisResult {
  taskId?: string;
  runId?: string;
  runType?: AgentRunType;
  status?: AgentRunStatus;
  resumeId?: string;
  baseVersionId?: string;
  targetJdIds?: string[];
  generatedVersionIds?: string[];
  questions?: AgentQuestion[];
  answers?: QuestionAnswer[];
  matchReport: MatchReport;
  keywordAnalysis: KeywordAnalysis;
  advantages: string[];
  problems: string[];
  prioritySuggestions: string[];
  optimizedResume: OptimizedResume;
  updatedAt: string;
}

export interface AnalysisProgressEvent {
  step: string;
  message?: string;
  status?: 'pending' | 'running' | 'done' | 'failed' | 'waiting_user' | 'error';
  result?: ResumeAnalysisResult;
}

export type AgentRunStatus = 'pending' | 'running' | 'completed' | 'failed';
export type AgentRunType = 'analysis' | 'export' | 'material';

export interface AgentQuestion {
  id: string;
  text: string;
  reason: string;
  status: 'pending' | 'answered' | 'skipped';
  section?: string;
}

export interface QuestionAnswer {
  questionId: string;
  answer: string;
  skipped: boolean;
  createdAt?: string;
}

export interface AgentRun {
  runId: string;
  taskId: string;
  runType: AgentRunType;
  status: AgentRunStatus;
  resumeId?: string;
  baseVersionId?: string;
  targetJdIds: string[];
  generatedVersionIds: string[];
  questions: AgentQuestion[];
  answers: QuestionAnswer[];
  error?: string;
  createdAt: string;
  updatedAt: string;
}
