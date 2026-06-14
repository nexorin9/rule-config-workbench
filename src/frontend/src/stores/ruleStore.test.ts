import { describe, it, expect, beforeEach } from 'vitest'
import { useRuleStore } from './ruleStore'

const SAMPLE_RULES = [
  {
    id: 'rule-1',
    name: '阿司匹林使用规则',
    version: 'v1',
    nodes: [],
    edges: [],
    created_at: '2024-01-15T10:00:00Z',
    updated_at: '2024-01-15T10:00:00Z',
    node_count: 3,
    edge_count: 2,
  },
]

describe('useRuleStore', () => {
  beforeEach(() => {
    useRuleStore.setState({
      rules: [],
      selectedRule: null,
      loading: false,
      error: null,
      pagination: { page: 1, pageSize: 20, total: 0 },
      filters: { search: '', type: '', version: '', conflictStatus: '' },
    })
  })

  it('has default empty rules', () => {
    const state = useRuleStore.getState()
    expect(state.rules).toEqual([])
  })

  it('has default pagination values', () => {
    const state = useRuleStore.getState()
    expect(state.pagination.page).toBe(1)
    expect(state.pagination.pageSize).toBe(20)
    expect(state.pagination.total).toBe(0)
  })

  it('has default filters', () => {
    const state = useRuleStore.getState()
    expect(state.filters).toEqual({ search: '', type: '', version: '', conflictStatus: '' })
  })

  it('selectRule updates selectedRule', () => {
    const rule = SAMPLE_RULES[0]
    useRuleStore.getState().selectRule(rule)
    expect(useRuleStore.getState().selectedRule).toEqual(rule)
    useRuleStore.getState().selectRule(null)
    expect(useRuleStore.getState().selectedRule).toBeNull()
  })

  it('setPage updates pagination page', () => {
    useRuleStore.getState().setPage(3)
    expect(useRuleStore.getState().pagination.page).toBe(3)
  })

  it('setFilters updates filters', () => {
    useRuleStore.getState().setFilters({ search: 'test', type: 'drug_condition' })
    const state = useRuleStore.getState()
    expect(state.filters.search).toBe('test')
    expect(state.filters.type).toBe('drug_condition')
    expect(state.filters.version).toBe('')
  })

  it('setFilters merges with existing filters', () => {
    useRuleStore.getState().setFilters({ search: 'test' })
    useRuleStore.getState().setFilters({ type: 'diagnosis_condition' })
    const state = useRuleStore.getState()
    expect(state.filters.search).toBe('test')
    expect(state.filters.type).toBe('diagnosis_condition')
  })

  it('resetError clears error', () => {
    useRuleStore.setState({ error: 'some error' })
    useRuleStore.getState().resetError()
    expect(useRuleStore.getState().error).toBeNull()
  })
})
