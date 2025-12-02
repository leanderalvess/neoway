<template>
  <div class="status-card">
    <div class="status-item">
      <h3>{{ title }}</h3>
      <p class="value">{{ value }}</p>
      <p v-if="subtitle" class="subtitle">{{ subtitle }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Props {
  title: string;
  value: string | number;
  subtitle?: string;
}

defineProps<Props>();
</script>

<style scoped>
.status-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 12px;
  padding: 20px;
  color: white;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  transition: transform 0.3s ease, box-shadow 0.3s ease;
}

.status-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 12px rgba(0, 0, 0, 0.15);
}

.status-item h3 {
  margin: 0 0 12px 0;
  font-size: 14px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 1px;
  opacity: 0.9;
}

.value {
  margin: 0;
  font-size: 32px;
  font-weight: 700;
  line-height: 1;
}

.subtitle {
  margin: 8px 0 0 0;
  font-size: 12px;
  opacity: 0.8;
}
</style>
