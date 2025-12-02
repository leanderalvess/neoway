export interface Document {
  id: number;
  number: string;
  blocklisted: boolean;
  created_at: string;
  updated_at: string;
}

export interface DocumentListResponse {
  documents: Document[];
  total: number;
  page: number;
  page_size: number;
}

export interface CreateDocumentRequest {
  number: string;
}

export interface UpdateDocumentRequest {
  blocklisted: boolean;
}

export interface StatusResponse {
  status: string;
  uptime: string;
  uptime_seconds: number;
  query_count: number;
  timestamp: string;
}
