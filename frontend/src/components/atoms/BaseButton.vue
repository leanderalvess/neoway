<template>
  <button
    :type="type"
    :disabled="disabled"
    :class="['base-button', `variant-${variant}`, { loading: loading }]"
    @click="$emit('click', $event)"
  >
    <span v-if="loading" class="loader"></span>
    <span v-else><slot></slot></span>
  </button>
</template>

<script setup lang="ts">
interface Props {
  type?: 'button' | 'submit' | 'reset';
  variant?: 'primary' | 'secondary' | 'danger' | 'success';
  disabled?: boolean;
  loading?: boolean;
}

interface Emits {
  (e: 'click', event: MouseEvent): void;
}

withDefaults(defineProps<Props>(), {
  type: 'button',
  variant: 'primary',
  disabled: false,
  loading: false,
});

defineEmits<Emits>();
</script>

<style scoped>
.base-button {
  padding: 12px 24px;
  border: none;
  border-radius: 8px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 100px;
}

.base-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.variant-primary {
  background-color: #4CAF50;
  color: white;
}

.variant-primary:hover:not(:disabled) {
  background-color: #45a049;
  transform: translateY(-2px);
  box-shadow: 0 4px 8px rgba(76, 175, 80, 0.3);
}

.variant-secondary {
  background-color: #607d8b;
  color: white;
}

.variant-secondary:hover:not(:disabled) {
  background-color: #546e7a;
  transform: translateY(-2px);
  box-shadow: 0 4px 8px rgba(96, 125, 139, 0.3);
}

.variant-danger {
  background-color: #f44336;
  color: white;
}

.variant-danger:hover:not(:disabled) {
  background-color: #da190b;
  transform: translateY(-2px);
  box-shadow: 0 4px 8px rgba(244, 67, 54, 0.3);
}

.variant-success {
  background-color: #2196F3;
  color: white;
}

.variant-success:hover:not(:disabled) {
  background-color: #0b7dda;
  transform: translateY(-2px);
  box-shadow: 0 4px 8px rgba(33, 150, 243, 0.3);
}

.base-button.loading {
  pointer-events: none;
}

.loader {
  width: 16px;
  height: 16px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top-color: white;
  border-radius: 50%;
  animation: spin 0.6s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
