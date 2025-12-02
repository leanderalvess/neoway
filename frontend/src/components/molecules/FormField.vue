<template>
  <div class="form-field">
    <BaseLabel v-if="label" :for-id="id" :required="required">
      {{ label }}
    </BaseLabel>
    <slot></slot>
    <div v-if="error" class="error-message">{{ error }}</div>
    <div v-if="success" class="success-message">{{ success }}</div>
    <div v-if="hint" class="hint-message">{{ hint }}</div>
  </div>
</template>

<script setup lang="ts">
import BaseLabel from '../atoms/BaseLabel.vue';

interface Props {
  label?: string;
  id?: string;
  error?: string;
  success?: string;
  hint?: string;
  required?: boolean;
}

withDefaults(defineProps<Props>(), {
  label: undefined,
  id: undefined,
  error: undefined,
  success: undefined,
  hint: undefined,
  required: false,
});
</script>

<style scoped>
.form-field {
  margin-bottom: 20px;
}

.error-message {
  color: #f44336;
  font-size: 13px;
  margin-top: 6px;
  display: flex;
  align-items: center;
  gap: 4px;
}

.error-message::before {
  content: '⚠';
}

.success-message {
  color: #4CAF50;
  font-size: 13px;
  margin-top: 6px;
  display: flex;
  align-items: center;
  gap: 4px;
}

.success-message::before {
  content: '✓';
}

.hint-message {
  color: #666;
  font-size: 12px;
  margin-top: 4px;
}
</style>
