import type { ResumeDocument, ResumeVersion } from '@/types/resume';
import { cloneResumeContent, resumeContentToMarkdown } from '@/utils/resumeMarkdown';

const STORAGE_KEY = 'resume-agent-stage2-mock';

const now = new Date().toISOString();

const baseContent = {
  basic: {
    name: '张三',
    email: 'zhangsan@example.com',
    phone: '13800000000',
    location: '上海',
    github: 'github.com/zhangsan',
  },
  summary:
    '前端工程师，熟悉 Vue 3、TypeScript、Vite 与组件化工程实践，具备业务中台、效率工具和跨团队协作经验。',
  skills: [
    { category: '前端框架', items: ['Vue 3', 'TypeScript', 'Pinia', 'Vue Router'] },
    { category: '工程化', items: ['Vite', '组件化', '接口联调', '性能优化'] },
  ],
  experiences: [
    {
      id: 'exp-1',
      company: '某科技公司',
      title: '前端工程师',
      startDate: '2022-07',
      endDate: '至今',
      location: '上海',
      bullets: [
        '负责核心业务页面与公共组件建设，基于 Vue 3 + TypeScript 沉淀 20+ 可复用组件。',
        '参与 Vite 工程化改造，优化本地开发体验和构建链路。',
      ],
    },
  ],
  projects: [
    {
      id: 'proj-1',
      name: '简历优化 Agent 前端',
      role: '前端负责人',
      startDate: '2026-05',
      endDate: '2026-06',
      techStack: ['Vue 3', 'Pinia', 'Element Plus'],
      bullets: [
        '搭建工具型工作台，支持分析结果、关键词缺口和 Markdown 简历展示。',
        '对接任务模式、SSE 流式进度和普通分析接口。',
      ],
    },
  ],
  education: [
    {
      id: 'edu-1',
      school: '某大学',
      degree: '本科',
      major: '计算机科学与技术',
      startDate: '2018-09',
      endDate: '2022-06',
    },
  ],
  certificates: [{ id: 'cert-1', name: '优秀项目奖', issuer: '某科技公司', date: '2025' }],
};

const optimizedContent = cloneResumeContent({
  ...baseContent,
  summary:
    '前端工程师，聚焦 Vue 3、TypeScript、Vite 与组件化工程实践，具备从需求拆解、接口联调到上线验收的完整交付经验，能够面向岗位 JD 强化关键词覆盖和业务结果表达。',
});

interface MockState {
  document: ResumeDocument;
  versions: ResumeVersion[];
}

function createInitialState(): MockState {
  const document: ResumeDocument = {
    id: 'resume-001',
    title: '张三的前端工程师简历',
    currentVersionId: 'version-optimized',
    createdAt: now,
    updatedAt: now,
  };
  const originalMarkdown = resumeContentToMarkdown(baseContent);
  const optimizedMarkdown = resumeContentToMarkdown(optimizedContent);
  return {
    document,
    versions: [
      {
        id: 'version-original',
        resumeId: document.id,
        versionName: '原始版本',
        targetRole: '前端工程师',
        targetCompany: '通用岗位',
        jobDescriptionId: 'jd-general',
        matchScore: 68,
        contentJson: cloneResumeContent(baseContent),
        contentMarkdown: originalMarkdown,
        createdAt: now,
        updatedAt: now,
      },
      {
        id: 'version-optimized',
        resumeId: document.id,
        versionName: 'Vue 前端岗位优化版',
        targetRole: 'Vue 3 前端工程师',
        targetCompany: '目标科技公司',
        jobDescriptionId: 'jd-vue-frontend',
        matchScore: 86,
        contentJson: cloneResumeContent(optimizedContent),
        contentMarkdown: optimizedMarkdown,
        createdAt: now,
        updatedAt: now,
      },
    ],
  };
}

function readState(): MockState {
  const raw = localStorage.getItem(STORAGE_KEY);
  if (!raw) {
    const state = createInitialState();
    writeState(state);
    return state;
  }
  return JSON.parse(raw) as MockState;
}

function writeState(state: MockState) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
}

function uid(prefix: string): string {
  return `${prefix}-${Date.now()}-${Math.random().toString(36).slice(2, 7)}`;
}

export const resumeMockApi = {
  async getResume(resumeId: string): Promise<ResumeDocument> {
    return { ...readState().document, id: resumeId || readState().document.id };
  },

  async listVersions(resumeId: string): Promise<ResumeVersion[]> {
    return readState().versions.filter((item) => item.resumeId === resumeId);
  },

  async getVersion(versionId: string): Promise<ResumeVersion> {
    const version = readState().versions.find((item) => item.id === versionId);
    if (!version) throw new Error('版本不存在');
    return cloneResumeVersion(version);
  },

  async createVersion(resumeId: string, payload: Omit<ResumeVersion, 'id' | 'resumeId' | 'createdAt' | 'updatedAt'>) {
    const state = readState();
    const createdAt = new Date().toISOString();
    const version: ResumeVersion = {
      ...payload,
      id: uid('version'),
      resumeId,
      createdAt,
      updatedAt: createdAt,
    };
    state.versions.unshift(version);
    state.document.currentVersionId = version.id;
    state.document.updatedAt = createdAt;
    writeState(state);
    return cloneResumeVersion(version);
  },

  async updateVersion(versionId: string, payload: Partial<ResumeVersion>) {
    const state = readState();
    const index = state.versions.findIndex((item) => item.id === versionId);
    if (index < 0) throw new Error('版本不存在');
    const updated: ResumeVersion = {
      ...state.versions[index],
      ...payload,
      id: versionId,
      updatedAt: new Date().toISOString(),
    };
    state.versions[index] = updated;
    state.document.updatedAt = updated.updatedAt;
    writeState(state);
    return cloneResumeVersion(updated);
  },

  async duplicateVersion(versionId: string) {
    const state = readState();
    const source = state.versions.find((item) => item.id === versionId);
    if (!source) throw new Error('版本不存在');
    const createdAt = new Date().toISOString();
    const version: ResumeVersion = {
      ...cloneResumeVersion(source),
      id: uid('version'),
      versionName: `${source.versionName} 副本`,
      createdAt,
      updatedAt: createdAt,
    };
    state.versions.unshift(version);
    writeState(state);
    return cloneResumeVersion(version);
  },

  async setCurrentVersion(versionId: string) {
    const state = readState();
    state.document.currentVersionId = versionId;
    state.document.updatedAt = new Date().toISOString();
    writeState(state);
    return { ...state.document };
  },
};

function cloneResumeVersion(version: ResumeVersion): ResumeVersion {
  return JSON.parse(JSON.stringify(version)) as ResumeVersion;
}
