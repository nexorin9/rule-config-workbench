import React, { useState, useCallback } from 'react'

export interface DagEdgeData {
  id: string
  sourceId: string
  targetId: string
  relationType: string
  isConflict?: boolean
}

interface DagEdgeProps {
  edge: DagEdgeData
  sourceX: number
  sourceY: number
  targetX: number
  targetY: number
  onDelete?: (edgeId: string) => void
  onClick?: (edge: DagEdgeData) => void
}

const EDGE_COLORS: Record<string, string> = {
  requires: '#3b82f6',
  conflicts: '#ef4444',
  implies: '#22c55e',
  depends_on: '#f59e0b',
}

const EDGE_TYPE_LABELS: Record<string, string> = {
  requires: '需要',
  conflicts: '互斥',
  implies: '蕴含',
  depends_on: '依赖',
}

function getEdgeColor(relationType: string, isConflict = false): string {
  if (isConflict) return '#ef4444'
  return EDGE_COLORS[relationType] ?? '#9ca3af'
}

function computeBezierPath(
  sx: number,
  sy: number,
  tx: number,
  ty: number
): string {
  const dx = (tx - sx) / 2
  return `M ${sx} ${sy} C ${sx + dx} ${sy} ${tx - dx} ${ty} ${tx} ${ty}`
}

export function DagEdge({
  edge,
  sourceX,
  sourceY,
  targetX,
  targetY,
  onDelete,
  onClick,
}: DagEdgeProps) {
  const [hovered, setHovered] = useState(false)

  const color = getEdgeColor(edge.relationType, edge.isConflict)
  const typeLabel = EDGE_TYPE_LABELS[edge.relationType] ?? edge.relationType
  const isConflict = edge.isConflict ?? edge.relationType === 'conflicts'

  const midX = (sourceX + targetX) / 2
  const midY = (sourceY + targetY) / 2

  const path = computeBezierPath(sourceX, sourceY, targetX, targetY)

  const handleClick = useCallback(
    (e: React.MouseEvent) => {
      e.stopPropagation()
      onClick?.(edge)
    },
    [edge, onClick]
  )

  return (
    <g
      className={`dag-edge-group ${isConflict ? 'conflict-edge' : ''} ${hovered ? 'hovered' : ''}`}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      onClick={handleClick}
      style={{ cursor: 'pointer' }}
    >
      {/* Conflict edge pulse animation (hidden unless conflict) */}
      {isConflict && (
        <path
          d={path}
          stroke={color}
          strokeWidth={6}
          fill="none"
          opacity={0.15}
          className="edge-pulse"
        />
      )}

      {/* Main edge path */}
      <path
        d={path}
        stroke={color}
        strokeWidth={hovered ? 3 : 2}
        fill="none"
        markerEnd={`url(#arrow-${edge.relationType}${edge.isConflict ? '-conflict' : ''})`}
        strokeDasharray={isConflict && !hovered ? '6,3' : undefined}
        style={{ transition: 'stroke-width 0.15s ease' }}
      />

      {/* Arrow marker definition */}
      <defs>
        <marker
          id={`arrow-${edge.relationType}`}
          viewBox="0 0 10 10"
          refX="9"
          refY="5"
          markerWidth="6"
          markerHeight="6"
          orient="auto-start-reverse"
        >
          <path d="M 0 0 L 10 5 L 0 10 z" fill={color} />
        </marker>
        <marker
          id={`arrow-${edge.relationType}-conflict`}
          viewBox="0 0 10 10"
          refX="9"
          refY="5"
          markerWidth="6"
          markerHeight="6"
          orient="auto-start-reverse"
        >
          <path d="M 0 0 L 10 5 L 0 10 z" fill={color} />
        </marker>
      </defs>

      {/* Edge label background */}
      <rect
        x={midX - 22}
        y={midY - 10}
        width={44}
        height={20}
        rx={4}
        ry={4}
        fill={hovered ? color : 'rgba(255,255,255,0.92)'}
        stroke={color}
        strokeWidth={1}
        opacity={hovered ? 1 : 0.9}
      />

      {/* Edge label text */}
      <text
        x={midX}
        y={midY + 1}
        textAnchor="middle"
        dominantBaseline="middle"
        fontSize={10}
        fontWeight={600}
        fill={hovered ? '#ffffff' : color}
        style={{ transition: 'fill 0.15s ease' }}
      >
        {typeLabel}
      </text>

      {/* Delete button (shown on hover) */}
      {hovered && onDelete && (
        <g
          transform={`translate(${midX + 28}, ${midY - 20})`}
          onClick={(e) => {
            e.stopPropagation()
            onDelete(edge.id)
          }}
          style={{ cursor: 'pointer' }}
        >
          <circle
            cx={0}
            cy={0}
            r={10}
            fill="#ef4444"
            stroke="#fff"
            strokeWidth={1.5}
          />
          <text
            x={0}
            y={0}
            textAnchor="middle"
            dominantBaseline="middle"
            fontSize={12}
            fill="#fff"
            fontWeight={700}
          >
            ×
          </text>
        </g>
      )}
    </g>
  )
}

export default DagEdge