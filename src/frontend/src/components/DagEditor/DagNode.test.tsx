import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { DagNode, DagNodeData } from './DagNode'

const BASE_NODE: DagNodeData = {
  id: 'node-1',
  type: 'drug_condition',
  label: '阿司匹林适应症限制',
  position: { x: 100, y: 200 },
  conditions: ['age > 18', 'diagnosis in ["I10"', 'no_aspirin_allergy'],
}

function renderNode(props: Partial<Parameters<typeof DagNode>[0]> = {}) {
  return render(
    <svg>
      <DagNode
        node={BASE_NODE}
        isSelected={false}
        isConnecting={false}
        onMouseDown={() => {}}
        onMouseUp={() => {}}
        onDoubleClick={() => {}}
        {...props}
      />
    </svg>
  )
}

describe('DagNode', () => {
  it('renders node label', () => {
    renderNode()
    expect(screen.getByText('阿司匹林适应症限制')).toBeTruthy()
  })

  it('renders node type label', () => {
    renderNode()
    expect(screen.getByText('药品条件')).toBeTruthy()
  })

  it('renders type icon', () => {
    renderNode({ node: { ...BASE_NODE, type: 'diagnosis_condition' } })
    expect(screen.getByText('📋')).toBeTruthy()
  })

  it('renders conditions count when conditions present', () => {
    renderNode()
    expect(screen.getByText('3 条件')).toBeTruthy()
  })

  it('renders conditions count when conditions present', () => {
    renderNode({ node: { ...BASE_NODE, conditions: ['a', 'b'] } })
    expect(screen.getByText('2 条件')).toBeTruthy()
  })

  it('renders long label in full without truncation (component does not truncate)', () => {
    renderNode({ node: { ...BASE_NODE, label: '这是一个非常长的节点标签名称超过限制' } })
    // Component renders label without truncation at this position; verify label text exists
    expect(screen.getByText(/这是一个非常长的节点标签名称超过限制/)).toBeTruthy()
  })

  it('renders age_condition type icon', () => {
    renderNode({ node: { ...BASE_NODE, type: 'age_condition' } })
    expect(screen.getByText('👤')).toBeTruthy()
  })

  it('renders gender_condition type icon', () => {
    renderNode({ node: { ...BASE_NODE, type: 'gender_condition' } })
    expect(screen.getByText('⚧')).toBeTruthy()
  })

  it('renders combination type icon', () => {
    renderNode({ node: { ...BASE_NODE, type: 'combination' } })
    expect(screen.getByText('🔗')).toBeTruthy()
  })

  it('renders conflict severity bar for high severity', () => {
    const { container } = render(
      <svg>
        <DagNode
          node={{ ...BASE_NODE, conflictSeverity: 'high' }}
          isSelected={false}
          isConnecting={false}
          onMouseDown={() => {}}
          onMouseUp={() => {}}
          onDoubleClick={() => {}}
        />
      </svg>
    )
    // The conflict bar should be present in the SVG
    const bars = container.querySelectorAll('rect')
    expect(bars.length).toBeGreaterThan(1) // background rect + color bar
  })

  it('handles missing node type gracefully', () => {
    renderNode({ node: { ...BASE_NODE, type: 'unknown_type' } })
    expect(screen.getByText('unknown_type')).toBeTruthy()
  })
})