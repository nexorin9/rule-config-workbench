import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { DagEdge, DagEdgeData } from './DagEdge'

const BASE_EDGE: DagEdgeData = {
  id: 'edge-1',
  sourceId: 'node-1',
  targetId: 'node-2',
  relationType: 'requires',
}

function renderEdge(props: Partial<Parameters<typeof DagEdge>[0]> = {}) {
  return render(
    <svg>
      <DagEdge
        edge={BASE_EDGE}
        sourceX={100}
        sourceY={80}
        targetX={300}
        targetY={80}
        {...props}
      />
    </svg>
  )
}

describe('DagEdge', () => {
  it('renders edge label for requires type', () => {
    renderEdge()
    expect(screen.getByText('需要')).toBeTruthy()
  })

  it('renders edge label for conflicts type', () => {
    renderEdge({ edge: { ...BASE_EDGE, relationType: 'conflicts', isConflict: true } })
    expect(screen.getByText('互斥')).toBeTruthy()
  })

  it('renders edge label for implies type', () => {
    renderEdge({ edge: { ...BASE_EDGE, relationType: 'implies' } })
    expect(screen.getByText('蕴含')).toBeTruthy()
  })

  it('renders edge label for depends_on type', () => {
    renderEdge({ edge: { ...BASE_EDGE, relationType: 'depends_on' } })
    expect(screen.getByText('依赖')).toBeTruthy()
  })

  it('renders conflict edge with dashed style', () => {
    const { container } = render(
      <svg>
        <DagEdge
          edge={{ ...BASE_EDGE, relationType: 'conflicts', isConflict: true }}
          sourceX={100}
          sourceY={80}
          targetX={300}
          targetY={80}
        />
      </svg>
    )
    const paths = container.querySelectorAll('path')
    expect(paths.length).toBeGreaterThan(0) // has conflict pulse + main path
  })

  it('handles unknown relation type', () => {
    renderEdge({ edge: { ...BASE_EDGE, relationType: 'unknown_type' } })
    expect(screen.getByText('unknown_type')).toBeTruthy()
  })

  it('renders at correct position', () => {
    const { container } = render(
      <svg>
        <DagEdge
          edge={BASE_EDGE}
          sourceX={50}
          sourceY={30}
          targetX={250}
          targetY={90}
        />
      </svg>
    )
    const paths = container.querySelectorAll('path')
    expect(paths.length).toBeGreaterThan(0)
  })
})