import axios from 'axios';
import type { Document, DocumentListResponse, CreateDocumentRequest, UpdateDocumentRequest, StatusResponse } from '../types';

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export const documentApi = {
  async list(params: {
    page?: number;
    page_size?: number;
    blocklisted?: boolean;
    search?: string;
    order_by?: string;
    order_dir?: 'ASC' | 'DESC';
  } = {}): Promise<DocumentListResponse> {
    const response = await api.get<DocumentListResponse>('/documents', { params });
    return response.data;
  },

  async getById(id: number): Promise<Document> {
    const response = await api.get<Document>(`/documents/${id}`);
    return response.data;
  },

  async create(data: CreateDocumentRequest): Promise<Document> {
    const response = await api.post<Document>('/documents', data);
    return response.data;
  },

  async update(id: number, data: UpdateDocumentRequest): Promise<Document> {
    const response = await api.put<Document>(`/documents/${id}`, data);
    return response.data;
  },

  async delete(id: number): Promise<void> {
    await api.delete(`/documents/${id}`);
  },
};

export const statusApi = {
  async get(): Promise<StatusResponse> {
    const response = await api.get<StatusResponse>('/status');
    return response.data;
  },
};

export default api;
