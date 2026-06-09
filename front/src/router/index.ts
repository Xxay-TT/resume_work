import { createRouter, createWebHistory } from 'vue-router';
import AgentRunHistory from '@/views/AgentRunHistory.vue';
import AnalysisWorkspace from '@/views/AnalysisWorkspace.vue';
import ResumeDiff from '@/views/ResumeDiff.vue';
import ResumeEditor from '@/views/ResumeEditor.vue';
import ResumeVersions from '@/views/ResumeVersions.vue';

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'analysis-workspace',
      component: AnalysisWorkspace,
    },
    {
      path: '/workbench/runs/:taskId',
      name: 'agent-run',
      component: AnalysisWorkspace,
    },
    {
      path: '/history',
      name: 'analysis-history',
      component: AgentRunHistory,
    },
    {
      path: '/editor',
      name: 'resume-editor',
      component: ResumeEditor,
    },
    {
      path: '/diff',
      name: 'resume-diff',
      component: ResumeDiff,
    },
    {
      path: '/versions',
      name: 'resume-versions',
      component: ResumeVersions,
    },
  ],
});

export default router;
