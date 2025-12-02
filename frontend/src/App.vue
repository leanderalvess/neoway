<template>
  <div id="app">
    <header>
      <h1>Neoway - Gerenciamento de CPF/CNPJ</h1>
    </header>

    <TabBar v-model="activeTab" :tabs="tabs" />

    <div class="content">
      <TabPanel :is-active="activeTab === 'home'">
        <StatusSection :status="statusData.status.value" />
      </TabPanel>

      <TabPanel :is-active="activeTab === 'add'">
        <DocumentForm @submit="handleCreateDocument" />
      </TabPanel>

      <TabPanel :is-active="activeTab === 'list'">
        <DocumentTable
          ref="documentTableRef"
          @toggle-blocklist="handleToggleBlocklist"
          @delete="handleDeleteConfirm"
        />
      </TabPanel>
    </div>

    <Modal :show="deleteModal.isOpen.value" title="Confirmar Exclusão" @close="deleteModal.close">
      <p>
        Tem certeza que deseja excluir o documento
        <strong>{{ deleteModal.data.value?.number }}</strong>?
      </p>
      <template #footer>
        <BaseButton variant="secondary" @click="deleteModal.close">
          Cancelar
        </BaseButton>
        <BaseButton variant="danger" @click="handleDeleteDocument">
          Excluir
        </BaseButton>
      </template>
    </Modal>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue';
import StatusSection from './components/organisms/StatusSection.vue';
import DocumentForm from './components/organisms/DocumentForm.vue';
import DocumentTable from './components/organisms/DocumentTable.vue';
import Modal from './components/molecules/Modal.vue';
import BaseButton from './components/atoms/BaseButton.vue';
import TabBar from './components/molecules/TabBar.vue';
import TabPanel from './components/molecules/TabPanel.vue';
import { useStatus } from './composables/useStatus';
import { useModal } from './composables/useModal';
import { documentApi } from './helper/api';
import type { Document } from './types';
import type { Tab } from './components/molecules/TabBar.vue';

const statusData = useStatus();
const deleteModal = useModal<Document>();
const documentTableRef = ref<InstanceType<typeof DocumentTable> | null>(null);

// Tab management
const activeTab = ref('home');
const tabs: Tab[] = [
  { id: 'home', label: 'Status', icon: '🏠' },
  { id: 'add', label: 'Adicionar', icon: '➕' },
  { id: 'list', label: 'Documentos', icon: '📋' },
];

let statusInterval: number;

const refreshDocuments = () => {
  if (documentTableRef.value) {
    (documentTableRef.value as any).documentsState.fetchDocuments();
  }
};

const handleCreateDocument = async (number: string) => {
  await documentApi.create({ number });
  statusData.fetchStatus();
  refreshDocuments();
  // Muda para a tab de documentos após criar
  activeTab.value = 'list';
};

const handleToggleBlocklist = async (doc: Document) => {
  await documentApi.update(doc.id, { blocklisted: !doc.blocklisted });
  statusData.fetchStatus();
  refreshDocuments();
};

const handleDeleteConfirm = (doc: Document) => {
  deleteModal.open(doc);
};

const handleDeleteDocument = async () => {
  if (deleteModal.data.value) {
    await documentApi.delete(deleteModal.data.value.id);
    deleteModal.close();
    statusData.fetchStatus();
    refreshDocuments();
  }
};

onMounted(() => {
  statusInterval = statusData.startAutoRefresh(30000);
});

onUnmounted(() => {
  if (statusInterval) {
    clearInterval(statusInterval);
  }
});
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen,
    Ubuntu, Cantarell, 'Helvetica Neue', sans-serif;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  min-height: 100vh;
  padding: 20px;
}

#app {
  max-width: 1200px;
  margin: 0 auto;
}

header {
  text-align: center;
  padding: 40px 20px;
  color: white;
}

header h1 {
  font-size: 36px;
  font-weight: 700;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.2);
}

.content {
  margin-top: 20px;
}

@media (max-width: 768px) {
  body {
    padding: 10px;
  }

  header h1 {
    font-size: 24px;
  }

  .content {
    margin-top: 10px;
  }
}
</style>
