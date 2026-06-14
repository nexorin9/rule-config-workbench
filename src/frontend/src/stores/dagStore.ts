import { create } from 'zustand'

interface Position {
  x: number
  y: number
}

interface DagNode {
  id: string
  type: string
  label: string
  position: Position
}

interface DagEdge {
  id: string
  sourceId: string
  targetId: string
  relationType: string
}

interface DagState {
  nodes: DagNode[]
  edges: DagEdge[]
  selectedNode: DagNode | null
  canvasPosition: Position
  zoomLevel: number
  setNodes: (nodes: DagNode[]) => void
  setEdges: (edges: DagEdge[]) => void
  addNode: (node: DagNode) => void
  removeNode: (nodeId: string) => void
  updateNodePosition: (nodeId: string, position: Position) => void
  setSelectedNode: (node: DagNode | null) => void
  setCanvasPosition: (position: Position) => void
  setZoomLevel: (level: number) => void
}

export const useDagStore = create<DagState>((set) => ({
  nodes: [],
  edges: [],
  selectedNode: null,
  canvasPosition: { x: 0, y: 0 },
  zoomLevel: 1,

  setNodes: (nodes) => set({ nodes }),
  setEdges: (edges) => set({ edges }),

  addNode: (node) =>
    set((state) => ({ nodes: [...state.nodes, node] })),

  removeNode: (nodeId) =>
    set((state) => ({
      nodes: state.nodes.filter((n) => n.id !== nodeId),
      edges: state.edges.filter(
        (e) => e.sourceId !== nodeId && e.targetId !== nodeId
      ),
    })),

  updateNodePosition: (nodeId, position) =>
    set((state) => ({
      nodes: state.nodes.map((n) =>
        n.id === nodeId ? { ...n, position } : n
      ),
    })),

  setSelectedNode: (node) => set({ selectedNode: node }),

  setCanvasPosition: (position) => set({ canvasPosition: position }),

  setZoomLevel: (level) => set({ zoomLevel: Math.max(0.5, Math.min(2, level)) }),
}))