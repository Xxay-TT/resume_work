<template>
  <main class="workspace editor-workspace">
    <header class="app-header">
      <div>
        <h1>结构化简历编辑器</h1>
        <p>{{ currentTarget }} / {{ currentVersion?.versionName || '未加载版本' }}</p>
      </div>
      <nav class="top-nav">
        <el-button :icon="DocumentChecked" @click="goAnalysis">返回分析</el-button>
        <el-button :icon="Files" @click="goVersions">版本管理</el-button>
      </nav>
    </header>

    <section v-if="!draft && !loading" class="tool-card empty-workflow">
      <el-empty :description="error || '没有可编辑的简历版本。请先在分析结果页采纳为新版本。'" :image-size="96">
        <el-button type="primary" :icon="DocumentChecked" @click="goAnalysis">返回分析</el-button>
        <el-button :icon="Files" @click="goVersions">查看版本</el-button>
      </el-empty>
    </section>

    <section v-else v-loading="loading" class="editor-layout">
      <aside class="tool-card editor-side">
        <el-descriptions v-if="currentVersion" :column="1" size="small" border>
          <el-descriptions-item label="resumeId">{{ currentVersion.resumeId }}</el-descriptions-item>
          <el-descriptions-item label="versionId">{{ currentVersion.id }}</el-descriptions-item>
          <el-descriptions-item label="jobDescriptionId">{{ currentVersion.jobDescriptionId || '-' }}</el-descriptions-item>
          <el-descriptions-item label="analysisTaskId">{{ currentVersion.analysisTaskId || '-' }}</el-descriptions-item>
        </el-descriptions>
        <el-alert
          v-if="dirty"
          title="有未保存修改"
          type="warning"
          show-icon
          :closable="false"
        />
        <div class="toolbar-actions">
          <el-button type="primary" :icon="Check" :loading="saving" @click="saveCurrent">保存当前版本</el-button>
          <el-button :icon="CirclePlus" :disabled="!draft" @click="newVersionDialogVisible = true">另存为新版本</el-button>
        </div>
      </aside>

      <section class="editor-main">
        <section class="tool-card editor-section">
          <div class="section-title">
            <h2>结构化 JSON</h2>
            <p>编辑当前版本的结构化内容；保存时会同步生成 Markdown。</p>
          </div>
          <el-input
            v-model="jsonText"
            type="textarea"
            :rows="24"
            resize="none"
            spellcheck="false"
            @input="onJsonInput"
          />
          <el-alert v-if="jsonError" :title="jsonError" type="error" show-icon />
        </section>

        <MarkdownPreview :markdown="markdownPreview" />
      </section>
    </section>

    <el-dialog v-model="newVersionDialogVisible" title="另存为新版本" width="520">
      <el-form label-position="top">
        <el-form-item label="版本名称" required>
          <el-input v-model="newVersionForm.versionName" placeholder="例如：JD 优化版本 - 修改版" />
        </el-form-item>
        <el-form-item label="目标岗位">
          <el-input v-model="newVersionForm.targetRole" />
        </el-form-item>
        <el-form-item label="目标公司">
          <el-input v-model="newVersionForm.targetCompany" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="newVersionDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="saveAsNew">保存新版本</el-button>
      </template>
    </el-dialog>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { storeToRefs } from 'pinia';
import { ElMessage } from 'element-plus';
import { Check, CirclePlus, DocumentChecked, Files } from '@element-plus/icons-vue';
import MarkdownPreview from '@/components/MarkdownPreview.vue';
import { useResumeEditorStore } from '@/stores/resumeEditor';
import type { ResumeContent } from '@/types/resume';
import { runPath, workflowContextFromQuery, workflowContextFromVersion, workflowQuery } from '@/utils/workflowRoute';

const route = useRoute();
const router = useRouter();
const store = useResumeEditorStore();
const { currentTarget, currentVersion, dirty, draft, error, loading, markdownPreview, saving } = storeToRefs(store);

const jsonText = ref('');
const jsonError = ref('');
const newVersionDialogVisible = ref(false);
const newVersionForm = reactive({
  versionName: '',
  targetRole: '',
  targetCompany: '',
});

const context = computed(() => workflowContextFromVersion(currentVersion.value, workflowContextFromQuery(route.query)));

onMounted(async () => {
  const query = workflowContextFromQuery(route.query);
  await store.bootstrap(query.resumeId, query.versionId);
  syncJsonText();
});

watch(draft, syncJsonText, { deep: false });

function syncJsonText() {
  jsonText.value = draft.value ? JSON.stringify(draft.value, null, 2) : '';
  jsonError.value = '';
}

function onJsonInput() {
  try {
    const parsed = JSON.parse(jsonText.value) as ResumeContent;
    store.setDraft(parsed);
    jsonError.value = '';
  } catch (error) {
    jsonError.value = error instanceof Error ? error.message : 'JSON 格式错误';
  }
}

async function saveCurrent() {
  if (jsonError.value) {
    ElMessage.warning('请先修复 JSON 格式错误');
    return;
  }
  await store.saveCurrentVersion();
  ElMessage.success('当前版本已保存');
}

async function saveAsNew() {
  if (!newVersionForm.versionName.trim()) {
    ElMessage.warning('请填写版本名称');
    return;
  }
  const created = await store.saveAsNewVersion({
    versionName: newVersionForm.versionName,
    targetRole: newVersionForm.targetRole || currentVersion.value?.targetRole,
    targetCompany: newVersionForm.targetCompany || currentVersion.value?.targetCompany,
    jobDescriptionId: currentVersion.value?.jobDescriptionId,
  });
  newVersionDialogVisible.value = false;
  ElMessage.success('新版本已保存');
  void router.replace({ path: '/editor', query: workflowQuery(workflowContextFromVersion(created, context.value)) });
}

function goAnalysis() {
  void router.push(runPath(context.value.taskId || currentVersion.value?.analysisTaskId));
}

function goVersions() {
  void router.push({ path: '/versions', query: workflowQuery(context.value) });
}

</script>
