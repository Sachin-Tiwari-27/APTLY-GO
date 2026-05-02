"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { motion } from "framer-motion";
import toast from "react-hot-toast";
import Link from "next/link";
import {
  ArrowLeft, User, Mail, Clock, Brain, Flame, Zap,
  TrendingUp, Target, Shield, LogOut, Settings, Trophy,
} from "lucide-react";
import { useMe, useUpdatePrefs, useGamification } from "@/lib/hooks";
import { useAuthStore } from "@/lib/store/auth";
import type { LearningPrefs } from "@/lib/types";

export default function ProfilePage() {
  const router   = useRouter();
  const { data: user, isLoading } = useMe();
  const { data: gami }            = useGamification();
  const updatePrefs  = useUpdatePrefs();
  const clearAuth    = useAuthStore((s) => s.clearAuth);

  const [editing, setEditing] = useState(false);
  const [prefs, setPrefs]     = useState<Partial<LearningPrefs>>({});

  // Merge user prefs when data loads
  const currentPrefs = { ...user?.learning_prefs, ...prefs };

  const handleSave = async () => {
    if (!user) return;
    try {
      await updatePrefs.mutateAsync({
        prefs: { ...user.learning_prefs, ...prefs } as LearningPrefs,
        markOnboarded: true,
      });
      toast.success("Preferences updated!");
      setEditing(false);
    } catch {
      toast.error("Failed to save preferences");
    }
  };

  const handleLogout = () => {
    clearAuth();
    router.push("/login");
  };

  const levelPct = gami ? ((gami.xp_total % 1000) / 1000) * 100 : 0;

  if (isLoading) {
    return (
      <div className="min-h-screen bg-gray-950 flex items-center justify-center">
        <div className="w-12 h-12 border-4 border-brand-500 border-t-transparent rounded-full animate-spin" />
      </div>
    );
  }

  if (!user) {
    router.push("/login");
    return null;
  }

  const vehicleTier: Record<string, string> = {
    tier_1: "🚲 Bicycle",
    tier_2: "🏎️ Sports Car",
    tier_3: "🚀 Rocket",
    tier_4: "🛸 Starship",
  };

  return (
    <div className="min-h-screen bg-gray-950">
      {/* Header */}
      <header className="border-b border-gray-800 px-6 py-4 flex items-center justify-between">
        <div className="flex items-center gap-4">
          <Link
            href="/dashboard"
            className="text-gray-400 hover:text-gray-100 transition-colors"
          >
            <ArrowLeft className="w-5 h-5" />
          </Link>
          <h1 className="text-xl font-bold text-gray-100">
            Aptly <span className="text-brand-400">Go</span>
          </h1>
        </div>
        <button
          onClick={handleLogout}
          className="btn-secondary flex items-center gap-2 text-sm !py-1.5"
        >
          <LogOut className="w-4 h-4" />
          Sign out
        </button>
      </header>

      <div className="max-w-2xl mx-auto px-4 py-8 space-y-8">
        {/* Profile Hero */}
        <motion.div
          initial={{ opacity: 0, y: 12 }}
          animate={{ opacity: 1, y: 0 }}
          className="card text-center"
        >
          <div className="w-20 h-20 rounded-full bg-gradient-to-br from-brand-500 to-brand-700
                          flex items-center justify-center mx-auto mb-4 text-3xl font-black text-white">
            {user.name.charAt(0).toUpperCase()}
          </div>
          <h2 className="text-2xl font-bold text-gray-100">{user.name}</h2>
          <div className="flex items-center justify-center gap-2 text-gray-400 text-sm mt-1">
            <Mail className="w-3.5 h-3.5" />
            {user.email}
          </div>
          <p className="text-gray-600 text-xs mt-2">
            Member since {new Date(user.created_at).toLocaleDateString("en-US", {
              year: "numeric", month: "long", day: "numeric",
            })}
          </p>
        </motion.div>

        {/* Gamification Stats */}
        {gami && (
          <motion.div
            initial={{ opacity: 0, y: 12 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.1 }}
          >
            <h3 className="text-sm font-semibold text-gray-400 uppercase tracking-wide mb-4 flex items-center gap-2">
              <Trophy className="w-4 h-4" />
              Stats & Progress
            </h3>
            <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
              {[
                { label: "Streak",  value: `${gami.streak_days}d`, icon: Flame,     color: "text-orange-400", bgColor: "bg-orange-950/50" },
                { label: "Total XP", value: gami.xp_total.toLocaleString(), icon: Zap, color: "text-yellow-400", bgColor: "bg-yellow-950/50" },
                { label: "Level",   value: gami.level,          icon: TrendingUp, color: "text-brand-400",   bgColor: "bg-brand-950/50" },
                { label: "Coins",   value: gami.coins,          icon: Target,     color: "text-emerald-400", bgColor: "bg-emerald-950/50" },
              ].map(({ label, value, icon: Icon, color, bgColor }) => (
                <div key={label} className={`card !p-4 ${bgColor} border-transparent`}>
                  <Icon className={`w-5 h-5 mb-2 ${color}`} />
                  <div className="text-xl font-black text-gray-100">{value}</div>
                  <div className="text-xs text-gray-500">{label}</div>
                </div>
              ))}
            </div>

            {/* Level progress */}
            <div className="card mt-3">
              <div className="flex items-center justify-between mb-2">
                <span className="text-sm font-semibold text-gray-300">Level {gami.level}</span>
                <span className="text-xs text-gray-500">{gami.xp_total % 1000} / 1000 XP</span>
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

            {/* Avatar & streaks */}
            <div className="grid sm:grid-cols-2 gap-3 mt-3">
              <div className="card">
                <h4 className="text-sm text-gray-400 mb-2">Vehicle</h4>
                <p className="text-xl font-bold text-gray-100">
                  {vehicleTier[gami.avatar?.vehicle] ?? "🚲 Bicycle"}
                </p>
              </div>
              <div className="card">
                <h4 className="text-sm text-gray-400 mb-2">Best Streak</h4>
                <p className="text-xl font-bold text-orange-300">
                  🔥 {gami.longest_streak} days
                </p>
              </div>
            </div>
          </motion.div>
        )}

        {/* Learning Preferences */}
        <motion.div
          initial={{ opacity: 0, y: 12 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.2 }}
        >
          <div className="flex items-center justify-between mb-4">
            <h3 className="text-sm font-semibold text-gray-400 uppercase tracking-wide flex items-center gap-2">
              <Settings className="w-4 h-4" />
              Learning Preferences
            </h3>
            {!editing && (
              <button
                onClick={() => setEditing(true)}
                className="text-brand-400 text-sm hover:text-brand-300 font-medium"
              >
                Edit
              </button>
            )}
          </div>

          <div className="card space-y-5">
            {/* Skill Level */}
            <div>
              <label className="block text-sm text-gray-400 mb-2">Skill Level</label>
              {editing ? (
                <div className="grid grid-cols-3 gap-2">
                  {(["beginner", "intermediate", "advanced"] as const).map((lvl) => (
                    <button
                      key={lvl}
                      onClick={() => setPrefs({ ...prefs, skill_level: lvl })}
                      className={`card !p-3 text-center text-sm transition-colors
                        ${(currentPrefs.skill_level) === lvl
                          ? "border-brand-500 bg-brand-950/30 text-brand-300"
                          : "hover:border-gray-600 text-gray-400"}`}
                    >
                      {lvl.charAt(0).toUpperCase() + lvl.slice(1)}
                    </button>
                  ))}
                </div>
              ) : (
                <p className="text-gray-100 font-medium capitalize">
                  {user.learning_prefs?.skill_level ?? "Not set"}
                </p>
              )}
            </div>

            {/* Daily Hours */}
            <div>
              <label className="block text-sm text-gray-400 mb-2">
                Daily Study Time
                {editing && (
                  <span className="text-gray-100 font-semibold ml-2">
                    {currentPrefs.daily_hours ?? 1}h
                  </span>
                )}
              </label>
              {editing ? (
                <>
                  <input
                    type="range" min="0.5" max="8" step="0.5"
                    className="w-full accent-brand-500"
                    value={currentPrefs.daily_hours ?? 1}
                    onChange={(e) => setPrefs({ ...prefs, daily_hours: parseFloat(e.target.value) })}
                  />
                  <div className="flex justify-between text-xs text-gray-600 mt-1">
                    <span>30min</span><span>8h</span>
                  </div>
                </>
              ) : (
                <div className="flex items-center gap-2 text-gray-100">
                  <Clock className="w-4 h-4 text-brand-400" />
                  <span className="font-medium">{user.learning_prefs?.daily_hours ?? 1} hours/day</span>
                </div>
              )}
            </div>

            {/* Learning Style */}
            <div>
              <label className="block text-sm text-gray-400 mb-2">Learning Style</label>
              {editing ? (
                <div className="grid grid-cols-3 gap-2">
                  {[
                    { v: "visual",   e: "👁️", l: "Visual" },
                    { v: "reading",  e: "📖", l: "Reading" },
                    { v: "hands_on", e: "🛠️", l: "Hands-on" },
                  ].map(({ v, e, l }) => (
                    <button
                      key={v}
                      onClick={() => setPrefs({ ...prefs, style: v as any })}
                      className={`card !p-3 text-center text-sm transition-colors
                        ${currentPrefs.style === v
                          ? "border-brand-500 bg-brand-950/30 text-brand-300"
                          : "hover:border-gray-600 text-gray-400"}`}
                    >
                      <div className="text-xl mb-1">{e}</div>
                      {l}
                    </button>
                  ))}
                </div>
              ) : (
                <div className="flex items-center gap-2 text-gray-100">
                  <Brain className="w-4 h-4 text-brand-400" />
                  <span className="font-medium capitalize">
                    {(user.learning_prefs?.style ?? "visual").replace("_", " ")}
                  </span>
                </div>
              )}
            </div>

            {/* Save / Cancel */}
            {editing && (
              <div className="flex gap-3 pt-2">
                <button
                  onClick={handleSave}
                  className="btn-primary flex-1"
                  disabled={updatePrefs.isPending}
                >
                  {updatePrefs.isPending ? "Saving…" : "Save Changes"}
                </button>
                <button
                  onClick={() => { setEditing(false); setPrefs({}); }}
                  className="btn-secondary flex-1"
                >
                  Cancel
                </button>
              </div>
            )}
          </div>
        </motion.div>

        {/* Security */}
        <motion.div
          initial={{ opacity: 0, y: 12 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.3 }}
        >
          <h3 className="text-sm font-semibold text-gray-400 uppercase tracking-wide mb-4 flex items-center gap-2">
            <Shield className="w-4 h-4" />
            Account
          </h3>
          <div className="card">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-gray-100 font-medium">Sign out</p>
                <p className="text-gray-500 text-sm">End your current session</p>
              </div>
              <button
                onClick={handleLogout}
                className="btn-secondary !py-1.5 text-sm flex items-center gap-2 text-red-400 border-red-900/50 hover:bg-red-950/30"
              >
                <LogOut className="w-4 h-4" />
                Sign out
              </button>
            </div>
          </div>
        </motion.div>
      </div>
    </div>
  );
}
