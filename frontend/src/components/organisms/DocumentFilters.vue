<template>
  <div class="filters-container">
    <!-- Debug Panel -->
    <div style="background: #fffbcc; padding: 10px; margin-bottom: 10px; font-size: 12px; border: 1px solid #ccc;">
      <strong>Debug Filters:</strong>
      search: "{{ localFilters.search }}" |
      blocklisted: "{{ localFilters.blocklisted }}" |
      orderBy: "{{ localFilters.orderBy }}" |
      orderDir: "{{ localFilters.orderDir }}"
    </div>

    <div class="filters-grid">
      <FormField label="Buscar" id="search">
        <BaseInput id="search" v-model="localFilters.search" type="text" placeholder="Buscar por número"
          @keyup.enter="handleSearch" />
      </FormField>

      <FormField label="Blocklist" id="blocklist-filter">
        <BaseSelect id="blocklist-filter" v-model="localFilters.blocklisted" @change="handleChange">
          <option v-for="option in blocklistOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </BaseSelect>
      </FormField>

      <FormField label="Ordenar por" id="order-by">
        <BaseSelect id="order-by" v-model="localFilters.orderBy" @change="handleChange">
          <option v-for="option in orderByOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </BaseSelect>
      </FormField>

      <FormField label="Direção" id="order-dir">
        <BaseSelect id="order-dir" v-model="localFilters.orderDir" @change="handleChange">
          <option v-for="option in orderDirOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </option>
        </BaseSelect>
      </FormField>

      <div class="filter-actions">
        <BaseButton variant="primary" @click="handleSearch">
          Pesquisar
        </BaseButton>
        <BaseButton variant="secondary" @click="handleClear">
          Limpar Filtros
        </BaseButton>
      </div>
    </div>

  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import FormField from '../molecules/FormField.vue';
import BaseInput from '../atoms/BaseInput.vue';
import BaseSelect from '../atoms/BaseSelect.vue';
import BaseButton from '../atoms/BaseButton.vue';

interface Filters {
  search: string;
  blocklisted: string;
  orderBy: string;
  orderDir: 'ASC' | 'DESC';
}

interface Props {
  filters: Filters;
}

interface Emits {
  (e: 'update:filters', filters: Filters): void;
  (e: 'change'): void;
  (e: 'search'): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const localFilters = ref<Filters>({ ...props.filters });

// Opções dinâmicas para os selects
const blocklistOptions = [
  { value: '', label: 'Todos' },
  { value: 'true', label: 'Apenas Bloqueados' },
  { value: 'false', label: 'Não Bloqueados' },
];

const orderByOptions = [
  { value: 'id', label: 'ID' },
  { value: 'number', label: 'Número' },
  { value: 'blocklisted', label: 'Status' },
  { value: 'created_at', label: 'Data de Criação' },
  { value: 'updated_at', label: 'Última Atualização' },
];

const orderDirOptions = [
  { value: 'ASC', label: 'Crescente' },
  { value: 'DESC', label: 'Decrescente' },
];

watch(
  () => props.filters,
  (newFilters) => {
    localFilters.value = { ...newFilters };
  },
  { deep: true }
);

const handleSearch = () => {
  console.log('[DocumentFilters] handleSearch called with:', localFilters.value);
  emit('update:filters', localFilters.value);
  emit('search');
};

const handleChange = () => {
  console.log('[DocumentFilters] handleChange called with:', localFilters.value);
  emit('update:filters', localFilters.value);
  emit('change');
};

const handleClear = () => {
  const newFilters: Filters = {
    search: '',
    blocklisted: '',
    orderBy: 'id',
    orderDir: 'ASC',
  };
  console.log('[DocumentFilters] Clearing filters to:', newFilters);
  localFilters.value = newFilters;
  emit('update:filters', newFilters);
  emit('search');
};
</script>

<style scoped>
.filters-container {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.filters-grid {
  display: flex;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 16px;
}

.filter-actions {
  display: flex;
  gap: 12px;
  justify-content: flex-start;
  padding-top: 2rem;
  height: 50%;
}

@media (max-width: 768px) {
  .filters-grid {
    grid-template-columns: 1fr;
  }

  .filter-actions {
    flex-direction: column;
  }
}
</style>
