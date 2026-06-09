export interface ResumeDocument {
  id: string;
  userId?: string;
  title: string;
  sourceType?: string;
  originalText?: string;
  currentVersionId?: string;
  currentVersion?: ResumeVersion;
  createdAt: string;
  updatedAt: string;
}

export interface ResumeVersion {
  id: string;
  resumeId: string;
  versionName: string;
  targetRole?: string;
  targetCompany?: string;
  jobDescriptionId?: string;
  analysisTaskId?: string;
  matchScore: number;
  contentJson: ResumeContent;
  contentMarkdown: string;
  createdAt: string;
  updatedAt: string;
}

export interface ResumeContent {
  basic: BasicInfo;
  summary: string;
  skills: SkillGroup[];
  experiences: WorkExperience[];
  projects: ProjectExperience[];
  education: EducationItem[];
  certificates?: CertificateItem[];
}

export interface BasicInfo {
  name: string;
  email?: string;
  phone?: string;
  location?: string;
  website?: string;
  github?: string;
  linkedin?: string;
}

export interface SkillGroup {
  category: string;
  items: string[];
}

export interface WorkExperience {
  id: string;
  company: string;
  title: string;
  startDate: string;
  endDate?: string;
  location?: string;
  bullets: string[];
}

export interface ProjectExperience {
  id: string;
  name: string;
  role?: string;
  startDate?: string;
  endDate?: string;
  techStack: string[];
  bullets: string[];
}

export interface EducationItem {
  id: string;
  school: string;
  degree?: string;
  major?: string;
  startDate?: string;
  endDate?: string;
  bullets?: string[];
}

export interface CertificateItem {
  id: string;
  name: string;
  issuer?: string;
  date?: string;
}

export interface CreateResumePayload {
  userId?: string;
  title: string;
  sourceType?: string;
  originalText?: string;
  contentJson?: ResumeContent;
  versionName?: string;
}

export interface CreateResumeVersionPayload {
  versionName?: string;
  targetRole?: string;
  targetCompany?: string;
  jobDescriptionId?: string;
  analysisTaskId?: string;
  matchScore?: number;
  contentJson: ResumeContent;
  contentMarkdown?: string;
}

export interface UpdateResumeVersionPayload {
  versionName?: string;
  targetRole?: string;
  targetCompany?: string;
  matchScore?: number;
  contentJson: ResumeContent;
  contentMarkdown?: string;
}

export interface AdoptAnalysisPayload {
  resumeTitle?: string;
  versionName?: string;
  targetRole?: string;
  targetCompany?: string;
  userId?: string;
}

export interface AdoptAnalysisResponse {
  resumeId: string;
  versionId: string;
  jobDescriptionId?: string;
}

export type ResumeVersionPayload = CreateResumeVersionPayload;

export interface ResumeModuleDiff {
  key: keyof ResumeContent;
  title: string;
  before: string;
  after: string;
  decision: 'pending' | 'adopted' | 'kept' | 'edited';
}
