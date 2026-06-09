<template>
  <main class="workspace">
    <header class="app-header">
      <div>
        <h1>版本对比</h1>
        <p>在同一份简历下对比两个版本的 Markdown 内容。</p>
      </div>
      <nav class="top-nav">
        <el-button :icon="DocumentChecked" @click="goAnalysis">返回分析</el-button>
        <el-button :icon="Edit" @click="goEditor">编辑器</el-button>
        <el-button :icon="Files" @click="goVersions">版本管理</el-button>
      </nav>
    </header>

    <section v-if="!document && !loading" class="tool-card empty-workflow">
      <el-empty :description="error || '没有可对比的版本。请先从分析结果采纳为新版本。'" :image-size="96">
        <el-button type="primary" :icon="DocumentChecked" @click="goAnalysis">返回分析</el-button>
      </el-empty>
    </section>

    <section v-else v-loading="loading" class="main-panel diff-page">
      <section class="tool-card diff-selector">
        <el-form label-position="top">
          <div class="form-grid">
            <el-form-item label="版本 A">
              <el-select v-model="beforeVersionId" placeholder="选择版本 A">
                <el-option v-for="item in versions" :key="item.id" :label="item.versionName" :value="item.id" />
              </el-select>
            </el-form-item>
            <el-form-item label="版本 B">
              <el-select v-model="afterVersionId" placeholder="选择版本 B">
                <el-option v-for="item in versions" :key="item.id" :label="item.versionName" :value="item.id" />
              </el-select>
            </el-form-item>
          </div>
        </el-form>
      </section>

      <section class="tool-card module-diff-card">
        <div class="module-diff-columns">
          <div>
            <span class="diff-label">版本 A</span>
            <pre>{{ beforeMarkdown || '无内容' }}</pre>
          </div>
          <div>
            <span class="diff-label diff-label-after">版本 B</span>
            <pre>{{ afterMarkdown || '无内容' }}</pre>
          </div>
        </div>
      </section>
    </section>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { storeToRefs } from 'pinia';
import { DocumentChecked, Edit, Files } from '@element-plus/icons-vue';
import { useResumeEditorStore } from '@/stores/resumeEditor';
import { runPath, workflowContextFromQuery, workflowContextFromVersion, workflowQuery } from '@/utils/workflowRoute';

const route = useRoute();
const router = useRouter();
const store = useResumeEditorStore();
const { currentVersion, document, error, loading, versions } = storeToRefs(store);
const beforeVersionId = ref('');
const afterVersionId = ref('');
const context = computed(() => workflowContextFromVersion(currentVersion.value, workflowContextFromQuery(route.query)));
const beforeMarkdown = computed(() => versions.value.find((item) => item.id === beforeVersionId.value)?.contentMarkdown || '');
const afterMarkdown = computed(() => versions.value.find((item) => item.id === afterVersionId.value)?.contentMarkdown || '');

onMounted(async () => {
  const query = workflowContextFromQuery(route.query);
  await store.bootstrap(query.resumeId, query.versionId);
  afterVersionId.value = query.versionId || currentVersion.value?.id || versions.value[0]?.id || '';
  beforeVersionId.value = versions.value.find((item) => item.id !== afterVersionId.value)?.id || afterVersionId.value;
});

function goAnalysis() {
  void router.push(runPath(context.value.taskId || currentVersion.value?.analysisTaskId));
}

function goEditor() {
  void router.push({ path: '/editor', query: workflowQuery(context.value) });
}

function goVersions() {
  void router.push({ path: '/versions', query: workflowQuery(context.value) });
}
</script>
