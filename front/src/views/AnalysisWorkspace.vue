<template>
  <main class="workspace">
    <header class="app-header">
      <div>
        <h1>简历优化 Agent</h1>
        <p>输入简历和目标岗位 JD，生成匹配度、关键词缺口、优化建议和最终 Markdown 简历。</p>
      </div>
      <nav>
        <el-button text :icon="Edit" @click="goEditor">结构化编辑器</el-button>
        <el-button text :icon="Files" @click="goVersions">版本管理</el-button>
        <el-button text :icon="Clock" @click="goHistory">运行历史</el-button>
      </nav>
    </header>

    <el-alert
      v-if="currentTaskId"
      :title="`当前运行：${currentTaskId}`"
      type="info"
      show-icon
      :closable="false"
    />

    <section class="workspace-shell">
      <aside class="side-panel">
        <el-steps :active="activeStep" direction="vertical" finish-status="success">
          <el-step title="输入信息" description="简历与 JD" />
          <el-step title="分析结果" description="匹配度与缺口" />
          <el-step title="版本工作流" description="采纳、编辑、报告导出" />
        </el-steps>
      </aside>

      <section class="main-panel">
        <div class="input-grid">
          <ResumeInput v-model="request.resumeText" />
          <JDInput v-model="request.jobDescription" />
        </div>

        <section class="controls-panel">
          <div class="field-group">
            <span class="field-label">语言</span>
            <el-radio-group v-model="request.language">
              <el-radio-button value="zh">中文</el-radio-button>
              <el-radio-button value="en">英文</el-radio-button>
            </el-radio-group>
          </div>
          <div class="field-group goals-field">
            <span class="field-label">优化目标</span>
            <el-checkbox-group v-model="request.goals">
              <el-checkbox-button v-for="goal in goalOptions" :key="goal.value" :value="goal.value">
                {{ goal.label }}
              </el-checkbox-button>
            </el-checkbox-group>
          </div>
          <div class="action-row">
            <el-button type="primary" size="large" :icon="MagicStick" :loading="loading" @click="handleSubmit">
              开始分析
            </el-button>
            <el-button size="large" :icon="RefreshRight" :disabled="loading" @click="resetResult">
              清空结果
            </el-button>
          </div>
        </section>

        <section v-if="loading || progressSteps.length" class="progress-card">
          <div class="progress-head">
            <h2>Agent 执行步骤</h2>
            <el-tag v-if="loading" type="primary" effect="plain">运行中</el-tag>
            <el-tag v-else-if="error" type="danger" effect="plain">失败</el-tag>
            <el-tag v-else type="success" effect="plain">已完成</el-tag>
          </div>
          <el-timeline>
            <el-timeline-item
              v-for="(step, index) in progressSteps"
              :key="`${step.step}-${index}`"
              :type="progressType(step.status)"
              :timestamp="step.status || 'running'"
            >
              {{ step.step }}
              <span v-if="step.message">：{{ step.message }}</span>
            </el-timeline-item>
          </el-timeline>
        </section>

        <el-alert v-if="error" :title="error" type="error" show-icon>
          <template #default>
            <div class="error-actions">
              <el-button size="small" :icon="Refresh" @click="handleSubmit">重试</el-button>
              <el-button size="small" :icon="Clock" @click="goHistory">查看历史</el-button>
            </div>
          </template>
        </el-alert>

        <template v-if="result">
          <section class="result-anchor">
            <MatchScoreCard :report="result.matchReport" />
            <KeywordGapList :analysis="result.keywordAnalysis" />
          </section>

          <section class="tool-card result-actions">
            <div class="section-title">
              <h2>下一步</h2>
              <p>把本次分析产物接到版本管理、结构化编辑和分析报告导出。</p>
            </div>
            <div class="action-row">
              <el-button type="primary" :icon="Check" :loading="adopting" @click="adoptResult">
                采纳为新版本
              </el-button>
              <el-button :icon="Files" :disabled="!activeVersionId" @click="openVersionManagement">
                进入版本管理
              </el-button>
              <el-button :icon="Document" :loading="exportingReport" :disabled="!currentTaskId" @click="exportReportPDF">
                导出分析报告 PDF
              </el-button>
            </div>
            <p v-if="activeVersionId" class="workflow-note">
              versionId: {{ activeVersionId }}
              <span v-if="activeJobDescriptionId"> / jobDescriptionId: {{ activeJobDescriptionId }}</span>
            </p>
          </section>

          <div class="analysis-grid">
            <SuggestionPanel title="优势分析" :items="result.advantages" />
            <SuggestionPanel title="问题分析" :items="result.problems" />
            <SuggestionPanel title="优先优化建议" :items="result.prioritySuggestions" />
          </div>

          <SuggestionPanel
            title="分模块优化建议"
            subtitle="覆盖个人总结、工作经历、项目经历、技能与教育背景。"
            :section-suggestions="result.optimizedResume.sectionSuggestions"
          />

          <ResumeDiff :items="result.optimizedResume.beforeAfter" />

          <section class="regenerate-row">
            <el-button :icon="Refresh" :loading="loading" @click="handleSubmit">重新生成</el-button>
          </section>

          <MarkdownPreview :markdown="result.optimizedResume.markdown" />
        </template>
      </section>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useRoute, useRouter } from 'vue-router';
