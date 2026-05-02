"use client";

import { useState } from "react";
import { useParams, useRouter } from "next/navigation";
import { motion, AnimatePresence } from "framer-motion";
import { ArrowLeft, ClipboardCheck, Loader2, Send } from "lucide-react";
import toast from "react-hot-toast";
import { useAssessment, useSubmitAssessment } from "@/lib/hooks";
import type { Answer, AssessmentFeedback } from "@/lib/types";
import { AssessmentView } from "@/components/learning/AssessmentView";
import { FeedbackView } from "@/components/learning/FeedbackView";

type Step = "questions" | "feedback";

export default function AssessmentPage() {
  const { id: journeyId, assessId } = useParams<{ id: string; assessId: string }>();
  const router = useRouter();

  const { data: assessment, isLoading, error } = useAssessment(assessId);
  const submitAssess = useSubmitAssessment();

  const [step,     setStep]     = useState<Step>("questions");
  const [answers,  setAnswers]  = useState<Answer[]>([]);
  const [feedback, setFeedback] = useState<AssessmentFeedback | null>(null);
  const [xpEarned, setXPEarned] = useState(0);

  const handleSubmit = async () => {
    if (!assessment) return;
    if (answers.length < assessment.questions.length) {
      toast.error("Please answer all questions before submitting.");
      return;
    }
    try {
      const fb = await submitAssess.mutateAsync({
        assessment_id: assessment.id,
        answers,
      });
      setFeedback(fb);
      setStep("feedback");
      toast.success("Assessment submitted!");
    } catch {
      toast.error("Failed to submit assessment.");
    }
  };

  if (isLoading) {
    return (
      <div className="min-h-screen bg-gray-950 flex items-center justify-center">
        <div className="flex flex-col items-center gap-4">
          <div className="w-12 h-12 border-4 border-brand-500 border-t-transparent rounded-full animate-spin" />
          <p className="text-gray-400">Loading assessment…</p>
        </div>
      </div>
    );
  }

  if (error || !assessment) {
    return (
      <div className="min-h-screen bg-gray-950 flex items-center justify-center px-4">
        <div className="card text-center max-w-md">
          <p className="text-red-400 mb-4">Failed to load assessment.</p>
          <button
            onClick={() => router.back()}
            className="btn-primary"
          >
            Go Back
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-950 flex flex-col">
      {/* Header */}
      <header className="border-b border-gray-800 px-4 py-3 flex items-center gap-4">
        <button
          onClick={() => router.push(`/journey/${journeyId}/map`)}
          className="text-gray-400 hover:text-gray-100 transition-colors"
        >
          <ArrowLeft className="w-5 h-5" />
        </button>
        <div className="flex items-center gap-2">
          <ClipboardCheck className="w-5 h-5 text-brand-400" />
          <h1 className="text-gray-100 font-semibold">Assessment</h1>
        </div>
        <span className="ml-auto badge bg-gray-800 text-gray-400 text-xs">
          {assessment.type.replace("_", " ")}
        </span>
      </header>

      {/* Content */}
      <div className="flex-1 overflow-y-auto">
        <AnimatePresence mode="wait">
          <motion.div
            key={step}
            initial={{ opacity: 0, x: 20 }}
            animate={{ opacity: 1, x: 0 }}
            exit={{ opacity: 0, x: -20 }}
            transition={{ duration: 0.2 }}
          >
            {step === "questions" && (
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

      {/* Footer */}
      {step === "questions" && (
        <footer className="border-t border-gray-800 p-4 flex items-center justify-between">
          <div className="text-sm text-gray-500">
            {answers.length} / {assessment.questions.length} answered
          </div>
          <button
            className="btn-primary flex items-center gap-2"
            onClick={handleSubmit}
            disabled={submitAssess.isPending}
          >
            {submitAssess.isPending ? (
              <>
                <Loader2 className="w-4 h-4 animate-spin" />
                Submitting…
              </>
            ) : (
              <>
                <Send className="w-4 h-4" />
                Submit Assessment
              </>
            )}
          </button>
        </footer>
      )}
    </div>
  );
}
