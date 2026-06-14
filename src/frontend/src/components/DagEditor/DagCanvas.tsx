import React, { useRef, useState, useCallback, useMemo } from 'react'
import { useDagStore } from '../../stores/dagStore'

interface Position {
  x: number
  y: number
}

interface DagNode {
  id: string
  type: string
  label: string
  position: Position
  conditions?: string[]
}

interface DagEdge {
  id: string
  sourceId: string
  targetId: string
  relationType: string
}

interface DagCanvasProps {
  nodes?: DagNode[]
  edges?: DagEdge[]
  onNodePositionChange?: (nodeId: string, position: Position) => void
  onNodeSelect?: (node: DagNode | null) => void
  onEdgeCreate?: (sourceId: string, targetId: string) => void
}

const NODE_WIDTH = 160
const NODE_HEIGHT = 60
const MINIMAP_WIDTH = 160
const MINIMAP_HEIGHT = 100
const MINIMAP_SCALE = 0.12
const GRID_SIZE = 20

function getNodeColor(type: string): string {
  const colors: Record<string, string> = {
    drug_condition: '#3b82f6',
    diagnosis_condition: '#22c55e',
    age_condition: '#f59e0b',
    gender_condition: '#a855f7',
    combination: '#ef4444',
  }
  return colors[type] || '#6b7280'
}

function getEdgeColor(relationType: string): string {
  const colors: Record<string, string> = {
    requires: '#3b82f6',
    conflicts: '#ef4444',
    implies: '#22c55e',
    depends_on: '#f59e0b',
  }
  return colors[relationType] || '#9ca3af'
}

