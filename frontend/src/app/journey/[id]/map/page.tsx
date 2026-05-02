"use client";

import { useCallback, useEffect, useMemo } from "react";
import ReactFlow, {
  Background,
  Controls,
  MiniMap,
  useNodesState,
  useEdgesState,
  type Node,
  type Edge,
  BackgroundVariant,
} from "reactflow";
import "reactflow/dist/style.css";
import { useParams, useRouter } from "next/navigation";
import { useJourneyMap, useJourney } from "@/lib/hooks";
import type { MapNode, JourneyTheme } from "@/lib/types";
import { JourneyNodeComponent } from "@/components/journey-map/JourneyNode";
import { MapSkeleton } from "@/components/journey-map/MapSkeleton";
import { ThemeBackground } from "@/components/journey-map/ThemeBackground";
import { MapHUD } from "@/components/journey-map/MapHUD";
import { MapEmptyState } from "@/components/journey-map/MapEmptyState";

// nodeTypes MUST be defined outside the component.
// Defining inside causes React Flow to re-register on every render → blank canvas.
const NODE_TYPES = { journeyNode: JourneyNodeComponent };

const THEME_GRADIENTS: Record<JourneyTheme, string> = {
  rainforest:   "from-green-950 via-green-900 to-emerald-950",
  desert:       "from-amber-950 via-orange-900 to-yellow-950",
  ice_mountain: "from-blue-950 via-cyan-900 to-sky-950",
  space:        "from-gray-950 via-indigo-950 to-slate-950",
};

function toFlowNode(n: MapNode): Node {
  return {
    id:        n.id,
    type:      "journeyNode",
    position:  { x: n.position_x, y: n.position_y },
    data:      { ...n },
    draggable: false,
    selectable: n.status !== "locked",
  };
}

function toFlowEdge(e: { from: string; to: string; type: string }, idx: number): Edge {
  const stroke: Record<string, string> = {
    reinforcement: "#ef4444",
    challenge:     "#f59e0b",
    default:       "#4b5563",
  };
  return {
    id:       `e-${idx}`,
    source:   e.from,
    target:   e.to,
    animated: e.type !== "default",
    style:    { stroke: stroke[e.type] ?? stroke.default, strokeWidth: 2 },
    type:     "smoothstep",
  };
}

export default function JourneyMapPage() {
  const { id } = useParams<{ id: string }>();
  const router  = useRouter();

  const { data: map,     isLoading: mapLoading, error: mapError } = useJourneyMap(id);
  const { data: journey }                                          = useJourney(id);

  const [rfNodes, setRfNodes, onNodesChange] = useNodesState([]);
  const [rfEdges, setRfEdges, onEdgesChange] = useEdgesState([]);

  useEffect(() => {
    if (!map) return;
    const nodes = Array.isArray(map.nodes) ? map.nodes : [];
    const edges = Array.isArray(map.edges) ? map.edges : [];
    setRfNodes(nodes.map(toFlowNode));
    setRfEdges(edges.map(toFlowEdge));
  }, [map]);

  // The node the user should work on next:
  // prefer today's scheduled active_node_id, fall back to first available node.
  const targetNode = useMemo<MapNode | undefined>(() => {
    if (!map?.nodes?.length) return undefined;
    if (map.active_node_id) {
      const found = map.nodes.find((n) => n.id === map.active_node_id);
      if (found) return found;
    }
    return map.nodes.find((n) => n.status === "available");
  }, [map]);

  const onNodeClick = useCallback(
    (_: React.MouseEvent, node: Node) => {
      const data = node.data as MapNode;
      if (data.status === "locked") return;
      router.push(`/journey/${id}/learn/${node.id}`);
    },
    [id, router],
  );

  if (mapLoading) return <MapSkeleton />;

  if (mapError) {
    return (
      <div className="h-screen w-screen bg-gray-950 flex flex-col items-center justify-center gap-4">
        <p className="text-red-400 text-lg font-medium">Failed to load your map.</p>
        <button className="btn-secondary" onClick={() => window.location.reload()}>
          Retry
        </button>
      </div>
    );
  }

  const hasNodes = map && Array.isArray(map.nodes) && map.nodes.length > 0;
  if (!hasNodes) return <MapEmptyState journeyId={id} />;

  const theme: JourneyTheme = (journey?.theme as JourneyTheme) ?? "space";

  return (
    <div className={`h-screen w-screen bg-gradient-to-br ${THEME_GRADIENTS[theme]} relative overflow-hidden`}>
      <ThemeBackground theme={theme} />

      {/* Overlay: back btn, streak/XP, "Start today's lesson" bar */}
      <MapHUD journeyId={id} targetNode={targetNode} journey={journey} />

      <ReactFlow
        nodes={rfNodes}
        edges={rfEdges}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        nodeTypes={NODE_TYPES}
        onNodeClick={onNodeClick}
        fitView
        fitViewOptions={{ padding: 0.25, minZoom: 0.25 }}
        minZoom={0.15}
        maxZoom={2}
        proOptions={{ hideAttribution: true }}
        style={{ paddingTop: 72 }}
      >
        <Background variant={BackgroundVariant.Dots} gap={28} size={1.2} color="rgba(255,255,255,0.06)" />
        <Controls
          className="!bg-gray-900/80 !border-gray-700"
          showInteractive={false}
          position="bottom-left"
          style={{ bottom: 90 }}
        />
        <MiniMap
          nodeColor={(n) => {
            const c: Record<string, string> = {
              locked: "#4b5563", available: "#3b82f6", in_progress: "#f59e0b",
              completed: "#10b981", failed: "#ef4444", skipped: "#8b5cf6",
            };
            return c[(n.data as MapNode)?.status] ?? "#4b5563";
          }}
          className="!bg-gray-900/80 !border-gray-700"
          maskColor="rgba(0,0,0,0.6)"
          position="bottom-right"
          style={{ bottom: 90 }}
        />
      </ReactFlow>
    </div>
  );
}
