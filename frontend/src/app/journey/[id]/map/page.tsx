"use client";

import { useCallback, useEffect } from "react";
import ReactFlow, {
  Background, Controls, MiniMap,
  useNodesState, useEdgesState, addEdge,
  type Node, type Edge, type Connection,
  BackgroundVariant,
} from "reactflow";
import "reactflow/dist/style.css";
import { useParams, useRouter } from "next/navigation";
import { useJourneyMap } from "@/lib/hooks";
import type { MapNode, JourneyTheme } from "@/lib/types";
import { JourneyNodeComponent } from "@/components/journey-map/JourneyNode";
import { MapSkeleton } from "@/components/journey-map/MapSkeleton";
import { ThemeBackground } from "@/components/journey-map/ThemeBackground";
import { MapHUD } from "@/components/journey-map/MapHUD";

const nodeTypes = { journeyNode: JourneyNodeComponent };

const themeColors: Record<JourneyTheme, string> = {
  rainforest:   "from-green-950 to-green-900",
  desert:       "from-amber-950 to-orange-900",
  ice_mountain: "from-blue-950 to-cyan-900",
  space:        "from-gray-950 to-indigo-950",
};

function toFlowNode(n: MapNode): Node {
  return {
    id: n.id,
    type: "journeyNode",
    position: { x: n.position_x, y: n.position_y },
    data: { ...n },
    draggable: false,
  };
}

function toFlowEdge(e: { from: string; to: string; type: string }, idx: number): Edge {
  const styles: Record<string, string> = {
    reinforcement: "#ef4444",
    challenge:     "#f59e0b",
    default:       "#374151",
  };
  return {
    id:       `e${idx}`,
    source:   e.from,
    target:   e.to,
    animated: e.type !== "default",
    style:    { stroke: styles[e.type] ?? styles.default },
  };
}

export default function JourneyMapPage() {
  const { id } = useParams<{ id: string }>();
  const router  = useRouter();
  const { data: map, isLoading, error } = useJourneyMap(id);

  const [rfNodes, setRfNodes, onNodesChange] = useNodesState([]);
  const [rfEdges, setRfEdges, onEdgesChange] = useEdgesState([]);

  useEffect(() => {
    if (!map) return;
    setRfNodes(map.nodes.map(toFlowNode));
    setRfEdges(map.edges.map(toFlowEdge));
  }, [map]);

  const onNodeClick = useCallback((_: React.MouseEvent, node: Node) => {
    const data = node.data as MapNode;
    if (data.status === "locked") return;
    if (data.status === "available" || data.status === "in_progress") {
      router.push(`/journey/${id}/learn/${node.id}`);
    }
  }, [id, router]);

  if (isLoading) return <MapSkeleton />;
  if (error)     return <div className="text-red-400 p-8">Failed to load map. Please refresh.</div>;
  if (!map)      return null;

  // Journey theme is on the journey object; default to space
  const theme: JourneyTheme = "space";
  const bgGradient = themeColors[theme];

  const activeNode = map.nodes.find((n) => n.id === map.active_node_id);

  return (
    <div className={`h-screen w-screen bg-gradient-to-br ${bgGradient} relative`}>
      <ThemeBackground theme={theme} />
      <MapHUD journeyId={id} activeNode={activeNode} />

      <ReactFlow
        nodes={rfNodes}
        edges={rfEdges}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        nodeTypes={nodeTypes}
        onNodeClick={onNodeClick}
        fitView
        fitViewOptions={{ padding: 0.2 }}
        minZoom={0.3}
        maxZoom={1.5}
        proOptions={{ hideAttribution: true }}
      >
        <Background
          variant={BackgroundVariant.Dots}
          gap={24}
          size={1}
          color="rgba(255,255,255,0.05)"
        />
        <Controls
          className="!bg-gray-900 !border-gray-700"
          showInteractive={false}
        />
        <MiniMap
          nodeColor={(n) => {
            const statusColors: Record<string, string> = {
              locked:      "#6b7280",
              available:   "#3b82f6",
              in_progress: "#f59e0b",
              completed:   "#10b981",
              failed:      "#ef4444",
              skipped:     "#8b5cf6",
            };
            return statusColors[(n.data as MapNode).status] ?? "#6b7280";
          }}
          className="!bg-gray-900 !border-gray-700"
          maskColor="rgba(0,0,0,0.5)"
        />
      </ReactFlow>
    </div>
  );
}
