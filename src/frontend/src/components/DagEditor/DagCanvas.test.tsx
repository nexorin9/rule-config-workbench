import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import { DagCanvas } from './DagCanvas'

const SAMPLE_NODES = [
  { id: 'node-1', type: 'drug_condition', label: '阿司匹林限制', position: { x: 100, y: 100 } },
  { id: 'node-2', type: 'diagnosis_condition', label: '高血压诊断', position: { x: 300, y: 100 } },
]

const SAMPLE_EDGES = [
  { id: 'edge-1', sourceId: 'node-1', targetId: 'node-2', relationType: 'requires' },
]

function renderCanvas(props: Partial<React.ComponentProps<typeof DagCanvas>> = {}) {
  return render(
    <DagCanvas
      nodes={SAMPLE_NODES}
      edges={SAMPLE_EDGES}
      onNodePositionChange={vi.fn()}
      onNodeSelect={vi.fn()}
      onEdgeCreate={vi.fn()}
      {...props}
    />
  )
}

describe('DagCanvas', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('renders SVG canvas element', () => {
    renderCanvas()
    expect(document.querySelector('svg')).toBeTruthy()
  })

  it('renders nodes from props', () => {
    renderCanvas()
    expect(screen.getByText('阿司匹林限制')).toBeTruthy()
    expect(screen.getByText('高血压诊断')).toBeTruthy()
  })

  it('renders legend with node type labels', () => {
    renderCanvas()
    expect(screen.getByText('药品条件')).toBeTruthy()
    expect(screen.getByText('诊断条件')).toBeTruthy()
  })

  it('renders legend with edge type labels', () => {
    renderCanvas()
    expect(screen.getByText('需要')).toBeTruthy()
    expect(screen.getByText('互斥')).toBeTruthy()
  })

  it('renders zoom controls with buttons', () => {
    renderCanvas()
    const buttons = screen.getAllByRole('button')
    expect(buttons.length).toBeGreaterThanOrEqual(3)
  })

  it('renders minimap container', () => {
    renderCanvas()
    expect(document.querySelector('.minimap')).toBeTruthy()
  })

  it('renders empty canvas when no nodes', () => {
    renderCanvas({ nodes: [], edges: [] })
    expect(document.querySelector('svg')).toBeTruthy()
  })

  it('shows zoom level percentage', () => {
    renderCanvas()
    expect(screen.getByText('100%')).toBeTruthy()
  })
})
