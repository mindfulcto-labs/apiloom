"use client"

import { useCallback, useRef } from "react"
import {
  ReactFlow,
  MiniMap,
  Controls,
  Background,
  BackgroundVariant,
  useNodesState,
  useEdgesState,
  addEdge,
  useReactFlow,
  ReactFlowProvider,
  type Connection,
  type Edge,
  type Node,
  type NodeTypes,
} from "@xyflow/react"
import "@xyflow/react/dist/style.css"

import { ApiNode } from "./api-node"
import type { ApiNodeData } from "./api-node"
import { CanvasToolbar } from "./canvas-toolbar"
import { NODE_TYPE_CONFIG, EDGE_STYLES } from "./node-types"
import type { ApiNodeType } from "./node-types"

const nodeTypes: NodeTypes = {
  apiNode: ApiNode,
}

// Sample flow: Client -> Gateway -> Auth Plugin -> Route -> Backend
const initialNodes: Node<ApiNodeData>[] = [
  {
    id: "client-1",
    type: "apiNode",
    position: { x: 50, y: 200 },
    data: {
      label: "Web Client",
      nodeType: "client",
      status: "healthy",
      config: { protocol: "HTTPS", userAgent: "browser" },
    },
  },
  {
    id: "gateway-1",
    type: "apiNode",
    position: { x: 280, y: 200 },
    data: {
      label: "API Gateway",
      nodeType: "gateway",
      status: "healthy",
      config: { maxConnections: 1000, rateLimitRps: 500 },
    },
  },
  {
    id: "plugin-auth",
    type: "apiNode",
    position: { x: 510, y: 100 },
    data: {
      label: "JWT Auth",
      nodeType: "plugin",
      status: "healthy",
      config: { type: "jwt", issuer: "apiloom", algorithm: "RS256" },
    },
  },
  {
    id: "plugin-rate",
    type: "apiNode",
    position: { x: 510, y: 300 },
    data: {
      label: "Rate Limiter",
      nodeType: "middleware",
      status: "healthy",
      config: { windowMs: 60000, maxRequests: 100 },
    },
  },
  {
    id: "route-1",
    type: "apiNode",
    position: { x: 740, y: 200 },
    data: {
      label: "/api/v1/users",
      nodeType: "route",
      status: "healthy",
      config: { method: "GET", path: "/api/v1/users" },
    },
  },
  {
    id: "backend-1",
    type: "apiNode",
    position: { x: 970, y: 200 },
    data: {
      label: "User Service",
      nodeType: "backend",
      status: "healthy",
      config: { url: "https://users.internal:8080", timeout: 5000 },
    },
  },
]

const initialEdges: Edge[] = [
  {
    id: "e-client-gw",
    source: "client-1",
    target: "gateway-1",
    animated: true,
    style: EDGE_STYLES.default,
  },
  {
    id: "e-gw-auth",
    source: "gateway-1",
    target: "plugin-auth",
    animated: true,
    style: EDGE_STYLES.default,
  },
  {
    id: "e-gw-rate",
    source: "gateway-1",
    target: "plugin-rate",
    animated: true,
    style: EDGE_STYLES.default,
  },
  {
    id: "e-auth-route",
    source: "plugin-auth",
    target: "route-1",
    animated: true,
    style: EDGE_STYLES.default,
  },
  {
    id: "e-rate-route",
    source: "plugin-rate",
    target: "route-1",
    animated: true,
    style: EDGE_STYLES.default,
  },
  {
    id: "e-route-backend",
    source: "route-1",
    target: "backend-1",
    animated: true,
    style: EDGE_STYLES.active,
  },
]

let nodeId = 100

function getNextId() {
  return `node-${++nodeId}`
}

type FlowCanvasProps = {
  onNodeSelect: (nodeId: string | null, data: ApiNodeData | null) => void
}

function FlowCanvasInner({ onNodeSelect }: FlowCanvasProps) {
  const reactFlowWrapper = useRef<HTMLDivElement>(null)
  const [nodes, setNodes, onNodesChange] = useNodesState(initialNodes)
  const [edges, setEdges, onEdgesChange] = useEdgesState(initialEdges)
  const { screenToFlowPosition, zoomIn, zoomOut, fitView } = useReactFlow()

  const onConnect = useCallback(
    (params: Connection) => {
      setEdges((eds) =>
        addEdge(
          { ...params, animated: true, style: EDGE_STYLES.default },
          eds,
        ),
      )
    },
    [setEdges],
  )

  const onDragOver = useCallback((event: React.DragEvent) => {
    event.preventDefault()
    event.dataTransfer.dropEffect = "move"
  }, [])

  const onDrop = useCallback(
    (event: React.DragEvent) => {
      event.preventDefault()

      const type = event.dataTransfer.getData(
        "application/reactflow",
      ) as ApiNodeType
      if (!type || !NODE_TYPE_CONFIG[type]) return

      const position = screenToFlowPosition({
        x: event.clientX,
        y: event.clientY,
      })

      const config = NODE_TYPE_CONFIG[type]
      const newNode: Node<ApiNodeData> = {
        id: getNextId(),
        type: "apiNode",
        position,
        data: {
          label: config.defaultData.label,
          nodeType: type,
          status: config.defaultData.status,
          config: { ...config.defaultData.config },
        },
      }

      setNodes((nds) => [...nds, newNode])
    },
    [screenToFlowPosition, setNodes],
  )

  const onNodeClick = useCallback(
    (_: React.MouseEvent, node: Node) => {
      const data = node.data as ApiNodeData
      onNodeSelect(node.id, data)
    },
    [onNodeSelect],
  )

  const onPaneClick = useCallback(() => {
    onNodeSelect(null, null)
  }, [onNodeSelect])

  return (
    <div className="flex flex-col h-full">
      <CanvasToolbar
        onFitView={() => fitView({ padding: 0.2 })}
        onZoomIn={() => zoomIn()}
        onZoomOut={() => zoomOut()}
      />
      <div ref={reactFlowWrapper} className="flex-1">
        <ReactFlow
          nodes={nodes}
          edges={edges}
          onNodesChange={onNodesChange}
          onEdgesChange={onEdgesChange}
          onConnect={onConnect}
          onDrop={onDrop}
          onDragOver={onDragOver}
          onNodeClick={onNodeClick}
          onPaneClick={onPaneClick}
          nodeTypes={nodeTypes}
          fitView
          fitViewOptions={{ padding: 0.2 }}
          defaultEdgeOptions={{
            animated: true,
            style: EDGE_STYLES.default,
          }}
          className="bg-background"
        >
          <Controls
            position="bottom-left"
            showInteractive={false}
            className="!bg-card !border !shadow-sm [&>button]:!bg-card [&>button]:!border-border [&>button]:!text-foreground"
          />
          <MiniMap
            position="bottom-right"
            className="!bg-card !border !shadow-sm"
            nodeColor="#94a3b8"
            maskColor="rgba(0,0,0,0.1)"
          />
          <Background
            variant={BackgroundVariant.Dots}
            gap={20}
            size={1}
            color="#94a3b8"
            className="opacity-30"
          />
        </ReactFlow>
      </div>
    </div>
  )
}

export function FlowCanvas(props: FlowCanvasProps) {
  return (
    <ReactFlowProvider>
      <FlowCanvasInner {...props} />
    </ReactFlowProvider>
  )
}
