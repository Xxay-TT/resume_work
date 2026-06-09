<template>
  <section class="input-panel">
    <div class="panel-header">
      <div>
        <h2>原始简历</h2>
        <p>粘贴当前简历文本，建议保留完整章节结构。</p>
      </div>
      <el-tag type="info" effect="plain">{{ charCount }} 字</el-tag>
    </div>
    <el-input
      :model-value="modelValue"
      type="textarea"
      :rows="18"
      resize="none"
      placeholder="请输入原始简历文本..."
      @update:model-value="$emit('update:modelValue', $event)"
    />
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
  modelValue: string;
}>();

defineEmits<{
  'update:modelValue': [value: string];
}>();

const charCount = computed(() => props.modelValue.trim().length);
</script>
