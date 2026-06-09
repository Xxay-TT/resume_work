<template>
  <section class="tool-card">
    <div class="section-title">
      <h2>{{ title }}</h2>
      <p v-if="subtitle">{{ subtitle }}</p>
    </div>
    <el-collapse v-if="sectionSuggestions?.length" model-value="0">
      <el-collapse-item
        v-for="(item, index) in sectionSuggestions"
        :key="item.section"
        :name="String(index)"
      >
        <template #title>
          <div class="collapse-title">
            <span>{{ item.title }}</span>
            <el-tag :type="priorityType(item.priority)" effect="plain" size="small">
              {{ priorityText(item.priority) }}
            </el-tag>
          </div>
        </template>
        <ul class="plain-list">
          <li v-for="suggestion in item.suggestions" :key="suggestion">{{ suggestion }}</li>
        </ul>
      </el-collapse-item>
    </el-collapse>
    <ul v-else class="plain-list">
      <li v-for="item in items" :key="item">{{ item }}</li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import type { SectionSuggestion } from '@/types/analysis';

defineProps<{
  title: string;
  subtitle?: string;
  items?: string[];
  sectionSuggestions?: SectionSuggestion[];
}>();

function priorityType(priority: SectionSuggestion['priority']) {
  return priority === 'high' ? 'danger' : priority === 'medium' ? 'warning' : 'info';
}

function priorityText(priority: SectionSuggestion['priority']) {
  return priority === 'high' ? '高优先级' : priority === 'medium' ? '中优先级' : '低优先级';
}
</script>
