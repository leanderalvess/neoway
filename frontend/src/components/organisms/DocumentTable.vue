<template>
  <Card title="Documentos Cadastrados">
    <DocumentFilters
      :filters="documentsState.filters.value"
      @update:filters="updateFilters"
      @change="documentsState.fetchDocuments"
      @search="handleSearch"
    />

    <div>
      <!-- Debug info -->
      <div style="background: #f0f0f0; padding: 10px; margin-bottom: 10px; font-size: 12px;">
        <strong>Debug:</strong>
        Loading: {{ documentsState.loading.value }} |
        Documents: {{ documentsState.documents.value?.length || 0 }} |
        CurrentPage: {{ documentsState.currentPage.value }} |
        TotalPages: {{ documentsState.totalPages.value }}
      </div>

      <div v-if="documentsState.loading.value && documentsState.documents.value.length === 0" class="loading">
        Carregando...
      </div>

      <div v-else-if="documentsState.documents.value.length === 0" class="empty-state">
        <p>Nenhum documento encontrado</p>
      </div>

      <div v-else class="table-container">
        <table class="document-table">
          <thead>
            <tr>
              <th @click="documentsState.sortBy('id')">ID</th>
              <th @click="documentsState.sortBy('number')">Número</th>
              <th @click="documentsState.sortBy('blocklisted')">Status</th>
              <th @click="documentsState.sortBy('created_at')">Criado em</th>
              <th @click="documentsState.sortBy('updated_at')">Atualizado em</th>
              <th>Ações</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="doc in documentsState.documents.value" :key="doc.id">
              <td>{{ doc.id }}</td>
              <td class="document-number">{{ doc.number }}</td>
              <td>
                <BaseBadge :variant="doc.blocklisted ? 'danger' : 'success'">
                  {{ doc.blocklisted ? 'Bloqueado' : 'Ativo' }}
                </BaseBadge>
              </td>
              <td>{{ formatDate(doc.created_at) }}</td>
              <td>{{ formatDate(doc.updated_at) }}</td>
              <td>
                <div class="actions">
                  <BaseButton
                    v-if="!doc.blocklisted"
                    @click="$emit('toggle-blocklist', doc)"
                    variant="danger"
                    :disabled="documentsState.loading.value"
                  >
                    Bloquear
                  </BaseButton>
                  <BaseButton
                    v-else
                    @click="$emit('toggle-blocklist', doc)"
                    variant="success"
                    :disabled="documentsState.loading.value"
                  >
                    Desbloquear
                  </BaseButton>
                  <BaseButton
                    @click="$emit('delete', doc)"
                    variant="danger"
                    :disabled="documentsState.loading.value"
                  >
                    Excluir
                  </BaseButton>
                </div>
              </td>
            </tr>
          </tbody>
        </table>

        <div class="pagination" v-if="documentsState.totalPages.value > 1">
          <BaseButton
            @click="documentsState.changePage(documentsState.currentPage.value - 1)"
            :disabled="documentsState.currentPage.value === 1 || documentsState.loading.value"
            variant="secondary"
          >
            Anterior
          </BaseButton>
          <span class="page-info">
            Página {{ documentsState.currentPage.value }} de {{ documentsState.totalPages.value }}
          </span>
          <BaseButton
            @click="documentsState.changePage(documentsState.currentPage.value + 1)"
            :disabled="documentsState.currentPage.value === documentsState.totalPages.value || documentsState.loading.value"
            variant="secondary"
          >
            Próxima
          </BaseButton>
        </div>
      </div>
    </div>
  </Card>
</template>

<script setup lang="ts">
import { onMounted, watch } from 'vue';
import Card from '../molecules/Card.vue';
import BaseBadge from '../atoms/BaseBadge.vue';
import BaseButton from '../atoms/BaseButton.vue';
import type { Document } from '../../types';
import DocumentFilters from './DocumentFilters.vue';
import { useDocuments } from '../../composables/useDocuments';

interface Emits {
  (e: 'toggle-blocklist', doc: Document): void;
  (e: 'delete', doc: Document): void;
}

const documentsState = useDocuments();

defineEmits<Emits>();

// Expose documentsState so parent can refresh
defineExpose({
  documentsState,
});

const formatDate = (dateString: string) => {
  const date = new Date(dateString);
  return date.toLocaleString('pt-BR');
};

const updateFilters = (newFilters: typeof documentsState.filters.value) => {
  console.log('[DocumentTable] Updating filters:', newFilters);
  documentsState.filters.value = { ...newFilters };
  console.log('[DocumentTable] Filters after update:', documentsState.filters.value);
};

const handleSearch = () => {
  documentsState.resetToFirstPage();
  documentsState.fetchDocuments();
};

// Watch documents changes for debugging
watch(() => documentsState.documents.value, (newDocs) => {
  console.log('[DocumentTable] Documents changed:', newDocs, 'Length:', newDocs?.length);
}, { deep: true });

watch(() => documentsState.loading.value, (newLoading) => {
  console.log('[DocumentTable] Loading changed:', newLoading);
});

// Fetch documents on mount
onMounted(() => {
  documentsState.fetchDocuments();
});
</script>

<style scoped>
.loading,
.empty-state {
  text-align: center;
  padding: 40px;
  color: #666;
  font-size: 16px;
}

.table-container {
  overflow-x: auto;
}

.document-table {
  width: 100%;
  border-collapse: collapse;
}

.document-table th,
.document-table td {
  padding: 16px;
  text-align: left;
  border-bottom: 1px solid #e0e0e0;
}

.document-table th {
  background-color: #f5f5f5;
  font-weight: 600;
  cursor: pointer;
  user-select: none;
  transition: background-color 0.2s ease;
}

.document-table th:hover {
  background-color: #eeeeee;
}

.document-table tbody tr {
  transition: background-color 0.2s ease;
}

.document-table tbody tr:hover {
  background-color: #fafafa;
}

.document-number {
  font-family: monospace;
  font-weight: 600;
}

.actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 16px;
  margin-top: 24px;
  padding-top: 24px;
  border-top: 1px solid #e0e0e0;
}

.page-info {
  font-weight: 600;
  color: #333;
}

@media (max-width: 768px) {
  .document-table {
    font-size: 14px;
  }

  .document-table th,
  .document-table td {
    padding: 12px 8px;
  }

  .actions {
    flex-direction: column;
  }
}
</style>
