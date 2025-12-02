import { ref, computed } from 'vue';
import { documentApi } from '../helper/api';
import type { Document } from '../types';

export interface DocumentFilters {
  search: string;
  blocklisted: string;
  orderBy: string;
  orderDir: 'ASC' | 'DESC';
}

export function useDocuments() {
  const documents = ref<Document[]>([]);
  const loading = ref(false);
  const currentPage = ref(1);
  const pageSize = ref(10);
  const totalDocuments = ref(0);

  const filters = ref<DocumentFilters>({
    search: '',
    blocklisted: '',
    orderBy: 'id',
    orderDir: 'ASC',
  });

  const totalPages = computed(() => Math.ceil(totalDocuments.value / pageSize.value));

  const fetchDocuments = async () => {
    try {
      loading.value = true;

      const params: any = {
        page: currentPage.value,
        page_size: pageSize.value,
        order_by: filters.value.orderBy,
        order_dir: filters.value.orderDir,
      };

      if (filters.value.search) {
        params.search = filters.value.search;
      }

      if (filters.value.blocklisted !== '') {
        params.blocklisted = filters.value.blocklisted === 'true';
      }

      const response = await documentApi.list(params);
      documents.value = response.documents || [];
      totalDocuments.value = response.total;
      console.log(
        '[useDocuments] Documents:', documents.value,
        'Total:', totalDocuments.value
      );
    } catch (error) {
      console.error('Error fetching documents:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  const createDocument = async (number: string) => {
    try {
      loading.value = true;
      await documentApi.create({ number });
      await fetchDocuments();
    } catch (error) {
      console.error('Error creating document:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  const updateDocument = async (id: number, blocklisted: boolean) => {
    try {
      loading.value = true;
      await documentApi.update(id, { blocklisted });
      await fetchDocuments();
    } catch (error) {
      console.error('Error updating document:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  const deleteDocument = async (id: number) => {
    try {
      loading.value = true;
      await documentApi.delete(id);
      await fetchDocuments();
    } catch (error) {
      console.error('Error deleting document:', error);
      throw error;
    } finally {
      loading.value = false;
    }
  };

  const changePage = (page: number) => {
    if (page >= 1 && page <= totalPages.value) {
      currentPage.value = page;
      fetchDocuments();
    }
  };

  const sortBy = (column: string) => {
    if (filters.value.orderBy === column) {
      filters.value.orderDir = filters.value.orderDir === 'ASC' ? 'DESC' : 'ASC';
    } else {
      filters.value.orderBy = column;
      filters.value.orderDir = 'ASC';
    }
    fetchDocuments();
  };

  const resetToFirstPage = () => {
    currentPage.value = 1;
  };

  return {
    documents,
    loading,
    currentPage,
    totalPages,
    filters,
    fetchDocuments,
    createDocument,
    updateDocument,
    deleteDocument,
    changePage,
    sortBy,
    resetToFirstPage,
    totalDocuments
  };
}
