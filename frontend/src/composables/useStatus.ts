import { ref } from 'vue';
import { statusApi } from '../helper/api';
import type { StatusResponse } from '../types';

export function useStatus() {
  const status = ref<StatusResponse | null>(null);
  const loading = ref(false);
  const error = ref<string | null>(null);

  const fetchStatus = async () => {
    try {
      loading.value = true;
      error.value = null;
      status.value = await statusApi.get();
    } catch (err) {
      console.error('Error fetching status:', err);
      error.value = 'Erro ao carregar status do sistema';
    } finally {
      loading.value = false;
    }
  };

  const startAutoRefresh = (intervalMs: number = 30000) => {
    fetchStatus();
    return setInterval(fetchStatus, intervalMs);
  };

  return {
    status,
    loading,
    error,
    fetchStatus,
    startAutoRefresh,
  };
}
