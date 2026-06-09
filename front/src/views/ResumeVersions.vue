<template>
  <main class="workspace">
    <header class="app-header">
      <div>
        <h1>版本管理</h1>
        <p>{{ document?.title || '未加载简历' }} / 当前版本：{{ currentVersion?.versionName || '-' }}</p>
      </div>
      <nav class="top-nav">
        <el-button :icon="DocumentChecked" @click="goAnalysis">返回分析</el-button>
        <el-button :icon="Edit" @click="goEditor">编辑器</el-button>
      </nav>
    </header>

    <section v-if="!document && !loading" class="tool-card empty-workflow">
      <el-empty :description="error || '没有可管理的版本。请先从分析结果采纳为新版本。'" :image-size="96">
        <el-button type="primary" :icon="DocumentChecked" @click="goAnalysis">返回分析</el-button>
      </el-empty>
    </section>

    <section v-else v-loading="loading" class="tool-card">
      <div class="section-title version-title">
        <div>
          <h2>{{ document?.title }}</h2>
          <p>resumeId: {{ document?.id }}</p>
        </div>
        <el-tag type="info" effect="plain">{{ versions.length }} 个版本</el-tag>
      </div>

      <el-table :data="versions" row-key="id" class="version-table">
        <el-table-column label="版本名称" min-width="190">
          <template #default="{ row }">
            <div class="version-name">
              <strong>{{ row.versionName }}</strong>
              <el-tag v-if="row.id === document?.currentVersionId" size="small" type="success">当前</el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="targetRole" label="目标岗位" min-width="150" />
        <el-table-column prop="targetCompany" label="目标公司" min-width="150" />
        <el-table-column prop="jobDescriptionId" label="JD" min-width="220" />
        <el-table-column label="匹配度" width="120">
          <template #default="{ row }">
            <span>{{ row.matchScore ?? '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" min-width="170">
          <template #default="{ row }">{{ formatDate(row.createdAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="260" fixed="right">
          <template #default="{ row }">
            <el-button size="small" :icon="Edit" @click="openEditor(row.id)">编辑</el-button>
            <el-button size="small" :icon="CopyDocument" @click="copyVersion(row.id)">复制</el-button>
            <el-button size="small" type="primary" :icon="Check" @click="setCurrent(row.id)">设为当前</el-button>
          </template>
        </el-table-column>
      </el-table>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { storeToRefs } from 'pinia';
import { ElMessage } from 'element-plus';
import { Check, CopyDocument, DocumentChecked, Edit } from '@element-plus/icons-vue';
import { useResumeEditorStore } from '@/stores/resumeEditor';
import { runPath, workflowContextFromQuery, workflowContextFromVersion, workflowQuery } from '@/utils/workflowRoute';

const route = useRoute();
const router = useRouter();
const store = useResumeEditorStore();
const { currentVersion, document, error, loading, versions } = storeToRefs(store);

const context = computed(() => workflowContextFromVersion(currentVersion.value, workflowContextFromQuery(route.query)));

onMounted(async () => {
  const query = workflowContextFromQuery(route.query);
  await store.bootstrap(query.resumeId, query.versionId);
});

async function openEditor(versionId: string) {
  await store.loadVersion(versionId);
  void router.push({ path: '/editor', query: workflowQuery(context.value) });
}

async function copyVersion(versionId: string) {
  const duplicated = await store.duplicateVersion(versionId);
  ElMessage.success('版本已复制');
  void router.replace({ path: '/versions', query: workflowQuery(workflowContextFromVersion(duplicated, context.value)) });
}

async function setCurrent(versionId: string) {
  await store.setCurrent(versionId);
  ElMessage.success('已设为当前版本');
}

function goAnalysis() {
  void router.push(runPath(context.value.taskId || currentVersion.value?.analysisTaskId));
}

function goEditor() {
  void router.push({ path: '/editor', query: workflowQuery(context.value) });
}

function formatDate(value: string) {
  return new Date(value).toLocaleString('zh-CN', { hour12: false });
}
</script>
