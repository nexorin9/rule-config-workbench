import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'

vi.mock('../../api/apiClient', () => ({
  default: {
    get: vi.fn(),
    post: vi.fn(),
  },
  explainApi: {
    explainRule: vi.fn().mockResolvedValue({
      readable_text: '禁止使用阿司匹林：患者年龄未满18岁',
      matched_rule_id: 'rule-1',
      matched_rule_name: '阿司匹林年龄限制',
      rule_path: [
        { node_id: 'node-1', node_label: '年龄条件', node_type: 'age_condition', conditions_met: false },
        { node_id: 'node-2', node_label: '阿司匹林限制', node_type: 'drug_condition', conditions_met: false },
      ],
      confidence_score: 0.95,
      blocked_reason: '患者年龄未满18岁，不符合阿司匹林用药条件',
      alternatives: ['布洛芬', '对乙酰氨基酚'],
    }),
  },
}))

import { ExplainResult } from './ExplainResult'

describe('ExplainResult', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders the form with input fields', () => {
    render(<ExplainResult />)
    expect(screen.getByLabelText('药品编码')).toBeTruthy()
    expect(screen.getByLabelText('诊断编码')).toBeTruthy()
    expect(screen.getByText('生成解释')).toBeTruthy()
  })

  it('renders with initial request values', () => {
    render(<ExplainResult initialRequest={{ drug_code: 'D001', diagnosis_code: 'I10', patient_age: 65 }} />)
    expect(screen.getByDisplayValue('D001')).toBeTruthy()
    expect(screen.getByDisplayValue('I10')).toBeTruthy()
    expect(screen.getByDisplayValue('65')).toBeTruthy()
  })

  it('renders panel title', () => {
    render(<ExplainResult />)
    expect(screen.getByText('规则解释查询')).toBeTruthy()
  })

  it('renders form labels', () => {
    render(<ExplainResult />)
    expect(screen.getByLabelText('药品编码')).toBeTruthy()
    expect(screen.getByLabelText('诊断编码')).toBeTruthy()
    expect(screen.getByLabelText('患者年龄')).toBeTruthy()
    expect(screen.getByLabelText('性别')).toBeTruthy()
    expect(screen.getByLabelText('省份编码')).toBeTruthy()
  })
})
