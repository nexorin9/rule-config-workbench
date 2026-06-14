import { describe, it, expect, vi, beforeEach } from 'vitest'

// Mock axios
vi.mock('axios', async () => {
  const actual = await vi.importActual('axios')
  return {
    ...actual as object,
    default: {
      create: vi.fn(() => ({
        interceptors: {
          request: { use: vi.fn(), eject: vi.fn() },
          response: { use: vi.fn(), eject: vi.fn() },
        },
        get: vi.fn(),
        post: vi.fn(),
        put: vi.fn(),
        delete: vi.fn(),
      })),
    },
  }
})

// Import after mocking
import apiClient, { rulesApi, healthApi, auditApi, versionApi, explainApi } from './apiClient'

function mockAxiosGet(data: unknown) {
  const mockGet = vi.fn().mockResolvedValue(data)
  ;(apiClient as unknown as { get: typeof mockGet }).get = mockGet
}

function mockAxiosPost(data: unknown) {
  const mockPost = vi.fn().mockResolvedValue(data)
  ;(apiClient as unknown as { post: typeof mockPost }).post = mockPost
}

function mockAxiosPut(data: unknown) {
  const mockPut = vi.fn().mockResolvedValue(data)
  ;(apiClient as unknown as { put: typeof mockPut }).put = mockPut
}

function mockAxiosDelete() {
  const mockDelete = vi.fn().mockResolvedValue(null)
  ;(apiClient as unknown as { delete: typeof mockDelete }).delete = mockDelete
}

