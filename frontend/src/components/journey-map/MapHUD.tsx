"use client";

import { Flame, Zap, ArrowLeft, Map } from "lucide-react";
import Link from "next/link";
import { useGamification } from "@/lib/hooks";
import type { MapNode } from "@/lib/types";
import { motion, AnimatePresence } from "framer-motion";

interface Props {
  journeyId: string;
  activeNode?: MapNode;
}

export function MapHUD({ journeyId, activeNode }: Props) {
  const { data: gami } = useGamification();

  return (
    <div className="absolute inset-0 pointer-events-none z-10">
      {/* Top bar */}
      <div className="absolute top-4 left-4 right-4 flex items-start justify-between pointer-events-auto">
        {/* Back button */}
        <Link href="/dashboard" className="btn-secondary flex items-center gap-2 text-sm py-1.5">
          <ArrowLeft className="w-4 h-4" />
          Dashboard
        </Link>

        {/* XP + Streak */}
        {gami && (
          <div className="flex items-center gap-3">
            <div className="card !p-2 flex items-center gap-1.5 text-sm">
              <Flame className="w-4 h-4 text-orange-400" />
              <span className="font-bold text-orange-300">{gami.streak_days}</span>
              <span className="text-gray-400 text-xs">streak</span>
            </div>
            <div className="card !p-2 flex items-center gap-1.5 text-sm">
              <Zap className="w-4 h-4 text-yellow-400" />
              <span className="font-bold text-yellow-300">{gami.xp_total.toLocaleString()}</span>
              <span className="text-gray-400 text-xs">XP</span>
            </div>
            <div className="card !p-2 flex items-center gap-1 text-sm">
              <span className="text-gray-400 text-xs">Lv.</span>
              <span className="font-bold text-brand-400">{gami.level}</span>
            </div>
          </div>
        )}
      </div>

      {/* Active node CTA — bottom center */}
      <AnimatePresence>
        {activeNode && (
          <motion.div
            initial={{ y: 80, opacity: 0 }}
            animate={{ y: 0, opacity: 1 }}
            exit={{ y: 80, opacity: 0 }}
            className="absolute bottom-6 left-1/2 -translate-x-1/2 pointer-events-auto"
          >
            <Link
              href={`/journey/${journeyId}/learn/${activeNode.id}`}
              className="flex items-center gap-3 bg-brand-600 hover:bg-brand-700 text-white
                         font-semibold px-6 py-3 rounded-full shadow-lg shadow-brand-500/30
                         transition-all duration-200 hover:scale-105"
            >
              <Map className="w-4 h-4" />
              Continue: {activeNode.title}
            </Link>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
}
