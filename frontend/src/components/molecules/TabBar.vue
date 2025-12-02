<template>
  <div class="tab-bar">
    <div class="tab-bar-container">
      <TabButton
        v-for="tab in tabs"
        :key="tab.id"
        :label="tab.label"
        :icon="tab.icon"
        :is-active="modelValue === tab.id"
        @click="$emit('update:modelValue', tab.id)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import TabButton from '../atoms/TabButton.vue';

export interface Tab {
  id: string;
  label: string;
  icon?: string;
}

interface Props {
  tabs: Tab[];
  modelValue: string;
}

interface Emits {
  (e: 'update:modelValue', value: string): void;
}

defineProps<Props>();
defineEmits<Emits>();
</script>

<style scoped>
.tab-bar {
  background: linear-gradient(135deg, rgba(102, 126, 234, 0.9) 0%, rgba(118, 75, 162, 0.9) 100%);
  backdrop-filter: blur(10px);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  margin: -20px -20px 24px -20px;
  padding: 0 20px;
  position: sticky;
  top: 0;
  z-index: 100;
}

.tab-bar-container {
  max-width: 1200px;
  margin: 0 auto;
  display: flex;
  gap: 4px;
  overflow-x: auto;
  scrollbar-width: thin;
  scrollbar-color: rgba(255, 255, 255, 0.3) transparent;
}

.tab-bar-container::-webkit-scrollbar {
  height: 4px;
}

.tab-bar-container::-webkit-scrollbar-track {
  background: transparent;
}

.tab-bar-container::-webkit-scrollbar-thumb {
  background: rgba(255, 255, 255, 0.3);
  border-radius: 2px;
}

@media (max-width: 768px) {
  .tab-bar {
    margin: -10px -10px 20px -10px;
    padding: 0 10px;
  }
}
</style>
