"use client";

import { motion } from "framer-motion";
import { Zap } from "lucide-react";

interface Props { xp: number }

export function XPAnimation({ xp }: Props) {
  return (
    <motion.div
      className="fixed inset-0 pointer-events-none z-50 flex items-center justify-center"
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      exit={{ opacity: 0 }}
    >
      {/* Backdrop flash */}
      <motion.div
        className="absolute inset-0 bg-yellow-500/5"
        initial={{ opacity: 0 }}
        animate={{ opacity: [0, 1, 0] }}
        transition={{ duration: 0.6 }}
      />

      {/* XP badge */}
      <motion.div
        className="relative flex flex-col items-center gap-3"
        initial={{ scale: 0.3, y: 40, opacity: 0 }}
        animate={{ scale: 1, y: 0, opacity: 1 }}
        exit={{ scale: 0.8, y: -40, opacity: 0 }}
        transition={{ type: "spring", stiffness: 300, damping: 20 }}
      >
        <motion.div
          className="text-8xl"
          animate={{ rotate: [0, -10, 10, -5, 5, 0] }}
          transition={{ delay: 0.2, duration: 0.6 }}
        >
          ⚡
        </motion.div>

        <div className="bg-yellow-400 text-gray-900 font-black text-3xl px-8 py-3 rounded-2xl
                        shadow-xl shadow-yellow-400/30 flex items-center gap-2">
          <Zap className="w-7 h-7" />
          +{xp} XP
        </div>

        <motion.p
          className="text-yellow-300 font-semibold text-lg"
          initial={{ opacity: 0, y: 10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.3 }}
        >
          Keep it up! 🔥
        </motion.p>
      </motion.div>
    </motion.div>
  );
}

// ── Trophy event overlay ──────────────────────────────────────────────────────

export function TrophyAnimation() {
  return (
    <motion.div
      className="fixed inset-0 pointer-events-none z-50 flex items-center justify-center"
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      exit={{ opacity: 0 }}
    >
      <motion.div
        className="flex flex-col items-center gap-4"
        initial={{ scale: 0, rotate: -180 }}
        animate={{ scale: 1, rotate: 0 }}
        exit={{ scale: 0, opacity: 0 }}
        transition={{ type: "spring", stiffness: 200, damping: 15 }}
      >
        <span className="text-9xl">🏆</span>
        <div className="bg-amber-400 text-gray-900 font-black text-2xl px-6 py-3 rounded-2xl shadow-xl">
          Perfect Score! 2× XP
        </div>
      </motion.div>
    </motion.div>
  );
}

// ── Storm event overlay ───────────────────────────────────────────────────────

export function StormAnimation() {
  return (
    <motion.div
      className="fixed inset-0 pointer-events-none z-50 flex items-end justify-center pb-20"
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      exit={{ opacity: 0 }}
    >
      <motion.div
        className="flex flex-col items-center gap-3"
        initial={{ y: 80, opacity: 0 }}
        animate={{ y: 0, opacity: 1 }}
        exit={{ y: 80, opacity: 0 }}
      >
        <span className="text-6xl">⛈️</span>
        <div className="bg-gray-800 border border-red-500/50 text-red-300 font-semibold
                        text-lg px-6 py-3 rounded-2xl shadow-xl max-w-sm text-center">
          You missed a day! Streak reset. Vehicle downgraded.
        </div>
      </motion.div>
    </motion.div>
  );
}

// ── Streak fire overlay ───────────────────────────────────────────────────────

export function StreakFireAnimation({ streak }: { streak: number }) {
  return (
    <motion.div
      className="fixed top-20 right-6 pointer-events-none z-50"
      initial={{ x: 80, opacity: 0 }}
      animate={{ x: 0, opacity: 1 }}
      exit={{ x: 80, opacity: 0 }}
    >
      <div className="bg-orange-900/90 border border-orange-500 text-orange-200
                      font-semibold px-4 py-3 rounded-xl shadow-lg flex items-center gap-3">
        <span className="text-3xl">🔥</span>
        <div>
          <div className="font-bold text-orange-300">{streak}-day streak!</div>
          <div className="text-xs text-orange-400">1.5× XP multiplier active</div>
        </div>
      </div>
    </motion.div>
  );
}
