<template>
  <select
    :value="modelValue"
    :disabled="disabled"
    :class="['base-select', { 'has-error': hasError }]"
    @change="handleChange"
  >
    <slot></slot>
  </select>
</template>

<script setup lang="ts">
interface Props {
  modelValue: string | number | boolean;
  disabled?: boolean;
  hasError?: boolean;
}

interface Emits {
  (e: 'update:modelValue', value: string): void;
  (e: 'change', value: string): void;
}

withDefaults(defineProps<Props>(), {
  disabled: false,
  hasError: false,
});

const emit = defineEmits<Emits>();

const handleChange = (event: Event) => {
  const target = event.target as HTMLSelectElement;
  emit('update:modelValue', target.value);
  emit('change', target.value);
};
</script>

<style scoped>
.base-select {
  width: 100%;
  padding: 12px;
  border: 2px solid #ddd;
  border-radius: 8px;
  font-size: 14px;
  transition: all 0.3s ease;
  background-color: white;
  cursor: pointer;
}

.base-select:focus {
  outline: none;
  border-color: #4CAF50;
  box-shadow: 0 0 0 3px rgba(76, 175, 80, 0.1);
}

.base-select:disabled {
  background-color: #f5f5f5;
  cursor: not-allowed;
  opacity: 0.6;
}

.base-select.has-error {
  border-color: #f44336;
}

.base-select.has-error:focus {
  box-shadow: 0 0 0 3px rgba(244, 67, 54, 0.1);
}
</style>
