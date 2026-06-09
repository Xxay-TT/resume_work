<template>
  <section class="tool-card">
    <div class="section-title">
      <h2>优化前后对比</h2>
      <p>按关键模块查看表达变化。</p>
    </div>
    <div class="diff-stack">
      <article v-for="item in items" :key="item.title" class="diff-item">
        <h3>{{ item.title }}</h3>
        <div class="diff-columns">
          <div>
            <span class="diff-label">优化前</span>
            <p>{{ item.before }}</p>
          </div>
          <div>
            <span class="diff-label diff-label-after">优化后</span>
            <p>{{ item.after }}</p>
          </div>
        </div>
      </article>
    </div>
  </section>
</template>

<script setup lang="ts">
defineProps<{
  items: Array<{
    title: string;
    before: string;
    after: string;
  }>;
}>();
</script>