import { ElMessage } from 'element-plus';
import {
  Check,
  Clock,
  Document,
  Edit,
  Files,
  MagicStick,
  Refresh,
  RefreshRight,
} from '@element-plus/icons-vue';
import { downloadAnalysisReport } from '@/api/analysis';
import { adoptAnalysisResult } from '@/api/resumes';
import JDInput from '@/components/JDInput.vue';
import KeywordGapList from '@/components/KeywordGapList.vue';
import MarkdownPreview from '@/components/MarkdownPreview.vue';
import MatchScoreCard from '@/components/MatchScoreCard.vue';
import ResumeDiff from '@/components/ResumeDiff.vue';
import ResumeInput from '@/components/ResumeInput.vue';
import SuggestionPanel from '@/components/SuggestionPanel.vue';
import { useAnalysisStore } from '@/stores/analysis';
import type { AnalysisProgressEvent, OptimizationGoal } from '@/types/analysis';
import { workflowQuery } from '@/utils/workflowRoute';

const store = useAnalysisStore();
const { currentTaskId, request, result, loading, error, progressSteps } = storeToRefs(store);
const route = useRoute();
const router = useRouter();
const adopting = ref(false);
const exportingReport = ref(false);
const adoptedResumeId = ref('');
const adoptedVersionId = ref('');
const adoptedJobDescriptionId = ref('');

const goalOptions: Array<{ label: string; value: OptimizationGoal }> = [
  { label: '提升岗位匹配度', value: 'match' },
  { label: '优化表达专业度', value: 'professional' },
  { label: '强化量化成果', value: 'quantify' },
];

const activeStep = computed(() => {
  if (activeVersionId.value) return 3;
  if (result.value) return 2;
  return 1;
});
const activeVersionId = computed(() => adoptedVersionId.value || result.value?.generatedVersionIds?.[0] || '');
const activeResumeId = computed(() => adoptedResumeId.value || result.value?.resumeId || '');
const activeJobDescriptionId = computed(() => adoptedJobDescriptionId.value || '');

onMounted(() => {
  const taskId = route.params.taskId;
  if (typeof taskId === 'string') void restoreRun(taskId);
});

watch(
  () => route.params.taskId,
  (taskId) => {
    if (typeof taskId !== 'string') return;
    if (loading.value && currentTaskId.value === taskId) return;
    void restoreRun(taskId);
  },
);

