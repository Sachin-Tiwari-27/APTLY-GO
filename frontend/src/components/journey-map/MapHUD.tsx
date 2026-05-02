"use client";

import { Flame, Zap, ArrowLeft, BookOpen, Lock, CheckCircle, Play } from "lucide-react";
import Link from "next/link";
import { useGamification } from "@/lib/hooks";
import type { MapNode, Journey } from "@/lib/types";
import { motion, AnimatePresence } from "framer-motion";
import { clsx } from "clsx";

interface Props {
  journeyId: string;
  targetNode?: MapNode;   // node the user should work on (available or in_progress)
  journey?:   Journey;
}

const statusLabel: Record<string, string> = {
  available:   "Start Lesson",
  in_progress: "Continue Lesson",
  completed:   "Review Lesson",
  failed:      "Retry Lesson",
};

const statusIcon: Record<string, typeof Play> = {
  available:   Play,
  in_progress: BookOpen,
  completed:   CheckCircle,
  failed:      Play,
};

const statusStyle: Record<string, string> = {
  available:   "bg-brand-600 hover:bg-brand-700 shadow-brand-500/30",
  in_progress: "bg-amber-500 hover:bg-amber-600 shadow-amber-500/30",
  completed:   "bg-emerald-600 hover:bg-emerald-700 shadow-emerald-500/30",
  failed:      "bg-red-600 hover:bg-red-700 shadow-red-500/30",
};

export function MapHUD({ journeyId, targetNode, journey }: Props) {
  const { data: gami } = useGamification();

  const canStart = targetNode && targetNode.status !== "locked";
  const ActionIcon = targetNode ? (statusIcon[targetNode.status] ?? Play) : BookOpen;
  const btnLabel   = targetNode ? (statusLabel[targetNode.status] ?? "Open Lesson") : "No lessons available";
  const btnStyle   = targetNode ? (statusStyle[targetNode.status] ?? statusStyle.available) : "";

  return (
    <div className="absolute inset-0 pointer-events-none z-10">

      {/* ── Top bar ─────────────────────────────────────────────────────────── */}
      <div className="absolute top-0 left-0 right-0 h-16 px-4 flex items-center justify-between
                      bg-gradient-to-b from-black/60 to-transparent pointer-events-auto">

        <Link
          href="/dashboard"
          className="flex items-center gap-2 text-sm font-medium text-gray-200
                     hover:text-white transition-colors bg-black/30 hover:bg-black/50
                     px-3 py-1.5 rounded-lg backdrop-blur border border-white/10"
        >
          <ArrowLeft className="w-4 h-4" />
          Dashboard
        </Link>

        {/* Journey title (center) */}
        {journey && (
          <span className="absolute left-1/2 -translate-x-1/2 text-sm font-semibold text-gray-200 
                           bg-black/30 px-3 py-1 rounded-lg backdrop-blur border border-white/10
                           max-w-[260px] truncate hidden sm:block">
            {journey.title}
          </span>
        )}

        {/* Stats */}
        {gami && (
          <div className="flex items-center gap-2">
            <Stat icon={Flame} value={gami.streak_days} label="streak" color="text-orange-400" />
            <Stat icon={Zap}   value={gami.xp_total.toLocaleString()} label="XP" color="text-yellow-400" />
            <div className="flex items-center gap-1 bg-black/30 backdrop-blur border border-white/10
                            rounded-lg px-2.5 py-1.5 text-sm">
              <span className="text-gray-400 text-xs">Lv.</span>
              <span className="font-bold text-brand-300">{gami.level}</span>
            </div>
          </div>
        )}
      </div>

      {/* ── Bottom bar: today's lesson CTA ──────────────────────────────────── */}
      <div className="absolute bottom-0 left-0 right-0 pointer-events-auto
                      bg-gradient-to-t from-black/80 to-transparent px-4 pb-4 pt-10">
        <AnimatePresence mode="wait">
          {canStart ? (
            <motion.div
              key="cta"
              initial={{ y: 40, opacity: 0 }}
              animate={{ y: 0,  opacity: 1 }}
              exit={{    y: 40, opacity: 0 }}
              className="flex flex-col sm:flex-row items-center gap-3 max-w-xl mx-auto"
            >
              {/* Node info chip */}
              <div className="flex-1 bg-black/40 backdrop-blur border border-white/10
                              rounded-xl px-4 py-2.5 flex items-center gap-3 min-w-0">
                <DifficultyDot difficulty={targetNode!.difficulty} />
                <div className="min-w-0">
                  <p className="text-xs text-gray-400 uppercase tracking-wide">Up next</p>
                  <p className="text-sm font-semibold text-white truncate">{targetNode!.title}</p>
                </div>
                <span className="ml-auto text-yellow-400 font-bold text-sm shrink-0">
                  +{targetNode!.rewards.xp} XP
                </span>
              </div>

              {/* Action button */}
              <Link
                href={`/journey/${journeyId}/learn/${targetNode!.id}`}
                className={clsx(
                  "flex items-center gap-2.5 text-white font-bold px-6 py-3 rounded-xl",
                  "shadow-lg transition-all duration-200 hover:scale-105 shrink-0 text-sm",
                  btnStyle,
                )}
              >
                <ActionIcon className="w-4 h-4" />
                {btnLabel}
              </Link>
            </motion.div>
          ) : (
            <motion.div
              key="no-node"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              className="text-center text-gray-500 text-sm pb-2"
            >
              All lessons complete 🎉 — check back tomorrow for new content.
            </motion.div>
          )}
        </AnimatePresence>
      </div>

      {/* ── Legend ──────────────────────────────────────────────────────────── */}
      <div className="absolute top-20 right-3 hidden lg:flex flex-col gap-1.5
                      bg-black/40 backdrop-blur border border-white/10 rounded-xl p-3 pointer-events-auto">
        <p className="text-xs text-gray-500 uppercase tracking-wide mb-1">Legend</p>
        {[
          { color: "bg-gray-500",    label: "Locked" },
          { color: "bg-blue-500",    label: "Available" },
          { color: "bg-amber-400",   label: "In Progress" },
          { color: "bg-emerald-500", label: "Completed" },
          { color: "bg-red-500",     label: "Failed" },
          { color: "bg-purple-500",  label: "Skipped" },
        ].map(({ color, label }) => (
          <div key={label} className="flex items-center gap-2 text-xs text-gray-300">
            <div className={`w-2.5 h-2.5 rounded-full ${color}`} />
            {label}
          </div>
        ))}
      </div>

    </div>
  );
}

// ── helpers ───────────────────────────────────────────────────────────────────

function Stat({ icon: Icon, value, label, color }: {
  icon: typeof Flame; value: string | number; label: string; color: string;
}) {
  return (
    <div className="flex items-center gap-1.5 bg-black/30 backdrop-blur border border-white/10
                    rounded-lg px-2.5 py-1.5 text-sm">
      <Icon className={`w-4 h-4 ${color}`} />
      <span className={`font-bold ${color}`}>{value}</span>
      <span className="text-gray-400 text-xs">{label}</span>
    </div>
  );
}

function DifficultyDot({ difficulty }: { difficulty: string }) {
  const colors: Record<string, string> = {
    easy: "bg-green-400", medium: "bg-yellow-400", hard: "bg-red-400",
  };
  return <div className={`w-2.5 h-2.5 rounded-full shrink-0 ${colors[difficulty] ?? "bg-gray-400"}`} />;
}
