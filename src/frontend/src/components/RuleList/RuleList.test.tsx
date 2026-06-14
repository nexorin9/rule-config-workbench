import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import { RuleList } from './RuleList'
import { useRuleStore } from '../../stores/ruleStore'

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
  {
    id: 'rule-2',
    name: '抗生素处方规则',
    version: 'v2',
    nodes: [],
    edges: [],
    created_at: '2024-01-16T10:00:00Z',
    updated_at: '2024-01-16T10:00:00Z',
    node_count: 5,
    edge_count: 4,
  },
]

function setupStore(overrides: Partial<ReturnType<typeof useRuleStore.getState>> = {}) {
  const defaultState = {
    rules: SAMPLE_RULES,
    selectedRule: null,
    loading: false,
    error: null,
    pagination: { page: 1, pageSize: 20, total: 2 },
    filters: { search: '', type: '', version: '', conflictStatus: '' },
    fetchRulesAsync: vi.fn().mockResolvedValue(undefined),
    deleteRuleAsync: vi.fn().mockResolvedValue(true),
    selectRule: vi.fn(),
    setPage: vi.fn(),
    setFilters: vi.fn(),
    resetError: vi.fn(),
    ...overrides,
  }
  useRuleStore.setState(defaultState)
  return defaultState
}

describe('RuleList', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    window.location.hash = ''
  })

  it('renders rule list table', () => {
    setupStore()
    render(<RuleList />)
    expect(screen.getByText('阿司匹林使用规则')).toBeTruthy()
    expect(screen.getByText('抗生素处方规则')).toBeTruthy()
  })

  it('renders pagination info', () => {
    setupStore()
    render(<RuleList />)
    expect(screen.getByText(/共 2 条/)).toBeTruthy()
  })

  it('renders search input', () => {
    setupStore()
    render(<RuleList />)
    expect(screen.getByPlaceholderText('搜索规则名称...')).toBeTruthy()
  })

  it('renders filter selects', () => {
    setupStore()
    render(<RuleList />)
    expect(screen.getByText('全部类型')).toBeTruthy()
    expect(screen.getByText('全部版本')).toBeTruthy()
    expect(screen.getByText('全部冲突状态')).toBeTruthy()
  })

  it('renders new rule button', () => {
    setupStore()
    render(<RuleList />)
    expect(screen.getByText('+ 新建规则')).toBeTruthy()
  })

  it('shows loading state', () => {
    setupStore({ loading: true, rules: [] })
    render(<RuleList />)
    expect(screen.getByText('加载中...')).toBeTruthy()
  })

  it('shows empty state when no rules', () => {
    setupStore({ rules: [], pagination: { page: 1, pageSize: 20, total: 0 } })
    render(<RuleList />)
    expect(screen.getByText(/暂无规则/)).toBeTruthy()
  })

  it('shows error state', () => {
    setupStore({ error: '网络错误' })
    render(<RuleList />)
    expect(screen.getByText('网络错误')).toBeTruthy()
  })

  it('renders rule table headers', () => {
    setupStore()
    render(<RuleList />)
    expect(screen.getByText('规则名称')).toBeTruthy()
    expect(screen.getByText('节点数')).toBeTruthy()
    expect(screen.getByText('边数')).toBeTruthy()
    expect(screen.getByText('版本')).toBeTruthy()
    expect(screen.getByText('最后修改时间')).toBeTruthy()
    expect(screen.getByText('操作')).toBeTruthy()
  })

  it('renders edit and delete buttons', () => {
    setupStore()
    render(<RuleList />)
    expect(screen.getAllByText('编辑').length).toBeGreaterThan(0)
    expect(screen.getAllByText('删除').length).toBeGreaterThan(0)
  })

  it('renders empty pagination when total is 0', () => {
    setupStore({ pagination: { page: 1, pageSize: 20, total: 0 }, rules: [] })
    render(<RuleList />)
    expect(screen.getByText(/共 0 条/)).toBeTruthy()
  })
})