export function DagCanvas({
  nodes: externalNodes,
  edges: externalEdges,
  onNodePositionChange,
  onNodeSelect,
  onEdgeCreate,
}: DagCanvasProps) {
  const storeNodes = useDagStore((s) => s.nodes)
  const storeEdges = useDagStore((s) => s.edges)
  const selectedNode = useDagStore((s) => s.selectedNode)
  const setSelectedNode = useDagStore((s) => s.setSelectedNode)
  const updateNodePosition = useDagStore((s) => s.updateNodePosition)
  const setCanvasPosition = useDagStore((s) => s.setCanvasPosition)
  const setZoomLevel = useDagStore((s) => s.setZoomLevel)
  const canvasPosition = useDagStore((s) => s.canvasPosition)
  const zoomLevel = useDagStore((s) => s.zoomLevel)

  const nodes = externalNodes || storeNodes
  const edges = externalEdges || storeEdges

  const svgRef = useRef<SVGSVGElement>(null)
  const [isPanning, setIsPanning] = useState(false)
  const [panStart, setPanStart] = useState<Position>({ x: 0, y: 0 })
  const [draggingNodeId, setDraggingNodeId] = useState<string | null>(null)
  const [dragOffset, setDragOffset] = useState<Position>({ x: 0, y: 0 })
  const [connectingFrom, setConnectingFrom] = useState<string | null>(null)
  const [mousePos, setMousePos] = useState<Position>({ x: 0, y: 0 })

  const viewBox = useMemo(() => {
    const w = svgRef.current?.clientWidth || 800
    const h = svgRef.current?.clientHeight || 600
    return { width: w, height: h }
  }, [])

  // Transform helper
  const screenToWorld = useCallback(
    (screenX: number, screenY: number): Position => {
      return {
        x: (screenX - canvasPosition.x) / zoomLevel,
        y: (screenY - canvasPosition.y) / zoomLevel,
      }
    },
    [canvasPosition, zoomLevel]
  )

  // Mouse wheel zoom
  const handleWheel = useCallback(
    (e: React.WheelEvent) => {
      e.preventDefault()
      const delta = e.deltaY > 0 ? 0.9 : 1.1
      const newZoom = Math.max(0.5, Math.min(2, zoomLevel * delta))

      // Zoom towards mouse position
      const rect = svgRef.current!.getBoundingClientRect()
      const mouseX = e.clientX - rect.left
      const mouseY = e.clientY - rect.top
      const world = screenToWorld(mouseX, mouseY)

      setZoomLevel(newZoom)
      setCanvasPosition({
        x: mouseX - world.x * newZoom,
        y: mouseY - world.y * newZoom,
      })
    },
    [zoomLevel, screenToWorld, setZoomLevel, setCanvasPosition]
  )

  // Pan start (right mouse drag or middle mouse)
  const handleMouseDown = useCallback(
    (e: React.MouseEvent) => {
      if (e.button === 1 || e.button === 2) {
        e.preventDefault()
        setIsPanning(true)
        setPanStart({ x: e.clientX - canvasPosition.x, y: e.clientY - canvasPosition.y })
      }
    },
    [canvasPosition]
  )

  const handleMouseMove = useCallback(
    (e: React.MouseEvent) => {
      setMousePos({ x: e.clientX, y: e.clientY })

      if (isPanning) {
        setCanvasPosition({
          x: e.clientX - panStart.x,
          y: e.clientY - panStart.y,
        })
      }

      if (draggingNodeId) {
        const rect = svgRef.current!.getBoundingClientRect()
        const world = screenToWorld(e.clientX - rect.left, e.clientY - rect.top)
        const newPos = {
          x: world.x - dragOffset.x,
          y: world.y - dragOffset.y,
        }
        updateNodePosition(draggingNodeId, newPos)
        onNodePositionChange?.(draggingNodeId, newPos)
      }
    },
    [isPanning, panStart, draggingNodeId, dragOffset, screenToWorld, setCanvasPosition, updateNodePosition, onNodePositionChange]
  )

  const handleMouseUp = useCallback(
    (_e: React.MouseEvent) => {
      setIsPanning(false)
      if (draggingNodeId) {
        setDraggingNodeId(null)
      }
      if (connectingFrom) {
        setConnectingFrom(null)
      }
    },
    [draggingNodeId, connectingFrom]
  )

  const handleNodeMouseDown = useCallback(
    (e: React.MouseEvent, node: DagNode) => {
      e.stopPropagation()
      if (e.button === 0) {
        const rect = svgRef.current!.getBoundingClientRect()
        const world = screenToWorld(e.clientX - rect.left, e.clientY - rect.top)
        setDraggingNodeId(node.id)
        setDragOffset({
          x: world.x - node.position.x,
          y: world.y - node.position.y,
        })
        setSelectedNode(node)
        onNodeSelect?.(node)
      }
    },
    [screenToWorld, setSelectedNode, onNodeSelect]
  )

  const handleNodeDoubleClick = useCallback(
    (e: React.MouseEvent, node: DagNode) => {
      e.stopPropagation()
      // Start edge creation from this node
      setConnectingFrom(node.id)
    },
    []
  )

  const handleNodeMouseUp = useCallback(
    (e: React.MouseEvent, targetNode: DagNode) => {
      e.stopPropagation()
      if (connectingFrom && connectingFrom !== targetNode.id) {
        onEdgeCreate?.(connectingFrom, targetNode.id)
      }
      setConnectingFrom(null)
    },
    [connectingFrom, onEdgeCreate]
  )

  const handleSvgClick = useCallback(
    (e: React.MouseEvent) => {
      if (e.target === svgRef.current) {
        setSelectedNode(null)
        onNodeSelect?.(null)
        setConnectingFrom(null)
      }
    },
    [setSelectedNode, onNodeSelect]
  )

  // Context menu prevent
  const handleContextMenu = useCallback((e: React.MouseEvent) => {
    e.preventDefault()
  }, [])

  // Grid pattern
  const gridPatternId = 'grid-pattern'
  const defs = useMemo(
    () => (
      <defs>
        <pattern
          id={gridPatternId}
          width={GRID_SIZE * zoomLevel}
          height={GRID_SIZE * zoomLevel}
          patternUnits="userSpaceOnUse"
          x={canvasPosition.x % (GRID_SIZE * zoomLevel)}
          y={canvasPosition.y % (GRID_SIZE * zoomLevel)}
        >
          <circle
            cx={1}
            cy={1}
            r={0.5}
            fill="#d1d5db"
          />
        </pattern>
      </defs>
    ),
    [canvasPosition, zoomLevel]
  )

  // Compute edge path
  const getEdgePath = useCallback(
    (edge: DagEdge): string => {
      const source = nodes.find((n) => n.id === edge.sourceId)
      const target = nodes.find((n) => n.id === edge.targetId)
      if (!source || !target) return ''

      const sx = source.position.x + NODE_WIDTH
      const sy = source.position.y + NODE_HEIGHT / 2
      const tx = target.position.x
      const ty = target.position.y + NODE_HEIGHT / 2

      const dx = (tx - sx) / 2
      return `M ${sx} ${sy} C ${sx + dx} ${sy} ${tx - dx} ${ty} ${tx} ${ty}`
    },
    [nodes]
  )

  // Edge labels at midpoint
  const getEdgeLabelPos = useCallback(
    (edge: DagEdge): Position => {
      const source = nodes.find((n) => n.id === edge.sourceId)
      const target = nodes.find((n) => n.id === edge.targetId)
      if (!source || !target) return { x: 0, y: 0 }
      return {
        x: (source.position.x + NODE_WIDTH + target.position.x) / 2,
        y: (source.position.y + NODE_HEIGHT / 2 + target.position.y + NODE_HEIGHT / 2) / 2,
      }
    },
    [nodes]
  )

  // Minimap calculations
  const minimapNodes = useMemo(() => {
    if (nodes.length === 0) return { minX: 0, minY: 0, maxX: 1, maxY: 1 }
    const xs = nodes.map((n) => n.position.x)
    const ys = nodes.map((n) => n.position.y)
    const maxXs = nodes.map((n) => n.position.x + NODE_WIDTH)
    const maxYs = nodes.map((n) => n.position.y + NODE_HEIGHT)
    return {
      minX: Math.min(...xs),
      minY: Math.min(...ys),
      maxX: Math.max(...maxXs),
      maxY: Math.max(...maxYs),
    }
  }, [nodes])

  // Visible area rect for minimap
  const visibleArea = useMemo(() => {
    const topLeft = screenToWorld(0, 0)
    const bottomRight = screenToWorld(viewBox.width, viewBox.height)
    return {
      x: topLeft.x * MINIMAP_SCALE + 10,
      y: topLeft.y * MINIMAP_SCALE + 10,
      w: (bottomRight.x - topLeft.x) * MINIMAP_SCALE,
      h: (bottomRight.y - topLeft.y) * MINIMAP_SCALE,
    }
  }, [screenToWorld, viewBox])

  // Connector ports (small circles at node edges)
  const connectorRadius = 6

  return (
    <div className="dag-canvas-container" style={{ position: 'relative', width: '100%', height: '100%', overflow: 'hidden', background: '#f9fafb' }}>
      <svg
        ref={svgRef}
        style={{ width: '100%', height: '100%', cursor: isPanning ? 'grabbing' : draggingNodeId ? 'grabbing' : 'default' }}
        onWheel={handleWheel}
        onMouseDown={handleMouseDown}
        onMouseMove={handleMouseMove}
        onMouseUp={handleMouseUp}
        onClick={handleSvgClick}
        onContextMenu={handleContextMenu}
      >
        {defs}

        {/* Grid background */}
        <rect width="100%" height="100%" fill={`url(#${gridPatternId})`} />

        {/* Edges */}
        <g className="edges-layer">
          {edges.map((edge) => {
            const color = getEdgeColor(edge.relationType)
            return (
              <g key={edge.id} className="edge-group">
                <path
                  d={getEdgePath(edge)}
                  stroke={color}
                  strokeWidth={2}
                  fill="none"
                  markerEnd={`url(#arrow-${edge.relationType})`}
                />
                {/* Arrow marker */}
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
                </defs>
                <text
                  x={getEdgeLabelPos(edge).x}
                  y={getEdgeLabelPos(edge).y - 8}
                  textAnchor="middle"
                  fontSize={10}
                  fill={color}
                  className="edge-label"
                >
                  {edge.relationType}
                </text>
              </g>
            )
          })}

          {/* Connecting line while creating edge */}
          {connectingFrom && (() => {
            const source = nodes.find((n) => n.id === connectingFrom)
            if (!source) return null
            const sx = source.position.x + NODE_WIDTH
            const sy = source.position.y + NODE_HEIGHT / 2
            const rect = svgRef.current!.getBoundingClientRect()
            const world = screenToWorld(mousePos.x - rect.left, mousePos.y - rect.top)
            return (
              <line
                x1={sx}
                y1={sy}
                x2={world.x}
                y2={world.y}
                stroke="#6b7280"
                strokeWidth={1.5}
                strokeDasharray="5,3"
              />
            )
          })()}
        </g>

        {/* Nodes */}
        <g className="nodes-layer">
          {nodes.map((node) => {
            const color = getNodeColor(node.type)
            const isSelected = selectedNode?.id === node.id
            const isConnecting = connectingFrom === node.id
            return (
              <g
                key={node.id}
                className={`dag-node-group ${isSelected ? 'selected' : ''} ${isConnecting ? 'connecting' : ''}`}
                transform={`translate(${node.position.x}, ${node.position.y})`}
                onMouseDown={(e) => handleNodeMouseDown(e, node)}
                onMouseUp={(e) => handleNodeMouseUp(e, node)}
                onDoubleClick={(e) => handleNodeDoubleClick(e, node)}
                style={{ cursor: draggingNodeId && draggingNodeId !== node.id ? 'not-allowed' : 'grab' }}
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
                {/* Node type icon bar */}
                <rect
                  width={6}
                  height={NODE_HEIGHT}
                  rx={3}
                  ry={3}
                  fill={color}
                />
                {/* Node label */}
                <text
                  x={NODE_WIDTH / 2}
                  y={22}
                  textAnchor="middle"
                  fontSize={13}
                  fontWeight={600}
                  fill={isSelected ? '#ffffff' : '#1f2937'}
                >
                  {node.label.length > 18 ? node.label.substring(0, 16) + '…' : node.label}
                </text>
                {/* Node type */}
                <text
                  x={NODE_WIDTH / 2}
                  y={40}
                  textAnchor="middle"
                  fontSize={10}
                  fill={isSelected ? '#e5e7eb' : '#6b7280'}
                >
                  {node.type.replace('_', ' ')}
                </text>
                {/* Connector ports */}
                <circle
                  cx={0}
                  cy={NODE_HEIGHT / 2}
                  r={connectorRadius}
                  fill={isConnecting ? '#ef4444' : '#d1d5db'}
                  stroke={color}
                  strokeWidth={1.5}
                  style={{ cursor: 'crosshair' }}
                />
                <circle
                  cx={NODE_WIDTH}
                  cy={NODE_HEIGHT / 2}
                  r={connectorRadius}
                  fill={isConnecting ? '#22c55e' : '#d1d5db'}
                  stroke={color}
                  strokeWidth={1.5}
                  style={{ cursor: 'crosshair' }}
                />
              </g>
            )
          })}
        </g>
      </svg>

      {/* Minimap */}
      <div
        className="minimap"
        style={{
          position: 'absolute',
          right: 12,
          bottom: 12,
          width: MINIMAP_WIDTH,
          height: MINIMAP_HEIGHT,
          background: 'rgba(255,255,255,0.95)',
          border: '1px solid #d1d5db',
          borderRadius: 6,
          overflow: 'hidden',
          boxShadow: '0 2px 8px rgba(0,0,0,0.1)',
        }}
      >
        <svg width={MINIMAP_WIDTH} height={MINIMAP_HEIGHT}>
          {/* Minimap nodes */}
          {nodes.map((node) => {
            const x = (node.position.x - minimapNodes.minX + 20) * MINIMAP_SCALE
            const y = (node.position.y - minimapNodes.minY + 20) * MINIMAP_SCALE
            return (
              <rect
                key={node.id}
                x={x}
                y={y}
                width={NODE_WIDTH * MINIMAP_SCALE}
                height={NODE_HEIGHT * MINIMAP_SCALE}
                rx={2}
                fill={getNodeColor(node.type)}
                opacity={0.7}
              />
            )
          })}
          {/* Minimap edges */}
          {edges.map((edge) => {
            const source = nodes.find((n) => n.id === edge.sourceId)
            const target = nodes.find((n) => n.id === edge.targetId)
            if (!source || !target) return null
            const x1 = (source.position.x - minimapNodes.minX + 20) * MINIMAP_SCALE + NODE_WIDTH * MINIMAP_SCALE
            const y1 = (source.position.y - minimapNodes.minY + 20) * MINIMAP_SCALE + NODE_HEIGHT * MINIMAP_SCALE / 2
            const x2 = (target.position.x - minimapNodes.minX + 20) * MINIMAP_SCALE
            const y2 = (target.position.y - minimapNodes.minY + 20) * MINIMAP_SCALE + NODE_HEIGHT * MINIMAP_SCALE / 2
            return (
              <line
                key={edge.id}
                x1={x1}
                y1={y1}
                x2={x2}
                y2={y2}
                stroke="#9ca3af"
                strokeWidth={0.5}
              />
            )
          })}
          {/* Visible area indicator */}
          <rect
            x={visibleArea.x}
            y={visibleArea.y}
            width={Math.max(visibleArea.w, 4)}
            height={Math.max(visibleArea.h, 4)}
            fill="none"
            stroke="#3b82f6"
            strokeWidth={1}
            strokeDasharray="3,2"
            rx={2}
          />
        </svg>
      </div>

      {/* Zoom controls */}
      <div
        className="zoom-controls"
        style={{
          position: 'absolute',
          left: 12,
          bottom: 12,
          display: 'flex',
          flexDirection: 'column',
          gap: 4,
        }}
      >
        <button
          onClick={() => setZoomLevel(Math.min(2, zoomLevel * 1.2))}
          style={{ padding: '4px 10px', borderRadius: 4, border: '1px solid #d1d5db', background: '#fff', cursor: 'pointer', fontSize: 16 }}
          title="放大"
        >
          +
        </button>
        <button
          onClick={() => setZoomLevel(Math.max(0.5, zoomLevel * 0.8))}
          style={{ padding: '4px 10px', borderRadius: 4, border: '1px solid #d1d5db', background: '#fff', cursor: 'pointer', fontSize: 16 }}
          title="缩小"
        >
          −
        </button>
        <button
          onClick={() => { setZoomLevel(1); setCanvasPosition({ x: 0, y: 0 }) }}
          style={{ padding: '4px 10px', borderRadius: 4, border: '1px solid #d1d5db', background: '#fff', cursor: 'pointer', fontSize: 11 }}
          title="重置视图"
        >
          ⟲
        </button>
        <div style={{ padding: '4px 6px', fontSize: 11, color: '#6b7280', background: '#fff', borderRadius: 4, border: '1px solid #d1d5db', textAlign: 'center' }}>
          {Math.round(zoomLevel * 100)}%
        </div>
      </div>

      {/* Legend */}
      <div
        style={{
          position: 'absolute',
          left: 12,
          top: 12,
          background: 'rgba(255,255,255,0.95)',
          border: '1px solid #d1d5db',
          borderRadius: 6,
          padding: '8px 12px',
          fontSize: 11,
          boxShadow: '0 2px 8px rgba(0,0,0,0.08)',
        }}
      >
        <div style={{ fontWeight: 600, marginBottom: 6, color: '#374151' }}>节点类型</div>
        {[
          { type: 'drug_condition', label: '药品条件' },
          { type: 'diagnosis_condition', label: '诊断条件' },
          { type: 'age_condition', label: '年龄条件' },
          { type: 'gender_condition', label: '性别条件' },
          { type: 'combination', label: '组合条件' },
        ].map(({ type, label }) => (
          <div key={type} style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 3 }}>
            <div style={{ width: 10, height: 10, borderRadius: 2, background: getNodeColor(type), flexShrink: 0 }} />
            <span style={{ color: '#4b5563' }}>{label}</span>
          </div>
        ))}
        <div style={{ fontWeight: 600, marginTop: 8, marginBottom: 6, color: '#374151' }}>边类型</div>
        {[
          { type: 'requires', label: '需要' },
          { type: 'conflicts', label: '互斥' },
          { type: 'implies', label: '蕴含' },
          { type: 'depends_on', label: '依赖' },
        ].map(({ type, label }) => (
          <div key={type} style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 3 }}>
            <div style={{ width: 14, height: 2, background: getEdgeColor(type), flexShrink: 0 }} />
            <span style={{ color: '#4b5563' }}>{label}</span>
          </div>
        ))}
      </div>
    </div>
  )
}