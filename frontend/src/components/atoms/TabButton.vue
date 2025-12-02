<template>
  <button
    :class="['tab-button', { active: isActive }]"
    @click="$emit('click')"
  >
    <span class="tab-icon" v-if="icon">{{ icon }}</span>
    <span class="tab-label">{{ label }}</span>
  </button>
</template>

<script setup lang="ts">
interface Props {
  label: string;
  icon?: string;
  isActive: boolean;
}

interface Emits {
  (e: 'click'): void;
}

defineProps<Props>();
defineEmits<Emits>();
</script>

<style scoped>
.tab-button {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 14px 24px;
  background: rgba(255, 255, 255, 0.1);
  border: none;
  border-bottom: 3px solid transparent;
  color: rgba(255, 255, 255, 0.7);
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
  white-space: nowrap;
}

.tab-button:hover {
  background: rgba(255, 255, 255, 0.15);
  color: rgba(255, 255, 255, 0.9);
}

.tab-button.active {
  background: rgba(255, 255, 255, 0.2);
  border-bottom-color: white;
  color: white;
}

.tab-icon {
  font-size: 18px;
}

.tab-label {
  display: inline-block;
}

@media (max-width: 768px) {
  .tab-button {
    padding: 12px 16px;
    font-size: 14px;
  }

  .tab-label {
    display: none;
  }

  .tab-button.active .tab-label {
    display: inline-block;
  }
}
</style>