describe('apiClient', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('rulesApi', () => {
    it('getRules sends GET request with params', async () => {
      const mockResp = { rules: [], total: 0 }
      mockAxiosGet(mockResp)
      await rulesApi.getRules({ page: 1, pageSize: 20, search: 'test' })
      expect((apiClient as unknown as { get: ReturnType<typeof vi.fn> }).get).toHaveBeenCalledWith(
        '/rules',
        { params: { page: 1, pageSize: 20, search: 'test' } }
      )
    })

    it('getRule sends GET request with id', async () => {
      const mockResp = { id: 'rule-1', name: 'Test Rule' }
      mockAxiosGet(mockResp)
      await rulesApi.getRule('rule-1')
      expect((apiClient as unknown as { get: ReturnType<typeof vi.fn> }).get).toHaveBeenCalledWith('/rules/rule-1')
    })

    it('createRule sends POST request with rule data', async () => {
      const mockResp = { id: 'rule-new', name: 'New Rule' }
      mockAxiosPost(mockResp)
      const rule = { name: 'New Rule', nodes: [], edges: [] }
      await rulesApi.createRule(rule)
      expect((apiClient as unknown as { post: ReturnType<typeof vi.fn> }).post).toHaveBeenCalledWith('/rules', rule)
    })

    it('updateRule sends PUT request', async () => {
      const mockResp = { id: 'rule-1', name: 'Updated' }
      mockAxiosPut(mockResp)
      const rule = { name: 'Updated' }
      await rulesApi.updateRule('rule-1', rule)
      expect((apiClient as unknown as { put: ReturnType<typeof vi.fn> }).put).toHaveBeenCalledWith('/rules/rule-1', rule)
    })

    it('deleteRule sends DELETE request', async () => {
      mockAxiosDelete()
      await rulesApi.deleteRule('rule-1')
      expect((apiClient as unknown as { delete: ReturnType<typeof vi.fn> }).delete).toHaveBeenCalledWith('/rules/rule-1')
    })

    it('getConflicts sends GET request', async () => {
      const mockResp = { conflicts: [], summary: { total: 0 } }
      mockAxiosGet(mockResp)
      await rulesApi.getConflicts()
      expect((apiClient as unknown as { get: ReturnType<typeof vi.fn> }).get).toHaveBeenCalledWith('/rules/conflicts')
    })

    it('explainRule sends POST request with params', async () => {
      const mockResp = { readable_text: '禁止使用', matched_rule_id: 'rule-1' }
      mockAxiosPost(mockResp)
      await rulesApi.explainRule({ drug_code: 'D001', diagnosis_code: 'I10' })
      expect((apiClient as unknown as { post: ReturnType<typeof vi.fn> }).post).toHaveBeenCalledWith(
        '/rules/explain',
        { drug_code: 'D001', diagnosis_code: 'I10' }
      )
    })

    it('exportRules sends GET request', async () => {
      mockAxiosGet({ rules: [] })
      await rulesApi.exportRules()
      expect((apiClient as unknown as { get: ReturnType<typeof vi.fn> }).get).toHaveBeenCalledWith('/rules/export')
    })
  })

  describe('healthApi', () => {
    it('checkHealth sends GET to /health', async () => {
      mockAxiosGet({ status: 'ok' })
      await healthApi.checkHealth()
      expect((apiClient as unknown as { get: ReturnType<typeof vi.fn> }).get).toHaveBeenCalledWith('/health')
    })

    it('checkReady sends GET to /ready', async () => {
      mockAxiosGet({ status: 'ready' })
      await healthApi.checkReady()
      expect((apiClient as unknown as { get: ReturnType<typeof vi.fn> }).get).toHaveBeenCalledWith('/ready')
    })
  })

  describe('auditApi', () => {
    it('getAuditLogs sends GET with optional params', async () => {
      const mockResp = { items: [], total_pages: 0 }
      mockAxiosGet(mockResp)
      await auditApi.getAuditLogs({ page: 1, action: 'create' })
      expect((apiClient as unknown as { get: ReturnType<typeof vi.fn> }).get).toHaveBeenCalledWith('/audit-logs', {
        params: { page: 1, action: 'create' },
      })
    })
  })

  describe('versionApi', () => {
    it('getVersions sends GET with ruleId', async () => {
      const mockResp: unknown[] = []
      mockAxiosGet(mockResp)
      await versionApi.getVersions('rule-1')
      expect((apiClient as unknown as { get: ReturnType<typeof vi.fn> }).get).toHaveBeenCalledWith('/rules/rule-1/versions')
    })

    it('rollbackVersion sends POST', async () => {
      mockAxiosPost({ success: true })
      await versionApi.rollbackVersion('rule-1', 'version-1')
      expect((apiClient as unknown as { post: ReturnType<typeof vi.fn> }).post).toHaveBeenCalledWith(
        '/rules/rule-1/versions/version-1/rollback'
      )
    })
  })

  describe('explainApi', () => {
    it('explainRule sends POST with ExplainRequest', async () => {
      const mockResp = {
        readable_text: '限制使用',
        matched_rule_id: 'rule-1',
        rule_path: [],
        confidence_score: 0.95,
        blocked_reason: '适应症不符',
      }
      mockAxiosPost(mockResp)
      await explainApi.explainRule({
        drug_code: 'D001',
        diagnosis_code: 'I10',
        patient_age: 65,
        patient_gender: 'M',
        province_code: 'BJ',
      })
      expect((apiClient as unknown as { post: ReturnType<typeof vi.fn> }).post).toHaveBeenCalledWith('/rules/explain', {
        drug_code: 'D001',
        diagnosis_code: 'I10',
        patient_age: 65,
        patient_gender: 'M',
        province_code: 'BJ',
      })
    })
  })

  describe('convenience re-exports', () => {
    it('getRule is available as named export', async () => {
      const { getRule } = await import('./apiClient')
      mockAxiosGet({ id: 'rule-1' })
      await getRule('rule-1')
      expect((apiClient as unknown as { get: ReturnType<typeof vi.fn> }).get).toHaveBeenCalled()
    })

    it('getVersions is available as named export', async () => {
      const { getVersions } = await import('./apiClient')
      mockAxiosGet([])
      await getVersions('rule-1')
      expect((apiClient as unknown as { get: ReturnType<typeof vi.fn> }).get).toHaveBeenCalled()
    })
  })
})
