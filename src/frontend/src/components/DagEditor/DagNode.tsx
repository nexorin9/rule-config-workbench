import React, { useState, useCallback } from 'react'

export interface DagNodeData {
  id: string
  type: string
  label: string
  position: { x: number; y: number }
  conditions?: string[]
  conflictSeverity?: 'none' | 'low' | 'medium' | 'high'
}

interface DagNodeProps {
  node: DagNodeData
  isSelected: boolean
  isConnecting: boolean
  onMouseDown: (e: React.MouseEvent, node: DagNodeData) => void
  onMouseUp: (e: React.MouseEvent, node: DagNodeData) => void
  onDoubleClick: (e: React.MouseEvent, node: DagNodeData) => void
  onDelete?: (nodeId: string) => void
  draggingDisabled?: boolean
}

const NODE_WIDTH = 160
const NODE_HEIGHT = 60

const NODE_TYPE_COLORS: Record<string, string> = {
  drug_condition: '#3b82f6',
  diagnosis_condition: '#22c55e',
  age_condition: '#f59e0b',
  gender_condition: '#a855f7',
  combination: '#ef4444',
}

const CONFLICT_COLORS: Record<string, string> = {
  high: '#ef4444',
  medium: '#f59e0b',
  low: '#22c55e',
  none: 'transparent',
}

const NODE_TYPE_LABELS: Record<string, string> = {
  drug_condition: '药品条件',
  diagnosis_condition: '诊断条件',
  age_condition: '年龄条件',
  gender_condition: '性别条件',
  combination: '组合条件',
}

const TYPE_ICONS: Record<string, string> = {
  drug_condition: '💊',
  diagnosis_condition: '📋',
  age_condition: '👤',
  gender_condition: '⚧',
  combination: '🔗',
}

function getNodeColor(type: string, conflictSeverity?: string): string {
  if (conflictSeverity && conflictSeverity !== 'none') {
    return CONFLICT_COLORS[conflictSeverity] ?? CONFLICT_COLORS.none
  }
  return NODE_TYPE_COLORS[type] ?? '#6b7280'
}

export function DagNode({
  node,
  isSelected,
  isConnecting,
  onMouseDown,
  onMouseUp,
  onDoubleClick,
  onDelete,
  draggingDisabled = false,
}: DagNodeProps) {
  const [showTooltip] = useState(false)
  const [hovered, setHovered] = useState(false)

  const color = getNodeColor(node.type, node.conflictSeverity)
  const typeLabel = NODE_TYPE_LABELS[node.type] ?? node.type
  const typeIcon = TYPE_ICONS[node.type] ?? '•'

  const truncatedLabel = node.label.length > 18
    ? node.label.substring(0, 16) + '…'
    : node.label

  const conditionsText = node.conditions
    ? node.conditions.join(', ')
    : ''

  const handleMouseEnter = useCallback(() => setHovered(true), [])
  const handleMouseLeave = useCallback(() => setHovered(false), [])

  return (
    <g
      className={`dag-node-group ${isSelected ? 'selected' : ''} ${isConnecting ? 'connecting' : ''}`}
      transform={`translate(${node.position.x}, ${node.position.y})`}
      onMouseDown={(e) => onMouseDown(e, node)}
      onMouseUp={(e) => onMouseUp(e, node)}
      onDoubleClick={(e) => onDoubleClick(e, node)}
      onMouseEnter={handleMouseEnter}
      onMouseLeave={handleMouseLeave}
      style={{ cursor: draggingDisabled ? 'not-allowed' : 'grab' }}
    >
      {/* Node background */}
      <rect
        width={NODE_WIDTH}
        height={NODE_HEIGHT}
        rx={8}
        ry={8}
        fill={isSelected ? color : '#ffffff'}
        stroke={isSelected ? '#000' : color}
        strokeWidth={isSelected ? 2.5 : 1.5}
        filter="drop-shadow(0 2px 4px rgba(0,0,0,0.1))"
      />

      {/* Conflict severity indicator (color bar at bottom) */}
      {node.conflictSeverity && node.conflictSeverity !== 'none' && (
        <rect
          x={0}
          y={NODE_HEIGHT - 4}
          width={NODE_WIDTH}
          height={4}
          rx={0}
          ry={0}
          fill={CONFLICT_COLORS[node.conflictSeverity]}
          opacity={0.8}
        />
      )}

      {/* Node type icon bar */}
      <rect
        width={6}
        height={NODE_HEIGHT}
        rx={3}
        ry={3}
        fill={color}
      />

      {/* Type icon */}
      <text
        x={16}
        y={NODE_HEIGHT / 2 + 5}
        fontSize={14}
        textAnchor="start"
        dominantBaseline="middle"
      >
        {typeIcon}
      </text>

      {/* Node label */}
      <text
        x={NODE_WIDTH / 2 + 4}
        y={20}
        textAnchor="middle"
        fontSize={13}
        fontWeight={600}
        fill={isSelected ? '#ffffff' : '#1f2937'}
      >
        {truncatedLabel}
      </text>

      {/* Node type */}
      <text
        x={NODE_WIDTH / 2 + 4}
        y={38}
        textAnchor="middle"
        fontSize={10}
        fill={isSelected ? '#e5e7eb' : '#6b7280'}
      >
        {typeLabel}
      </text>

      {/* Conditions preview (if any) */}
      {node.conditions && node.conditions.length > 0 && (
        <text
          x={NODE_WIDTH / 2 + 4}
          y={50}
          textAnchor="middle"
          fontSize={9}
          fill={isSelected ? '#d1d5db' : '#9ca3af'}
        >
          {node.conditions.length} 条件
        </text>
      )}

      {/* Connector ports */}
      <circle
        cx={0}
        cy={NODE_HEIGHT / 2}
        r={6}
        fill={isConnecting ? '#ef4444' : '#d1d5db'}
        stroke={color}
        strokeWidth={1.5}
        style={{ cursor: 'crosshair' }}
      />
      <circle
        cx={NODE_WIDTH}
        cy={NODE_HEIGHT / 2}
        r={6}
        fill={isConnecting ? '#22c55e' : '#d1d5db'}
        stroke={color}
        strokeWidth={1.5}
        style={{ cursor: 'crosshair' }}
      />

      {/* Delete button (shown on hover) */}
      {hovered && onDelete && (
        <g
          transform={`translate(${NODE_WIDTH - 8}, -8)`}
          onClick={(e) => {
            e.stopPropagation()
            onDelete(node.id)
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

      {/* Tooltip */}
      {showTooltip && (
        <g transform={`translate(${NODE_WIDTH + 8}, ${NODE_HEIGHT / 2 - 20})`}>
          <rect
            x={0}
            y={0}
            width={160}
            height={conditionsText ? 60 : 36}
            rx={6}
            ry={6}
            fill="#1f2937"
            stroke="#374151"
            strokeWidth={1}
          />
          <text x={8} y={16} fontSize={11} fill="#f9fafb" fontWeight={600}>
            {node.label}
          </text>
          <text x={8} y={30} fontSize={10} fill="#d1d5db">
            {typeLabel} · {node.type}
          </text>
          {conditionsText && (
            <text x={8} y={46} fontSize={9} fill="#9ca3af">
              {conditionsText.length > 40
                ? conditionsText.substring(0, 38) + '…'
                : conditionsText}
            </text>
          )}
        </g>
      )}
    </g>
  )
}

export default DagNode