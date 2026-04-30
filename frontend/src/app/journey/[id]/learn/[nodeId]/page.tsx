"use client";

import { useState, useEffect } from "react";
import { useParams, useRouter } from "next/navigation";
import { motion, AnimatePresence } from "framer-motion";
import { ArrowLeft, ArrowRight, BookOpen, Pencil, ClipboardCheck, CheckCircle } from "lucide-react";
import toast from "react-hot-toast";
import { useStartNode, useGenerateAssessment, useSubmitAssessment, useCompleteNode } from "@/lib/hooks";
import type { NodeStartResult, Assessment, Answer, AssessmentFeedback } from "@/lib/types";
import { LessonView } from "@/components/learning/LessonView";
import { PracticeView } from "@/components/learning/PracticeView";
import { AssessmentView } from "@/components/learning/AssessmentView";
import { FeedbackView } from "@/components/learning/FeedbackView";
import { XPAnimation } from "@/components/gamification/XPAnimation";

type Step = "lesson" | "practice" | "assessment" | "feedback";

const steps: { key: Step; label: string; icon: typeof BookOpen }[] = [
  { key: "lesson",     label: "Lesson",     icon: BookOpen },
  { key: "practice",   label: "Practice",   icon: Pencil },
  { key: "assessment", label: "Assessment", icon: ClipboardCheck },
  { key: "feedback",   label: "Done",       icon: CheckCircle },
];

export default function LearnPage() {
  const { id: journeyId, nodeId } = useParams<{ id: string; nodeId: string }>();
  const router = useRouter();

  const [step,       setStep]       = useState<Step>("lesson");
  const [startData,  setStartData]  = useState<NodeStartResult | null>(null);
  const [assessment, setAssessment] = useState<Assessment | null>(null);
  const [answers,    setAnswers]    = useState<Answer[]>([]);
  const [feedback,   setFeedback]   = useState<AssessmentFeedback | null>(null);
  const [xpEarned,   setXPEarned]   = useState(0);
  const [showXP,     setShowXP]     = useState(false);

  const startNode     = useStartNode();
  const genAssessment = useGenerateAssessment();
  const submitAssess  = useSubmitAssessment();
  const completeNode  = useCompleteNode();

  // Auto-start node on mount
  useEffect(() => {
    startNode.mutate(nodeId, {
      onSuccess: (data) => setStartData(data),
      onError:   () => toast.error("Could not start lesson. Try again."),
    });
  }, [nodeId]);

  const goToAssessment = async () => {
    if (!startData) return;
    try {
      const a = await genAssessment.mutateAsync({
        journey_id: journeyId,
        node_id:    nodeId,
        type:       "daily",
        topic:      startData.node.title,
        difficulty: startData.node.difficulty,
      });
      setAssessment(a);
      setStep("assessment");
    } catch {
      toast.error("Could not generate assessment. Skipping to feedback.");
      setStep("feedback");
    }
  };

  const submitAnswers = async () => {
    if (!assessment) return;
    try {
      const fb = await submitAssess.mutateAsync({
        assessment_id: assessment.id,
        answers,
      });
      setFeedback(fb);

      // Mark node complete
      const result = await completeNode.mutateAsync({ nodeId, answers });
      setXPEarned(result.xp_earned);
      setShowXP(true);
      setTimeout(() => setShowXP(false), 3000);
      setStep("feedback");
    } catch {
      toast.error("Failed to submit assessment.");
    }
  };

  const currentStepIdx = steps.findIndex((s) => s.key === step);

  if (startNode.isPending) {
    return (
      <div className="min-h-screen bg-gray-950 flex items-center justify-center">
        <div className="flex flex-col items-center gap-4">
          <div className="w-12 h-12 border-4 border-brand-500 border-t-transparent rounded-full animate-spin" />
          <p className="text-gray-400">Generating your lesson…</p>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-950 flex flex-col">
      {/* XP animation overlay */}
      <AnimatePresence>{showXP && <XPAnimation xp={xpEarned} />}</AnimatePresence>

      {/* Header */}
      <header className="border-b border-gray-800 px-4 py-3 flex items-center gap-4">
        <button
          onClick={() => router.push(`/journey/${journeyId}/map`)}
          className="text-gray-400 hover:text-gray-100 transition-colors"
        >
          <ArrowLeft className="w-5 h-5" />
        </button>
        <h1 className="text-gray-100 font-semibold truncate">
          {startData?.node.title ?? "Loading…"}
        </h1>
      </header>

      {/* Step indicator */}
      <div className="flex border-b border-gray-800">
        {steps.map((s, i) => {
          const Icon = s.icon;
          const done    = i < currentStepIdx;
          const current = i === currentStepIdx;
          return (
            <div
              key={s.key}
              className={`flex-1 flex items-center justify-center gap-1.5 py-3 text-xs font-medium transition-colors
                ${current ? "border-b-2 border-brand-500 text-brand-400" : done ? "text-emerald-400" : "text-gray-600"}`}
            >
              <Icon className="w-3.5 h-3.5" />
              {s.label}
            </div>
          );
        })}
      </div>

      {/* Step content */}
      <div className="flex-1 overflow-y-auto">
        <AnimatePresence mode="wait">
          <motion.div
            key={step}
            initial={{ opacity: 0, x: 20 }}
            animate={{ opacity: 1, x: 0 }}
            exit={{ opacity: 0, x: -20 }}
            transition={{ duration: 0.2 }}
            className="h-full"
          >
            {step === "lesson" && startData && (
              <LessonView lesson={startData.lesson} />
            )}
            {step === "practice" && startData && (
              <PracticeView practice={startData.practice} />
            )}
            {step === "assessment" && assessment && (
              <AssessmentView
                assessment={assessment}
                answers={answers}
                setAnswers={setAnswers}
              />
            )}
            {step === "feedback" && (
              <FeedbackView
                feedback={feedback}
                xpEarned={xpEarned}
                journeyId={journeyId}
              />
            )}
          </motion.div>
        </AnimatePresence>
      </div>

      {/* Footer navigation */}
      {step !== "feedback" && (
        <footer className="border-t border-gray-800 p-4 flex justify-between">
          {step !== "lesson" ? (
            <button
              className="btn-secondary"
              onClick={() => {
                const prev = steps[currentStepIdx - 1];
                if (prev) setStep(prev.key);
              }}
            >
              Back
            </button>
          ) : <div />}

          <button
            className="btn-primary flex items-center gap-2"
            onClick={() => {
              if (step === "lesson")     setStep("practice");
              else if (step === "practice") goToAssessment();
              else if (step === "assessment") submitAnswers();
            }}
            disabled={genAssessment.isPending || submitAssess.isPending}
          >
            {step === "assessment" ? "Submit" : "Continue"}
            <ArrowRight className="w-4 h-4" />
          </button>
        </footer>
      )}
    </div>
  );
}
