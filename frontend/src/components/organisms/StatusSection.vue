<template>
  <Card title="Status do Sistema">
    <div v-if="status" class="status-grid">
      <StatusCard title="Status" :value="status.status" />
      <StatusCard title="Uptime" :value="formatDuration(status.uptime)" />
      <StatusCard title="Consultas" :value="status.query_count" />
    </div>
    <div v-else class="loading">Carregando status...</div>
  </Card>
</template>

<script setup lang="ts">
import Card from '../molecules/Card.vue';
import StatusCard from '../molecules/StatusCard.vue';
import type { StatusResponse } from '../../types';

interface Props {
  status: StatusResponse | null;
}

defineProps<Props>();

const formatDuration = (duration: string) => {
  return duration.replace(/(\.\d{2})\d+s/, '$1s');
};

</script>

<style scoped>
.status-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
}

.loading {
  text-align: center;
  padding: 40px;
  color: #666;
}
</style>
