"use client";

import { memo } from "react";
import { Handle, Position } from "reactflow";
import { motion } from "framer-motion";
import {
  Lock, CheckCircle, XCircle, Play,
  SkipForward, Star, Swords, BookOpen, AlertTriangle,
} from "lucide-react";
import type { MapNode, NodeStatus, NodeType } from "@/lib/types";
import { clsx } from "clsx";

interface Props {
  data: MapNode;
  selected: boolean;
}

const STATUS_RING: Record<NodeStatus, string> = {
  locked:      "border-gray-600",
  available:   "border-blue-500",
  in_progress: "border-amber-400",
  completed:   "border-emerald-500",
  failed:      "border-red-500",
  skipped:     "border-purple-500",
};

const STATUS_BG: Record<NodeStatus, string> = {
  locked:      "bg-gray-800/80",
  available:   "bg-blue-950/80",
  in_progress: "bg-amber-950/80",
  completed:   "bg-emerald-950/80",
  failed:      "bg-red-950/80",
  skipped:     "bg-purple-950/80",
};

const STATUS_TEXT: Record<NodeStatus, string> = {
  locked:      "text-gray-500",
  available:   "text-blue-300",
  in_progress: "text-amber-300",
  completed:   "text-emerald-300",
  failed:      "text-red-400",
  skipped:     "text-purple-400",
};

const STATUS_ICON: Record<NodeStatus, typeof Lock> = {
  locked:      Lock,
  available:   Play,
  in_progress: BookOpen,
  completed:   CheckCircle,
  failed:      XCircle,
  skipped:     SkipForward,
};

// Node type → icon (shown in top-right badge)
const TYPE_ICON: Partial<Record<NodeType, typeof Star>> = {
  milestone:  Star,
  assessment: AlertTriangle,
  boss:       Swords,
};

const DIFF_BADGE: Record<string, string> = {
  easy:   "bg-green-900/70 text-green-300",
  medium: "bg-yellow-900/70 text-yellow-300",
  hard:   "bg-red-900/70 text-red-300",
};

export const JourneyNodeComponent = memo(({ data }: Props) => {
  const ring    = STATUS_RING[data.status] ?? STATUS_RING.locked;
  const bg      = STATUS_BG[data.status]   ?? STATUS_BG.locked;
  const textCol = STATUS_TEXT[data.status] ?? STATUS_TEXT.locked;
  const Icon    = STATUS_ICON[data.status] ?? Lock;
  const TypeIcon = TYPE_ICON[data.type];

  const isActive    = data.status === "available" || data.status === "in_progress";
  const isCompleted = data.status === "completed";
  const isLocked    = data.status === "locked";

  return (
    <>
      <Handle
        type="target"
        position={Position.Top}
        className="!bg-gray-500 !border-gray-600 !w-2 !h-2"
      />

      <motion.div
        initial={{ scale: 0.7, opacity: 0 }}
        animate={{ scale: 1, opacity: 1 }}
        transition={{ type: "spring", stiffness: 260, damping: 22 }}
        className={clsx(
          "relative w-44 border-2 rounded-2xl p-3 select-none",
          "transition-all duration-200 backdrop-blur-sm",
          bg, ring,
          isLocked ? "opacity-60 cursor-not-allowed" : "cursor-pointer hover:scale-105 hover:shadow-xl",
          isActive && "shadow-lg",
          isCompleted && "opacity-90",
        )}
      >
        {/* Pulse ring for active nodes */}
        {isActive && (
          <motion.div
            className={clsx(
              "absolute -inset-1 rounded-2xl border-2 pointer-events-none",
              data.status === "available"   && "border-blue-400",
              data.status === "in_progress" && "border-amber-400",
            )}
            animate={{ opacity: [0.7, 0.1, 0.7], scale: [1, 1.04, 1] }}
            transition={{ repeat: Infinity, duration: 2.2, ease: "easeInOut" }}
          />
        )}

        {/* Type badge (top-right) */}
        {TypeIcon && (
          <div className="absolute -top-2 -right-2 w-5 h-5 bg-gray-800 border border-gray-600
                          rounded-full flex items-center justify-center">
            <TypeIcon className="w-3 h-3 text-gray-300" />
          </div>
        )}

        {/* Status row */}
        <div className="flex items-center gap-1.5 mb-2">
          <Icon className={clsx("w-3.5 h-3.5 shrink-0", textCol)} />
          <span className={clsx("text-xs font-semibold uppercase tracking-wide", textCol)}>
            {data.status.replace("_", " ")}
          </span>
        </div>

        {/* Title */}
        <p className="text-gray-100 text-xs font-semibold leading-snug line-clamp-2 mb-2.5 min-h-[2.5rem]">
          {data.title}
        </p>

        {/* Footer: difficulty + XP */}
        <div className="flex items-center justify-between gap-1">
          <span className={clsx("text-xs px-1.5 py-0.5 rounded font-medium", DIFF_BADGE[data.difficulty])}>
            {data.difficulty}
          </span>
          <span className="text-yellow-400 text-xs font-bold">+{data.rewards.xp} XP</span>
        </div>
      </motion.div>

      <Handle
        type="source"
        position={Position.Bottom}
        className="!bg-gray-500 !border-gray-600 !w-2 !h-2"
      />
    </>
  );
});

JourneyNodeComponent.displayName = "JourneyNodeComponent";
