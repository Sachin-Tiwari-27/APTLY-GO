"use client";

import { useState } from "react";
import { useJourneys, useDashboard, useGamification } from "@/lib/hooks";
import { Flame, Zap, TrendingUp, Target, Map, Plus, ChevronRight, AlertTriangle } from "lucide-react";
import Link from "next/link";
import { motion } from "framer-motion";
import type { Journey } from "@/lib/types";

function ScoreSparkline({ values }: { values: number[] }) {
  if (!values.length) return <p className="text-gray-600 text-xs">No data yet</p>;
  const max = Math.max(...values, 100);
  const h = 40, w = 120;
  const pts = values
    .slice(-10)
    .map((v, i, arr) => `${(i / (arr.length - 1)) * w},${h - (v / max) * h}`)
    .join(" ");
  return (
    <svg viewBox={`0 0 ${w} ${h}`} className="w-28 h-10">
      <polyline fill="none" stroke="#3b82f6" strokeWidth="2" points={pts} />
    </svg>
  );
}

function JourneyCard({ journey }: { journey: Journey }) {
  const { data: dash } = useDashboard(journey.id);
  const themeEmoji: Record<string, string> = {
    rainforest: "🌿", desert: "🏜️", ice_mountain: "🏔️", space: "🚀",
  };

  return (
    <motion.div
      whileHover={{ scale: 1.01 }}
      className="card flex items-center gap-4 cursor-pointer hover:border-gray-700 transition-colors"
    >
      <div className="text-3xl">{themeEmoji[journey.theme] ?? "📚"}</div>
      <div className="flex-1 min-w-0">
        <p className="font-semibold text-gray-100 truncate">{journey.title}</p>
        <p className="text-xs text-gray-500 truncate">{journey.goal}</p>
        {dash && (
          <div className="mt-2">
            <div className="flex items-center justify-between text-xs text-gray-500 mb-1">
              <span>{Math.round(dash.progress_pct)}% complete</span>
              <span>{Math.round(dash.progress_pct)}%</span>
            </div>
            <div className="h-1.5 bg-gray-800 rounded-full overflow-hidden">
              <motion.div
                className="h-full bg-brand-500 rounded-full"
                initial={{ width: 0 }}
                animate={{ width: `${dash.progress_pct}%` }}
                transition={{ duration: 0.8, ease: "easeOut" }}
              />
            </div>
          </div>
        )}
      </div>
      <div className="flex items-center gap-2">
        <Link
          href={`/journey/${journey.id}/map`}
          className="btn-primary !py-1.5 !px-3 text-sm flex items-center gap-1.5"
          onClick={(e) => e.stopPropagation()}
        >
          <Map className="w-3.5 h-3.5" />
          Map
        </Link>
        <ChevronRight className="w-4 h-4 text-gray-600" />
      </div>
    </motion.div>
  );
}

export default function DashboardPage() {
  const { data: journeys, isLoading: journeysLoading } = useJourneys();
  const { data: gami } = useGamification();
  const [activeJourneyId] = useState(() => journeys?.[0]?.id ?? "");
  const { data: dash } = useDashboard(activeJourneyId);

  const levelPct = gami
    ? ((gami.xp_total % 1000) / 1000) * 100
    : 0;

  return (
    <div className="min-h-screen bg-gray-950">
      {/* Nav */}
      <header className="border-b border-gray-800 px-6 py-4 flex items-center justify-between">
        <h1 className="text-xl font-bold text-gray-100">
          Aptly <span className="text-brand-400">Go</span>
        </h1>
        <Link href="/onboarding/new" className="btn-primary flex items-center gap-2 text-sm">
          <Plus className="w-4 h-4" />
          New Journey
        </Link>
      </header>

      <div className="max-w-4xl mx-auto px-4 py-8 space-y-8">

        {/* Stats row */}
        {gami && (
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
            {[
              { label: "Streak",   value: `${gami.streak_days}d`, icon: Flame,     color: "text-orange-400" },
              { label: "Total XP", value: gami.xp_total.toLocaleString(), icon: Zap, color: "text-yellow-400" },
              { label: "Level",    value: gami.level,              icon: TrendingUp, color: "text-brand-400" },
              { label: "Coins",    value: gami.coins,              icon: Target,     color: "text-emerald-400" },
            ].map(({ label, value, icon: Icon, color }) => (
              <motion.div
                key={label}
                initial={{ opacity: 0, y: 12 }}
                animate={{ opacity: 1, y: 0 }}
                className="card flex items-center gap-3"
              >
                <Icon className={`w-6 h-6 shrink-0 ${color}`} />
                <div>
                  <div className="text-xl font-black text-gray-100">{value}</div>
                  <div className="text-xs text-gray-500">{label}</div>
                </div>
              </motion.div>
            ))}
          </div>
        )}

        {/* Level progress bar */}
        {gami && (
          <div className="card">
            <div className="flex items-center justify-between mb-2">
              <span className="text-sm font-semibold text-gray-300">Level {gami.level}</span>
              <span className="text-xs text-gray-500">{gami.xp_total} XP</span>
            </div>
            <div className="h-2 bg-gray-800 rounded-full overflow-hidden">
              <motion.div
                className="h-full bg-gradient-to-r from-brand-600 to-brand-400 rounded-full"
                initial={{ width: 0 }}
                animate={{ width: `${levelPct}%` }}
                transition={{ duration: 1, ease: "easeOut" }}
              />
            </div>
            <div className="flex justify-between text-xs text-gray-600 mt-1">
              <span>Level {gami.level}</span>
              <span>Level {gami.level + 1}</span>
            </div>
          </div>
        )}

        {/* Score trend + skill gaps */}
        {dash && (
          <div className="grid sm:grid-cols-2 gap-4">
            <div className="card">
              <h3 className="text-sm font-semibold text-gray-400 mb-3 flex items-center gap-2">
                <TrendingUp className="w-4 h-4" /> Score Trend
              </h3>
              <ScoreSparkline values={dash.score_trend} />
            </div>
            <div className="card">
              <h3 className="text-sm font-semibold text-gray-400 mb-3 flex items-center gap-2">
                <AlertTriangle className="w-4 h-4 text-amber-400" /> Skill Gaps
              </h3>
              {dash.skill_gaps.length > 0 ? (
                <ul className="space-y-1">
                  {dash.skill_gaps.map((g, i) => (
                    <li key={i} className="text-sm text-amber-300 flex gap-2">
                      <span className="text-amber-500">•</span>{g}
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="text-gray-600 text-sm">No gaps detected 🎉</p>
              )}
            </div>
          </div>
        )}

        {/* Journeys list */}
        <div>
          <h2 className="text-lg font-bold text-gray-100 mb-4">Your Journeys</h2>
          {journeysLoading ? (
            <div className="space-y-3">
              {[1, 2].map((i) => (
                <div key={i} className="card h-20 animate-pulse bg-gray-900" />
              ))}
            </div>
          ) : journeys && journeys.length > 0 ? (
            <div className="space-y-3">
              {journeys.map((j) => <JourneyCard key={j.id} journey={j} />)}
            </div>
          ) : (
            <div className="card text-center py-12">
              <p className="text-gray-500 mb-4">No journeys yet. Start your first one!</p>
              <Link href="/onboarding/new" className="btn-primary inline-flex items-center gap-2">
                <Plus className="w-4 h-4" />
                Create Journey
              </Link>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
