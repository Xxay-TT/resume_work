<template>
  <section class="tool-card">
    <div class="section-title">
      <h2>关键词覆盖</h2>
      <p>用于判断 JD 要求与简历表达之间的差距。</p>
    </div>
    <div class="keyword-grid">
      <div class="keyword-column">
        <h3>岗位关键词</h3>
        <div class="tag-wrap">
          <el-tag v-for="item in analysis.jobKeywords" :key="item" effect="plain">
            {{ item }}
          </el-tag>
        </div>
      </div>
      <div class="keyword-column">
        <h3>已覆盖关键词</h3>
        <div class="tag-wrap">
          <el-tag v-for="item in analysis.coveredKeywords" :key="item" type="success" effect="plain">
            {{ item }}
          </el-tag>
        </div>
      </div>
      <div class="keyword-column">
        <h3>缺失关键词</h3>
        <div class="tag-wrap">
          <el-tag v-for="item in analysis.missingKeywords" :key="item" type="danger" effect="plain">
            {{ item }}
          </el-tag>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { KeywordAnalysis } from '@/types/analysis';

defineProps<{
  analysis: KeywordAnalysis;
}>();
</script>
