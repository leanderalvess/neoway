<template>
  <div v-show="isActive" class="tab-panel">
    <slot></slot>
  </div>
</template>

<script setup lang="ts">
interface Props {
  isActive: boolean;
}

defineProps<Props>();
</script>

<style scoped>
.tab-panel {
  animation: fadeIn 0.3s ease-in-out;
}

@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
</style>
