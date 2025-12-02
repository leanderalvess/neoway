<template>
  <span :class="['base-badge', `variant-${variant}`]">
    <slot></slot>
  </span>
</template>

<script setup lang="ts">
interface Props {
  variant?: 'success' | 'danger' | 'warning' | 'info';
}

withDefaults(defineProps<Props>(), {
  variant: 'info',
});
</script>

<style scoped>
.base-badge {
  display: inline-block;
  padding: 6px 12px;
  border-radius: 20px;
  font-size: 12px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.variant-success {
  background-color: #e8f5e9;
  color: #2e7d32;
}

.variant-danger {
  background-color: #ffebee;
  color: #c62828;
}

.variant-warning {
  background-color: #fff3e0;
  color: #e65100;
}

.variant-info {
  background-color: #e3f2fd;
  color: #1565c0;
}
</style>
