<template>
  <section class="input-panel">
    <div class="panel-header">
      <div>
        <h2>目标岗位 JD</h2>
        <p>粘贴岗位职责、任职要求和加分项。</p>
      </div>
      <el-tag type="info" effect="plain">{{ charCount }} 字</el-tag>
    </div>
    <el-input
      :model-value="modelValue"
      type="textarea"
      :rows="18"
      resize="none"
      placeholder="请输入目标岗位 JD..."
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
