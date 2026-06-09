<template>
  <main class="workspace">
    <header class="app-header">
      <div>
        <h1>运行历史</h1>
        <p>按 taskId 恢复分析任务，查看成功、失败和生成版本。</p>
      </div>
      <nav class="top-nav">
        <el-button :icon="Refresh" :loading="loading" @click="loadRuns">刷新</el-button>
        <el-button :icon="MagicStick" type="primary" @click="router.push('/')">新建分析</el-button>
      </nav>
    </header>

    <section class="tool-card run-history-card">
      <div class="history-filters">
        <el-select v-model="status" clearable placeholder="全部状态" @change="loadRuns">
          <el-option label="pending" value="pending" />
          <el-option label="running" value="running" />
          <el-option label="completed" value="completed" />
          <el-option label="failed" value="failed" />
        </el-select>
        <el-input v-model="resumeId" clearable placeholder="resumeId" @change="loadRuns" />
      </div>

      <el-table v-loading="loading" :data="runs" row-key="taskId" class="run-table">
        <el-table-column label="类型" width="110">
          <template #default="{ row }">
            <el-tag effect="plain">{{ row.runType }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="statusTag(row.status)" effect="plain">{{ row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="taskId" label="taskId" min-width="260" />
        <el-table-column label="关联对象" min-width="220">
          <template #default="{ row }">
            <div class="compact-cell">
              <span v-if="row.resumeId">resume: {{ row.resumeId }}</span>
              <span v-if="row.baseVersionId">base: {{ row.baseVersionId }}</span>
              <span v-if="row.generatedVersionIds?.length">versions: {{ row.generatedVersionIds.join(', ') }}</span>
              <span v-if="!row.resumeId && !row.generatedVersionIds?.length">-</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="时间" width="190">
          <template #default="{ row }">{{ formatDate(row.createdAt) }}</template>
        </el-table-column>
        <el-table-column label="错误" min-width="220">
          <template #default="{ row }">
            <span class="error-text">{{ row.error || '' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button size="small" :icon="View" @click="openRun(row.taskId)">恢复</el-button>
            <el-button
              size="small"
              :icon="Files"
              :disabled="!row.generatedVersionIds?.length"
              @click="openVersion(row)"
            >
              版本
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </section>
  </main>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { Files, MagicStick, Refresh, View } from '@element-plus/icons-vue';
import { listAgentRuns } from '@/api/analysis';
import type { AgentRun, AgentRunStatus } from '@/types/analysis';

const router = useRouter();
const runs = ref<AgentRun[]>([]);
const loading = ref(false);
const status = ref<AgentRunStatus | ''>('');
const resumeId = ref('');

onMounted(() => {
  void loadRuns();
});

async function loadRuns() {
  loading.value = true;
  try {
    runs.value = await listAgentRuns({ status: status.value, type: 'analysis', resumeId: resumeId.value });
  } finally {
    loading.value = false;
  }
}

function openRun(taskId: string) {
  void router.push(`/workbench/runs/${taskId}`);
}

function openVersion(run: AgentRun) {
  const versionId = run.generatedVersionIds[0];
  if (!versionId) return;
  void router.push({ path: '/versions', query: { resumeId: run.resumeId, versionId } });
}

function statusTag(value: AgentRunStatus) {
  if (value === 'completed') return 'success';
  if (value === 'failed') return 'danger';
  if (value === 'running') return 'primary';
  return 'info';
}

function formatDate(value: string) {
  return new Date(value).toLocaleString('zh-CN', { hour12: false });
}
</script>