async function handleSubmit() {
  if (!request.value.resumeText.trim()) {
    ElMessage.warning('请先输入原始简历文本');
    return;
  }
  if (!request.value.jobDescription.trim()) {
    ElMessage.warning('请先输入目标岗位 JD');
    return;
  }
  if (!request.value.goals.length) {
    ElMessage.warning('请至少选择一个优化目标');
    return;
  }

  adoptedResumeId.value = '';
  adoptedVersionId.value = '';
  adoptedJobDescriptionId.value = '';

  try {
    await store.submit({
      onTaskCreated: (taskId) => {
        void router.replace(`/workbench/runs/${taskId}`);
      },
    });
    ElMessage.success('分析完成');
  } catch {
    ElMessage.error(store.error || '分析失败，请稍后重试');
  }
}

async function restoreRun(taskId: string) {
  try {
    await store.restore(taskId);
  } catch {
    ElMessage.error(store.error || '恢复任务失败');
  }
}

function resetResult() {
  store.resetResult();
  adoptedResumeId.value = '';
  adoptedVersionId.value = '';
  adoptedJobDescriptionId.value = '';
  if (route.name === 'agent-run') void router.replace('/');
}

async function adoptResult() {
  if (!currentTaskId.value) {
    ElMessage.warning('当前没有可采纳的任务');
    return;
  }
  if (!isUuid(currentTaskId.value)) {
    ElMessage.warning('当前结果来自本地 Mock 或无效任务，请重新运行真实后端分析后再采纳');
    return;
  }
  adopting.value = true;
  try {
    const response = await adoptAnalysisResult(currentTaskId.value, {
      versionName: 'JD 优化版本',
    });
    adoptedResumeId.value = response.resumeId;
    adoptedVersionId.value = response.versionId;
    adoptedJobDescriptionId.value = response.jobDescriptionId || '';
    if (result.value) {
      result.value.generatedVersionIds = [response.versionId, ...(result.value.generatedVersionIds || [])];
      result.value.resumeId = response.resumeId;
    }
    store.markRecentRunStatus(currentTaskId.value, 'completed', result.value?.generatedVersionIds || [response.versionId]);
    ElMessage.success('已采纳为新版本');
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '采纳失败');
  } finally {
    adopting.value = false;
  }
}

function openVersionManagement() {
  void router.push({
    path: '/versions',
    query: workflowQuery({
      taskId: currentTaskId.value,
      resumeId: activeResumeId.value,
      versionId: activeVersionId.value,
      jobDescriptionId: activeJobDescriptionId.value,
    }),
  });
}

function goHistory() {
  void router.push('/history');
}

function goEditor() {
  void router.push({
    path: '/editor',
    query: workflowQuery({
      taskId: currentTaskId.value,
      resumeId: activeResumeId.value,
      versionId: activeVersionId.value,
      jobDescriptionId: activeJobDescriptionId.value,
    }),
  });
}

function goVersions() {
  void router.push(activeVersionId.value ? {
    path: '/versions',
    query: workflowQuery({
      taskId: currentTaskId.value,
      resumeId: activeResumeId.value,
      versionId: activeVersionId.value,
      jobDescriptionId: activeJobDescriptionId.value,
    }),
  } : '/versions');
}

function progressType(status: AnalysisProgressEvent['status']) {
  if (status === 'done') return 'success';
  if (status === 'failed' || status === 'error') return 'danger';
  if (status === 'waiting_user') return 'warning';
  return 'primary';
}

function isUuid(value: string) {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value);
}

async function exportReportPDF() {
  if (!currentTaskId.value) {
    ElMessage.warning('当前没有可导出的分析任务');
    return;
  }
  if (!isUuid(currentTaskId.value)) {
    ElMessage.warning('当前任务 ID 无效，请重新运行真实后端分析后再导出报告');
    return;
  }
  exportingReport.value = true;
  try {
    const blob = await downloadAnalysisReport(currentTaskId.value);
    const url = window.URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `analysis-report-${currentTaskId.value}.pdf`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    window.URL.revokeObjectURL(url);
    ElMessage.success('分析报告 PDF 已导出');
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '导出分析报告失败');
  } finally {
    exportingReport.value = false;
  }
}
</script>
