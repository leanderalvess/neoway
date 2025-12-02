<template>
  <label :for="forId" class="base-label">
    <slot></slot>
    <span v-if="required" class="required">*</span>
  </label>
</template>

<script setup lang="ts">
interface Props {
  forId?: string;
  required?: boolean;
}

withDefaults(defineProps<Props>(), {
  forId: undefined,
  required: false,
});
</script>

<style scoped>
.base-label {
  display: block;
  font-size: 14px;
  font-weight: 600;
  color: #333;
  margin-bottom: 8px;
}

.required {
  color: #f44336;
  margin-left: 4px;
}
</style>
