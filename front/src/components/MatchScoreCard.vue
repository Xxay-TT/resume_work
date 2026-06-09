<template>
  <section class="tool-card score-card">
    <div class="score-main">
      <el-progress
        type="dashboard"
        :percentage="report.score"
        :color="scoreColor"
        :stroke-width="12"
      />
      <div>
        <el-tag :type="scoreTagType" effect="dark">{{ levelText }}</el-tag>
        <h2>岗位匹配度 {{ report.score }}%</h2>
        <p>{{ report.summary }}</p>
      </div>
    </div>
    <div class="score-lists">
      <div>
        <h3>优势信号</h3>
        <ul>
          <li v-for="item in report.strengths" :key="item">{{ item }}</li>
        </ul>
      </div>
      <div>
        <h3>风险信号</h3>
        <ul>
          <li v-for="item in report.risks" :key="item">{{ item }}</li>
        </ul>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import type { MatchReport } from '@/types/analysis';

const props = defineProps<{
  report: MatchReport;
}>();

const scoreColor = computed(() => {
  if (props.report.score >= 85) return '#16a34a';
  if (props.report.score >= 70) return '#2563eb';
  if (props.report.score >= 55) return '#d97706';
  return '#dc2626';
});

const scoreTagType = computed(() => {
  if (props.report.level === 'excellent') return 'success';
  if (props.report.level === 'high') return 'primary';
  if (props.report.level === 'medium') return 'warning';
  return 'danger';
});

const levelText = computed(() => {
  const map = {
    low: '低匹配',
    medium: '中等匹配',
    high: '高匹配',
    excellent: '极高匹配',
  };
  return map[props.report.level];
});
</script>
