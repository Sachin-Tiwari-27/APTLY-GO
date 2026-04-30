"use client";

import { memo } from "react";
import { Handle, Position } from "reactflow";
import { motion } from "framer-motion";
import { Lock, CheckCircle, XCircle, Play, SkipForward, Star, Swords, AlertTriangle, BookOpen } from "lucide-react";
import type { MapNode, NodeStatus, NodeType } from "@/lib/types";
import { clsx } from "clsx";

interface Props {
  data: MapNode;
  selected: boolean;
}

// Status → visual config
const statusConfig: Record<NodeStatus, { ring: string; bg: string; text: string; icon: typeof Lock }> = {
  locked:      { ring: "border-gray-600",  bg: "bg-gray-800",   text: "text-gray-500",  icon: Lock },
  available:   { ring: "border-blue-500",  bg: "bg-blue-950",   text: "text-blue-300",  icon: Play },
  in_progress: { ring: "border-amber-400", bg: "bg-amber-950",  text: "text-amber-300", icon: BookOpen },
  completed:   { ring: "border-emerald-500", bg: "bg-emerald-950", text: "text-emerald-300", icon: CheckCircle },
  failed:      { ring: "border-red-500",   bg: "bg-red-950",    text: "text-red-400",   icon: XCircle },
  skipped:     { ring: "border-purple-500", bg: "bg-purple-950", text: "text-purple-400", icon: SkipForward },
};

// Node type → shape hint
const typeConfig: Record<NodeType, { shape: string; icon: typeof Star }> = {
  topic:      { shape: "rounded-xl",    icon: BookOpen },
  assessment: { shape: "rotate-45",     icon: AlertTriangle },
  milestone:  { shape: "rounded-full",  icon: Star },
  event:      { shape: "rounded-lg",    icon: Star },
  boss:       { shape: "rounded-lg",    icon: Swords },
};

const difficultyBadge: Record<string, string> = {
  easy:   "bg-green-900 text-green-300",
  medium: "bg-yellow-900 text-yellow-300",
  hard:   "bg-red-900 text-red-300",
};

export const JourneyNodeComponent = memo(({ data }: Props) => {
  const sc  = statusConfig[data.status] ?? statusConfig.locked;
  const tc  = typeConfig[data.type] ?? typeConfig.topic;
  const Icon = sc.icon;

  const isActive    = data.status === "available" || data.status === "in_progress";
  const isCompleted = data.status === "completed";

  return (
    <>
      <Handle type="target" position={Position.Top} className="!bg-gray-600 !w-2 !h-2" />

      <motion.div
        initial={{ scale: 0.8, opacity: 0 }}
        animate={{ scale: 1, opacity: 1 }}
        transition={{ type: "spring", stiffness: 200, damping: 20 }}
        className={clsx(
          "relative w-40 border-2 p-3 cursor-pointer select-none",
          "transition-all duration-200 hover:scale-105 hover:shadow-lg",
          sc.bg, sc.ring, tc.shape,
          isActive && "animate-glow shadow-lg shadow-blue-500/20",
          isCompleted && "shadow-emerald-500/10",
        )}
      >
        {/* Active pulse ring */}
        {isActive && (
          <motion.div
            className="absolute -inset-1 rounded-xl border-2 border-blue-400 opacity-60"
            animate={{ scale: [1, 1.08, 1], opacity: [0.6, 0.2, 0.6] }}
            transition={{ repeat: Infinity, duration: 2 }}
          />
        )}

        {/* Header row */}
        <div className="flex items-center gap-2 mb-1.5">
          <Icon className={clsx("w-4 h-4 flex-shrink-0", sc.text)} />
          <span className={clsx("text-xs font-semibold uppercase tracking-wide", sc.text)}>
            {data.type}
          </span>
        </div>

        {/* Title */}
        <p className="text-gray-100 text-xs font-medium leading-snug line-clamp-2 mb-2">
          {data.title}
        </p>

        {/* Footer */}
        <div className="flex items-center justify-between">
          <span className={clsx("badge text-xs", difficultyBadge[data.difficulty])}>
            {data.difficulty}
          </span>
          <span className="text-yellow-400 text-xs font-bold">+{data.rewards.xp} XP</span>
        </div>
      </motion.div>

      <Handle type="source" position={Position.Bottom} className="!bg-gray-600 !w-2 !h-2" />
    </>
  );
});

JourneyNodeComponent.displayName = "JourneyNodeComponent";
