"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { motion, AnimatePresence } from "framer-motion";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { zodResolver } from "@hookform/resolvers/zod";
import toast from "react-hot-toast";
import { useUpdatePrefs, useCreateJourney, useConfirmPlan } from "@/lib/hooks";
import type { Phase } from "@/lib/types";
import { BookOpen, Clock, Target, Wand2, ChevronRight } from "lucide-react";

// ── Step 1: preferences ───────────────────────────────────────────────────────
const prefsSchema = z.object({
  skill_level: z.enum(["beginner", "intermediate", "advanced"]),
  daily_hours: z.coerce.number().min(0.5).max(8),
  style:       z.enum(["visual", "reading", "hands_on"]),
  timezone:    z.string().default("Asia/Kolkata"),
});

// ── Step 2: journey ───────────────────────────────────────────────────────────
const journeySchema = z.object({
  goal:        z.string().min(10, "Please describe your goal in at least 10 characters"),
  mode:        z.enum(["custom", "teach_me"]),
  target_days: z.coerce.number().min(7).max(365),
});

type Step = "prefs" | "journey" | "plan" | "done";

// ── PlanEditor ────────────────────────────────────────────────────────────────
function PlanEditor({
  phases,
  onConfirm,
  loading,
}: { phases: Phase[]; onConfirm: (phases: Phase[]) => void; loading: boolean }) {
  const [editedPhases, setEditedPhases] = useState<Phase[]>(phases);

  return (
    <div className="space-y-6">
      <div className="card bg-blue-950/30 border-blue-700/40">
        <p className="text-sm text-blue-300">
          ✨ AI generated this plan. You can review and confirm, or modify topics before starting.
        </p>
      </div>

      <div className="space-y-4 max-h-96 overflow-y-auto pr-1">
        {editedPhases.map((phase, pi) => (
          <div key={phase.phase_id} className="card">
            <div className="flex items-center justify-between mb-3">
              <h4 className="font-semibold text-gray-100 text-sm">{phase.title}</h4>
              <span className="badge bg-gray-800 text-gray-400">{phase.duration_days}d</span>
            </div>
            <ul className="space-y-1.5">
              {phase.topics.map((t) => (
                <li key={t.topic_id} className="flex items-center gap-2 text-sm text-gray-300">
                  <span className={`w-2 h-2 rounded-full shrink-0 ${
                    t.difficulty === "hard" ? "bg-red-500" :
                    t.difficulty === "medium" ? "bg-yellow-500" : "bg-green-500"}`} />
                  {t.title}
                  <span className="ml-auto text-gray-600 text-xs">{t.estimated_minutes}m</span>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>

      <button
        className="btn-primary w-full flex items-center justify-center gap-2"
        onClick={() => onConfirm(editedPhases)}
        disabled={loading}
      >
        {loading ? "Activating journey…" : "Confirm & Start Journey"}
        <ChevronRight className="w-4 h-4" />
      </button>
    </div>
  );
}

// ── Main onboarding ───────────────────────────────────────────────────────────
export default function OnboardingPage() {
  const router    = useRouter();
  const [step, setStep]           = useState<Step>("prefs");
  const [journeyId, setJourneyId] = useState<string>("");
  const [plan, setPlan]           = useState<Phase[]>([]);
  const [dailyHours, setDailyHours] = useState(1);

  const updatePrefs    = useUpdatePrefs();
  const createJourney  = useCreateJourney();
  const confirmPlan    = useConfirmPlan();

  const prefsForm = useForm({ resolver: zodResolver(prefsSchema),
    defaultValues: { skill_level: "beginner", daily_hours: 1, style: "visual", timezone: "Asia/Kolkata" } });

  const journeyForm = useForm({ resolver: zodResolver(journeySchema),
    defaultValues: { goal: "", mode: "teach_me", target_days: 30 } });

  const onPrefsSubmit = async (data: any) => {
    setDailyHours(data.daily_hours);
    await updatePrefs.mutateAsync({ prefs: data, markOnboarded: false });
    setStep("journey");
  };

  const onJourneySubmit = async (data: any) => {
    try {
      const result = await createJourney.mutateAsync({
        goal: data.goal, mode: data.mode,
        hours_per_day: dailyHours, target_days: data.target_days,
      });
      setJourneyId(result.journey_id);
      setPlan(result.plan.phases);
      setStep("plan");
    } catch {
      toast.error("Could not generate your plan. Please try again.");
    }
  };

  const onConfirmPlan = async (phases: Phase[]) => {
    await confirmPlan.mutateAsync({ id: journeyId, phases });
    await updatePrefs.mutateAsync({ prefs: prefsForm.getValues() as any, markOnboarded: true });
    toast.success("Journey activated! 🚀");
    router.push(`/journey/${journeyId}/map`);
  };

  const stepConfig = [
    { key: "prefs",   label: "Preferences", icon: Target },
    { key: "journey", label: "Your Goal",   icon: BookOpen },
    { key: "plan",    label: "Review Plan", icon: Wand2 },
  ];
  const currentIdx = stepConfig.findIndex((s) => s.key === step);

  return (
    <div className="min-h-screen bg-gray-950 flex items-center justify-center px-4 py-8">
      <div className="w-full max-w-lg">
        {/* Brand header */}
        <div className="text-center mb-8">
          <h1 className="text-3xl font-black text-gray-100">
            Aptly <span className="text-brand-400">Go</span>
          </h1>
          <p className="text-gray-500 mt-1 text-sm">Let's set up your learning journey</p>
        </div>

        {/* Step indicator */}
        {step !== "done" && (
          <div className="flex items-center mb-8">
            {stepConfig.map((s, i) => {
              const Icon    = s.icon;
              const done    = i < currentIdx;
              const current = i === currentIdx;
              return (
                <div key={s.key} className="flex items-center flex-1">
                  <div className="flex flex-col items-center">
                    <div className={`w-8 h-8 rounded-full flex items-center justify-center transition-colors
                      ${current ? "bg-brand-600" : done ? "bg-emerald-600" : "bg-gray-800"}`}>
                      <Icon className="w-4 h-4 text-white" />
                    </div>
                    <span className="text-xs text-gray-500 mt-1 hidden sm:block">{s.label}</span>
                  </div>
                  {i < stepConfig.length - 1 && (
                    <div className={`flex-1 h-0.5 mx-2 transition-colors ${done ? "bg-emerald-600" : "bg-gray-800"}`} />
                  )}
                </div>
              );
            })}
          </div>
        )}

        {/* Step content */}
        <AnimatePresence mode="wait">
          <motion.div
            key={step}
            initial={{ opacity: 0, x: 30 }}
            animate={{ opacity: 1, x: 0 }}
            exit={{ opacity: 0, x: -30 }}
            transition={{ duration: 0.22 }}
          >

            {/* STEP 1: Preferences */}
            {step === "prefs" && (
              <div className="card space-y-5">
                <h2 className="text-xl font-bold text-gray-100">About you</h2>
                <form onSubmit={prefsForm.handleSubmit(onPrefsSubmit)} className="space-y-4">

                  <div>
                    <label className="block text-sm text-gray-400 mb-2">Skill level</label>
                    <div className="grid grid-cols-3 gap-2">
                      {(["beginner","intermediate","advanced"] as const).map((lvl) => (
                        <label key={lvl} className={`card !p-3 text-center cursor-pointer transition-colors text-sm
                          ${prefsForm.watch("skill_level") === lvl
                            ? "border-brand-500 bg-brand-950/30 text-brand-300"
                            : "hover:border-gray-600 text-gray-400"}`}>
                          <input type="radio" className="sr-only" value={lvl}
                            {...prefsForm.register("skill_level")} />
                          {lvl.charAt(0).toUpperCase() + lvl.slice(1)}
                        </label>
                      ))}
                    </div>
                  </div>

                  <div>
                    <label className="block text-sm text-gray-400 mb-2">
                      Daily study time: <span className="text-gray-100 font-semibold">
                        {prefsForm.watch("daily_hours")}h
                      </span>
                    </label>
                    <input type="range" min="0.5" max="8" step="0.5"
                      className="w-full accent-brand-500"
                      {...prefsForm.register("daily_hours")} />
                    <div className="flex justify-between text-xs text-gray-600 mt-1">
                      <span>30min</span><span>8h</span>
                    </div>
                  </div>

                  <div>
                    <label className="block text-sm text-gray-400 mb-2">Learning style</label>
                    <div className="grid grid-cols-3 gap-2">
                      {[
                        { v: "visual",    e: "👁️", l: "Visual" },
                        { v: "reading",   e: "📖", l: "Reading" },
                        { v: "hands_on",  e: "🛠️", l: "Hands-on" },
                      ].map(({ v, e, l }) => (
                        <label key={v} className={`card !p-3 text-center cursor-pointer transition-colors text-sm
                          ${prefsForm.watch("style") === v
                            ? "border-brand-500 bg-brand-950/30 text-brand-300"
                            : "hover:border-gray-600 text-gray-400"}`}>
                          <input type="radio" className="sr-only" value={v}
                            {...prefsForm.register("style")} />
                          <div className="text-xl mb-1">{e}</div>
                          {l}
                        </label>
                      ))}
                    </div>
                  </div>

                  <button type="submit" className="btn-primary w-full flex items-center justify-center gap-2"
                    disabled={updatePrefs.isPending}>
                    Continue <ChevronRight className="w-4 h-4" />
                  </button>
                </form>
              </div>
            )}

            {/* STEP 2: Journey goal */}
            {step === "journey" && (
              <div className="card space-y-5">
                <h2 className="text-xl font-bold text-gray-100">What do you want to learn?</h2>
                <form onSubmit={journeyForm.handleSubmit(onJourneySubmit)} className="space-y-4">

                  <div>
                    <label className="block text-sm text-gray-400 mb-1.5">Your goal</label>
                    <textarea className="input resize-none" rows={3}
                      placeholder="e.g. Get a Product Manager job in 90 days, learn React in 4 weeks, master Vedanta philosophy…"
                      {...journeyForm.register("goal")} />
                    {journeyForm.formState.errors.goal && (
                      <p className="text-red-400 text-xs mt-1">
                        {journeyForm.formState.errors.goal.message}
                      </p>
                    )}
                  </div>

                  <div>
                    <label className="block text-sm text-gray-400 mb-2">
                      Target timeline: <span className="text-gray-100 font-semibold">
                        {journeyForm.watch("target_days")} days
                      </span>
                    </label>
                    <input type="range" min="7" max="365" step="7"
                      className="w-full accent-brand-500"
                      {...journeyForm.register("target_days")} />
                    <div className="flex justify-between text-xs text-gray-600 mt-1">
                      <span>1 week</span><span>1 year</span>
                    </div>
                  </div>

                  <div>
                    <label className="block text-sm text-gray-400 mb-2">Mode</label>
                    <div className="grid grid-cols-2 gap-3">
                      {[
                        { v: "teach_me", icon: "🤖", l: "Teach Me", d: "AI builds the full plan" },
                        { v: "custom",   icon: "✏️", l: "Custom",   d: "I'll shape the plan" },
                      ].map(({ v, icon, l, d }) => (
                        <label key={v} className={`card !p-4 cursor-pointer transition-colors
                          ${journeyForm.watch("mode") === v
                            ? "border-brand-500 bg-brand-950/30"
                            : "hover:border-gray-600"}`}>
                          <input type="radio" className="sr-only" value={v}
                            {...journeyForm.register("mode")} />
                          <div className="text-2xl mb-1">{icon}</div>
                          <div className="font-semibold text-gray-100 text-sm">{l}</div>
                          <div className="text-xs text-gray-500 mt-0.5">{d}</div>
                        </label>
                      ))}
                    </div>
                  </div>

                  <button type="submit"
                    className="btn-primary w-full flex items-center justify-center gap-2"
                    disabled={createJourney.isPending}>
                    {createJourney.isPending ? "Generating plan with AI…" : (
                      <><Wand2 className="w-4 h-4" /> Generate My Plan</>
                    )}
                  </button>
                </form>
              </div>
            )}

            {/* STEP 3: Review AI plan */}
            {step === "plan" && plan.length > 0 && (
              <div className="card space-y-4">
                <h2 className="text-xl font-bold text-gray-100">Your Learning Plan</h2>
                <PlanEditor
                  phases={plan}
                  onConfirm={onConfirmPlan}
                  loading={confirmPlan.isPending}
                />
              </div>
            )}

          </motion.div>
        </AnimatePresence>

        <p className="text-center text-xs text-gray-600 mt-6">
          Already have a journey?{" "}
          <a href="/dashboard" className="text-brand-400 hover:underline">Go to dashboard</a>
        </p>
      </div>
    </div>
  );
}
