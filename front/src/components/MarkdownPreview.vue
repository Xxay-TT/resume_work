<template>
  <section class="tool-card markdown-card">
    <div class="markdown-toolbar">
      <div class="section-title">
        <h2>最终 Markdown 简历</h2>
        <p>可复制后继续微调或导入文档系统。</p>
      </div>
      <el-button :icon="CopyDocument" type="primary" plain @click="copyMarkdown">复制</el-button>
    </div>
    <pre class="markdown-preview">{{ markdown }}</pre>
  </section>
</template>

<script setup lang="ts">
import { CopyDocument } from '@element-plus/icons-vue';
import { ElMessage } from 'element-plus';

const props = defineProps<{
  markdown: string;
}>();

async function copyMarkdown() {
  await navigator.clipboard.writeText(props.markdown);
  ElMessage.success('已复制最终简历');
}
</script>
