import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import { useConflictStore } from '../../stores/conflictStore'

const SAMPLE_CONFLICTS = [
  {
    id: 'conflict-1',
    type: 'CycleConflict' as const,
    ruleAId: 'rule-1',
    ruleAName: '阿司匹林规则',
    ruleBId: 'rule-2',
    ruleBName: '抗生素规则',
    severity: 'high' as const,
    description: '检测到循环依赖',
    conflictNodes: ['node-1', 'node-2'],
    rulePath: ['node-1', 'node-2', 'node-3'],
    suggestion: '移除其中一个规则',
  },
  {
    id: 'conflict-2',
    type: 'InclusionConflict' as const,
    ruleAId: 'rule-3',
    ruleAName: '糖尿病规则',
    ruleBId: 'rule-4',
    ruleBName: '慢性病规则',
    severity: 'medium' as const,
    description: '规则 A 包含规则 B 的所有节点',
  },
]

// Mock apiClient - define SAMPLE_CONFLICTS inside factory to avoid hoisting issues
vi.mock('../../api/apiClient', () => {
  const conflicts = [
    {
      id: 'conflict-1',
      type: 'CycleConflict',
      ruleAId: 'rule-1',
      ruleAName: '阿司匹林规则',
      ruleBId: 'rule-2',
      ruleBName: '抗生素规则',
      severity: 'high',
      description: '检测到循环依赖',
      conflictNodes: ['node-1', 'node-2'],
      rulePath: ['node-1', 'node-2', 'node-3'],
      suggestion: '移除其中一个规则',
    },
    {
      id: 'conflict-2',
      type: 'InclusionConflict',
      ruleAId: 'rule-3',
      ruleAName: '糖尿病规则',
      ruleBId: 'rule-4',
      ruleBName: '慢性病规则',
      severity: 'medium',
      description: '规则 A 包含规则 B 的所有节点',
    },
  ]
  return {
    default: {
      get: vi.fn(),
      post: vi.fn(),
    },
    rulesApi: {
      getConflicts: vi.fn().mockResolvedValue({
        conflicts,
        summary: {
          total: 2,
          cycleCount: 1,
          inclusionCount: 1,
          overlapCount: 0,
          redundancyCount: 0,
          affectedRules: ['rule-1', 'rule-2', 'rule-3', 'rule-4'],
        },
      }),
    },
  }
})

import { ConflictReport } from './ConflictReport'

function setupConflictStore() {
  useConflictStore.setState({
    conflicts: SAMPLE_CONFLICTS,
    filters: { type: undefined, severity: undefined },
    selectedConflict: null,
    loading: false,
    error: null,
  })
}

describe('ConflictReport', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    window.location.hash = ''
    useConflictStore.setState({
      conflicts: [],
      filters: { type: undefined, severity: undefined },
      selectedConflict: null,
      loading: false,
      error: null,
    })
  })

  it('renders conflict report title', async () => {
    setupConflictStore()
    render(<ConflictReport />)
    expect(screen.getByText('冲突报告')).toBeTruthy()
  })

  it('renders summary badge with total count', async () => {
    setupConflictStore()
    render(<ConflictReport />)
    await waitFor(() => {
      expect(screen.getByText(/共 2 条冲突/)).toBeTruthy()
    })
  })

  it('renders type filter select', async () => {
    setupConflictStore()
    render(<ConflictReport />)
    await waitFor(() => {
      expect(screen.getByText('全部类型')).toBeTruthy()
    })
  })

  it('renders severity filter select', async () => {
    setupConflictStore()
    render(<ConflictReport />)
    await waitFor(() => {
      expect(screen.getByText('全部严重程度')).toBeTruthy()
    })
  })

  it('renders export button', async () => {
    setupConflictStore()
    render(<ConflictReport />)
    await waitFor(() => {
      expect(screen.getByText('导出')).toBeTruthy()
    })
  })

  it('renders refresh button', async () => {
    setupConflictStore()
    render(<ConflictReport />)
    await waitFor(() => {
      expect(screen.getByText('刷新')).toBeTruthy()
    })
  })

  it('renders summary section structure when report data is available', async () => {
    // Mock the API to resolve with report data
    const { rulesApi } = await import('../../api/apiClient')
    ;(rulesApi.getConflicts as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      conflicts: SAMPLE_CONFLICTS,
      summary: {
        total: 2,
        cycleCount: 1,
        inclusionCount: 1,
        overlapCount: 0,
        redundancyCount: 0,
        affectedRules: ['rule-1', 'rule-2'],
      },
    })
    render(<ConflictReport />)
    await waitFor(() => {
      const summarySection = document.querySelector('.conflict-report-summary')
      expect(summarySection).toBeTruthy()
      expect(summarySection!.textContent).toContain('环冲突')
      expect(summarySection!.textContent).toContain('包含冲突')
      expect(summarySection!.textContent).toContain('交叉冲突')
      expect(summarySection!.textContent).toContain('冗余冲突')
    })
  })

  it('renders table headers', async () => {
    setupConflictStore()
    render(<ConflictReport />)
    await waitFor(() => {
      expect(screen.getByText('冲突类型')).toBeTruthy()
      expect(screen.getByText('规则 A')).toBeTruthy()
      expect(screen.getByText('规则 B')).toBeTruthy()
      expect(screen.getByText('严重程度')).toBeTruthy()
      expect(screen.getByText('操作')).toBeTruthy()
    })
  })

  it('renders conflict rows in table body', async () => {
    setupConflictStore()
    render(<ConflictReport />)
    await waitFor(() => {
      const table = document.querySelector('.conflict-report-table')
      expect(table).toBeTruthy()
      const cells = table!.querySelectorAll('td')
      const hasCycleConflict = Array.from(cells).some((c) => c.textContent === '环冲突')
      const hasInclusionConflict = Array.from(cells).some((c) => c.textContent === '包含关系冲突')
      expect(hasCycleConflict).toBe(true)
      expect(hasInclusionConflict).toBe(true)
    })
  })

  it('renders high severity label', async () => {
    setupConflictStore()
    render(<ConflictReport />)
    // High severity appears in both summary and table body - find the one in the table
    const table = document.querySelector('.conflict-report-table')
    const severityCells = table!.querySelectorAll('td')
    const highSeverityCell = Array.from(severityCells).find((c) => c.textContent === '高')
    expect(highSeverityCell).toBeTruthy()
  })

  it('shows empty state when no conflicts', async () => {
    const { rulesApi } = await import('../../api/apiClient')
    ;(rulesApi.getConflicts as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      conflicts: [],
      summary: { total: 0, cycleCount: 0, inclusionCount: 0, overlapCount: 0, redundancyCount: 0, affectedRules: [] },
    })
    useConflictStore.setState({ conflicts: [] })
    render(<ConflictReport />)
    await waitFor(() => {
      expect(screen.getByText(/暂无冲突报告/)).toBeTruthy()
    })
  })

  it('shows loading state', () => {
    useConflictStore.setState({ loading: true })
    render(<ConflictReport />)
    expect(screen.getByText('刷新中...')).toBeTruthy()
  })

  it('shows error state when API call fails', async () => {
    const { rulesApi } = await import('../../api/apiClient')
    ;(rulesApi.getConflicts as ReturnType<typeof vi.fn>).mockRejectedValueOnce(new Error('获取冲突报告失败'))
    render(<ConflictReport />)
    await waitFor(() => {
      expect(screen.getByText('获取冲突报告失败')).toBeTruthy()
    })
  })
})
