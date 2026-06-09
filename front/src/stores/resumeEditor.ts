import { defineStore } from 'pinia';
import {
  createResumeVersion,
  duplicateResumeVersion,
  getResume,
  getResumeVersion,
  listResumeVersions,
  setCurrentResumeVersion,
  updateResumeVersion,
} from '@/api/resumes';
import type {
  ProjectExperience,
  ResumeContent,
  ResumeDocument,
  ResumeVersion,
  ResumeVersionPayload,
  WorkExperience,
} from '@/types/resume';
import { cloneResumeContent, resumeContentToMarkdown } from '@/utils/resumeMarkdown';

interface ResumeEditorState {
  resumeId: string;
  document: ResumeDocument | null;
  versions: ResumeVersion[];
  currentVersion: ResumeVersion | null;
  draft: ResumeContent | null;
  loading: boolean;
  saving: boolean;
  error: string;
  dirty: boolean;
}

export const useResumeEditorStore = defineStore('resumeEditor', {
  state: (): ResumeEditorState => ({
    resumeId: '',
    document: null,
    versions: [],
    currentVersion: null,
    draft: null,
    loading: false,
    saving: false,
    error: '',
    dirty: false,
  }),
  getters: {
    markdownPreview(state): string {
      return state.draft ? resumeContentToMarkdown(state.draft) : '';
    },
    currentTarget(state): string {
      const version = state.currentVersion;
      if (!version) return '未选择岗位版本';
      return [version.targetCompany, version.targetRole].filter(Boolean).join(' / ') || '通用岗位版本';
    },
  },
  actions: {
    resetContext() {
      this.resumeId = '';
      this.document = null;
      this.versions = [];
      this.currentVersion = null;
      this.draft = null;
      this.error = '';
      this.dirty = false;
    },

    async bootstrap(resumeId = '', versionId = '') {
      this.loading = true;
      this.error = '';

      try {
        if (!resumeId && !versionId) {
          this.resetContext();
          this.error = '缺少 resumeId 或 versionId，请先从分析结果采纳为版本';
          return;
        }

        if (versionId) {
          await this.loadVersion(versionId);
          resumeId = this.currentVersion?.resumeId || resumeId;
        }

        if (!resumeId) {
          this.resetContext();
          this.error = '无法定位简历文档';
          return;
        }

        this.resumeId = resumeId;
        this.document = await getResume(resumeId);
        this.versions = await listResumeVersions(this.document.id);

        const targetVersionId = versionId || this.document.currentVersionId || this.versions[0]?.id || '';
        if (targetVersionId && targetVersionId !== this.currentVersion?.id) {
          await this.loadVersion(targetVersionId);
        }
      } catch (error) {
        this.resetContext();
        this.error = error instanceof Error ? error.message : '加载简历失败';
      } finally {
        this.loading = false;
      }
    },

    async refreshVersions() {
      if (!this.resumeId) return;
      this.versions = await listResumeVersions(this.resumeId);
    },

    async loadVersion(versionId: string) {
      const version = await getResumeVersion(versionId);
      this.resumeId = version.resumeId;
      this.currentVersion = version;
      this.draft = cloneResumeContent(version.contentJson);
      this.dirty = false;
    },

    markDirty() {
      this.dirty = true;
    },

    setDraft(content: ResumeContent) {
      this.draft = content;
      this.dirty = true;
    },

    createWorkExperience(): WorkExperience {
      return {
        id: createId('exp'),
        company: '',
        title: '',
        startDate: '',
        endDate: '',
        location: '',
        bullets: [''],
      };
    },

    createProjectExperience(): ProjectExperience {
      return {
        id: createId('proj'),
        name: '',
        role: '',
        startDate: '',
        endDate: '',
        techStack: [''],
        bullets: [''],
      };
    },

    async saveCurrentVersion(metadata?: Partial<ResumeVersionPayload>) {
      if (!this.currentVersion || !this.draft) throw new Error('当前没有可保存的版本');
      this.saving = true;

      try {
        const payload: ResumeVersionPayload = {
          versionName: metadata?.versionName || this.currentVersion.versionName,
          targetRole: metadata?.targetRole ?? this.currentVersion.targetRole,
          targetCompany: metadata?.targetCompany ?? this.currentVersion.targetCompany,
          jobDescriptionId: metadata?.jobDescriptionId ?? this.currentVersion.jobDescriptionId,
          matchScore: metadata?.matchScore ?? this.currentVersion.matchScore,
          contentJson: cloneResumeContent(this.draft),
          contentMarkdown: resumeContentToMarkdown(this.draft),
        };
        const updated = await updateResumeVersion(this.currentVersion.id, payload);
        this.currentVersion = {
          ...updated,
          jobDescriptionId: this.currentVersion.jobDescriptionId,
          analysisTaskId: this.currentVersion.analysisTaskId,
        };
        this.draft = cloneResumeContent(updated.contentJson);
        await this.refreshVersions();
        this.dirty = false;
        return updated;
      } finally {
        this.saving = false;
      }
    },

    async saveAsNewVersion(
      payload: Pick<ResumeVersionPayload, 'versionName' | 'targetRole' | 'targetCompany' | 'jobDescriptionId'>,
    ) {
      if (!this.resumeId) throw new Error('缺少 resumeId，无法创建新版本');
      if (!this.draft) throw new Error('当前没有可保存的内容');
      this.saving = true;

      try {
        const created = await createResumeVersion(this.resumeId, {
          ...payload,
          analysisTaskId: this.currentVersion?.analysisTaskId,
          jobDescriptionId: payload.jobDescriptionId ?? this.currentVersion?.jobDescriptionId,
          matchScore: this.currentVersion?.matchScore,
          contentJson: cloneResumeContent(this.draft),
          contentMarkdown: resumeContentToMarkdown(this.draft),
        });
        this.currentVersion = created;
        this.draft = cloneResumeContent(created.contentJson);
        this.document = await setCurrentResumeVersion(created.id);
        await this.refreshVersions();
        this.dirty = false;
        return created;
      } finally {
        this.saving = false;
      }
    },

    async duplicateVersion(versionId: string) {
      const duplicated = await duplicateResumeVersion(versionId);
      await this.refreshVersions();
      return duplicated;
    },

    async setCurrent(versionId: string) {
      this.document = await setCurrentResumeVersion(versionId);
      await this.loadVersion(versionId);
      await this.refreshVersions();
    },
  },
});

function createId(prefix: string): string {
  return `${prefix}-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
}
