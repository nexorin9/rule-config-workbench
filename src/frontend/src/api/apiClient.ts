import axios from 'axios'

const apiClient = axios.create({
  baseURL: '/api/v1',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 请求拦截器
apiClient.interceptors.request.use(
  (config) => {
    const apiKey = import.meta.env.VITE_API_KEY || ''
    if (apiKey) {
      config.headers['X-API-Key'] = apiKey
    }
    return config
  },
  (error) => Promise.reject(error)
)

// 响应拦截器
apiClient.interceptors.response.use(
  (response) => response.data,
  (error) => {
    if (error.response) {
      const { status, data } = error.response
      switch (status) {
        case 401:
          console.error('未授权')
          break
        case 403:
          console.error('禁止访问')
          break
        case 500:
          console.error('服务器错误')
          break
        default:
          console.error(`请求失败: ${data?.message || error.message}`)
      }
    } else {
      console.error('网络错误')
    }
    return Promise.reject(error)
  }
)

export default apiClient

// Types
export interface ConflictDetail {
  id: string;
  type: 'CycleConflict' | 'InclusionConflict' | 'OverlapConflict' | 'RedundancyConflict';
  ruleAId: string;
  ruleAName?: string;
  ruleBId: string;
  ruleBName?: string;
  severity: 'high' | 'medium' | 'low';
  description: string;
  conflictNodes?: string[];
  rulePath?: string[];
  suggestion?: string;
}

export interface ConflictReportData {
  conflicts: ConflictDetail[];
  summary: {
    total: number;
    cycleCount: number;
    inclusionCount: number;
    overlapCount: number;
    redundancyCount: number;
    affectedRules: string[];
  };
}

// Rules API
export interface RulesListResponse {
  rules: Array<{
    id: string;
    name: string;
    version: string;
    nodes: unknown[];
    edges: unknown[];
    created_at: string;
    updated_at: string;
    created_by?: string;
    node_count?: number;
    edge_count?: number;
  }>;
  total: number;
}

export const rulesApi = {
  createRule: (rule: unknown) => apiClient.post('/rules', rule) as Promise<unknown>,
  getRules: (params?: { page?: number; pageSize?: number; search?: string; type?: string; version?: string; conflictStatus?: string }) =>
    apiClient.get('/rules', { params }) as unknown as Promise<RulesListResponse>,
  getRule: (id: string) => apiClient.get(`/rules/${id}`) as Promise<unknown>,
  updateRule: (id: string, rule: unknown) => apiClient.put(`/rules/${id}`, rule) as Promise<unknown>,
  deleteRule: (id: string) => apiClient.delete(`/rules/${id}`) as Promise<unknown>,
  getConflicts: () => apiClient.get('/rules/conflicts') as Promise<ConflictReportData>,
  explainRule: (params: unknown) => apiClient.post('/rules/explain', params) as Promise<unknown>,
  importRules: (file: unknown) => apiClient.post('/rules/import', file) as Promise<unknown>,
  exportRules: () => apiClient.get('/rules/export') as Promise<unknown>,
}

// Health API
export const healthApi = {
  checkHealth: () => apiClient.get('/health'),
  checkReady: () => apiClient.get('/ready'),
}

// Audit logs API
export const auditApi = {
  getAuditLogs: (params?: { page?: number; page_size?: number; action?: string; operator?: string; date_from?: string; date_to?: string }) =>
    apiClient.get('/audit-logs', { params }) as Promise<{ items: unknown[]; total_pages: number }>,
  exportAuditLogs: async (params?: { action?: string; operator?: string; date_from?: string; date_to?: string }) => {
    const response = await apiClient.get('/audit-logs/export', { params, responseType: 'blob' });
    return response as unknown as Blob;
  },
}

// Versions API
export const versionApi = {
  getVersions: (ruleId: string) =>
    apiClient.get(`/rules/${ruleId}/versions`) as Promise<unknown[]>,
  rollbackVersion: (ruleId: string, versionId: string) =>
    apiClient.post(`/rules/${ruleId}/versions/${versionId}/rollback`) as Promise<unknown>,
}

// Re-export for convenience
export const getVersions = (ruleId: string) => versionApi.getVersions(ruleId);
export const rollbackVersion = (ruleId: string, versionId: string) => versionApi.rollbackVersion(ruleId, versionId);
export const getAuditLogs = (params?: Parameters<typeof auditApi.getAuditLogs>[0]) => auditApi.getAuditLogs(params);
export const exportAuditLogs = (params?: Parameters<typeof auditApi.exportAuditLogs>[0]) => auditApi.exportAuditLogs(params);
export const getRule = (id: string, versionNum?: number) => {
  const params = versionNum ? { version: versionNum } : {};
  return apiClient.get(`/rules/${id}`, { params }) as Promise<unknown>;
};

// Explain API
export interface ExplainRequest {
  drug_code?: string;
  diagnosis_code?: string;
  patient_age?: number;
  patient_gender?: string;
  province_code?: string;
}

export interface ExplainResponse {
  readable_text: string;
  matched_rule_id: string;
  matched_rule_name?: string;
  rule_path: Array<{
    node_id: string;
    node_label: string;
    node_type: string;
    conditions_met: boolean;
  }>;
  confidence_score: number;
  blocked_reason: string;
  alternatives?: string[];
}

export const explainApi = {
  explainRule: (params: ExplainRequest) =>
    apiClient.post('/rules/explain', params) as Promise<ExplainResponse>,
};