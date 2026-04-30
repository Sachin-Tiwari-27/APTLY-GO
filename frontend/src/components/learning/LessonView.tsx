"use client";

// ── LessonView ────────────────────────────────────────────────────────────────
import type { Lesson, Practice, Assessment, Answer, AssessmentFeedback } from "@/lib/types";
import { useState } from "react";
import { CheckCircle, XCircle, Lightbulb, ChevronDown } from "lucide-react";
import Link from "next/link";
import { clsx } from "clsx";

export function LessonView({ lesson }: { lesson: Lesson }) {
  return (
    <div className="max-w-2xl mx-auto p-6 space-y-6">
      {/* Summary card */}
      <div className="card border-l-4 border-brand-500">
        <p className="text-sm text-gray-300 leading-relaxed">{lesson.summary}</p>
      </div>

      {/* Key concepts */}
      <div>
        <h3 className="text-sm font-semibold text-gray-400 uppercase tracking-wide mb-3">
          Key Concepts
        </h3>
        <div className="flex flex-wrap gap-2">
          {lesson.key_concepts.map((c, i) => (
            <span key={i} className="badge bg-brand-900 text-brand-300 px-3 py-1 text-xs">
              {c}
            </span>
          ))}
        </div>
      </div>

      {/* Explanation */}
      <div className="card">
        <h3 className="text-sm font-semibold text-gray-400 uppercase tracking-wide mb-3">
          Explanation
        </h3>
        <div className="text-gray-300 text-sm leading-relaxed whitespace-pre-wrap">
          {lesson.explanation}
        </div>
      </div>

      {/* Examples */}
      {lesson.examples.length > 0 && (
        <div>
          <h3 className="text-sm font-semibold text-gray-400 uppercase tracking-wide mb-3">
            Examples
          </h3>
          <div className="space-y-3">
            {lesson.examples.map((ex, i) => (
              <div key={i} className="card !p-4 border-l-2 border-emerald-500">
                <p className="text-gray-300 text-sm">{ex}</p>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

// ── PracticeView ──────────────────────────────────────────────────────────────

export function PracticeView({ practice }: { practice: Practice }) {
  const [showHints, setShowHints] = useState(false);

  return (
    <div className="max-w-2xl mx-auto p-6 space-y-6">
      <div className="card">
        <div className="flex items-center gap-2 mb-4">
          <Lightbulb className="w-5 h-5 text-yellow-400" />
          <h3 className="font-semibold text-gray-100">Practice Prompt</h3>
        </div>
        <p className="text-gray-300 leading-relaxed">{practice.prompt}</p>
      </div>

      {/* Hints accordion */}
      {practice.hints.length > 0 && (
        <div className="card !p-0 overflow-hidden">
          <button
            className="w-full flex items-center justify-between p-4 hover:bg-gray-800 transition-colors"
            onClick={() => setShowHints(!showHints)}
          >
            <span className="text-sm text-gray-400">Show hints ({practice.hints.length})</span>
            <ChevronDown className={clsx("w-4 h-4 text-gray-500 transition-transform", showHints && "rotate-180")} />
          </button>
          {showHints && (
            <div className="px-4 pb-4 space-y-2 border-t border-gray-800">
              {practice.hints.map((h, i) => (
                <div key={i} className="flex gap-2 text-sm text-gray-400">
                  <span className="text-brand-400 font-bold">{i + 1}.</span>
                  {h}
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      <p className="text-center text-gray-500 text-sm italic">
        Work through the prompt, then continue to the assessment.
      </p>
    </div>
  );
}

// ── AssessmentView ────────────────────────────────────────────────────────────

interface AssessmentViewProps {
  assessment: Assessment;
  answers: Answer[];
  setAnswers: (a: Answer[]) => void;
}

export function AssessmentView({ assessment, answers, setAnswers }: AssessmentViewProps) {
  const setAnswer = (questionId: string, value: string) => {
    setAnswers([
      ...answers.filter((a) => a.question_id !== questionId),
      { question_id: questionId, value },
    ]);
  };

  const getAnswer = (questionId: string) =>
    answers.find((a) => a.question_id === questionId)?.value ?? "";

  return (
    <div className="max-w-2xl mx-auto p-6 space-y-6">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold text-gray-100">Assessment</h2>
        <span className="badge bg-gray-800 text-gray-400">
          {assessment.questions.length} questions
        </span>
      </div>

      {assessment.questions.map((q, i) => (
        <div key={q.id} className="card space-y-3">
          <div className="flex items-start gap-3">
            <span className="text-brand-400 font-bold text-sm shrink-0">Q{i + 1}</span>
            <p className="text-gray-200 text-sm leading-relaxed">{q.text}</p>
          </div>

          {q.type === "multiple_choice" && q.options && (
            <div className="space-y-2 ml-6">
              {q.options.map((opt, oi) => {
                const label = String.fromCharCode(65 + oi); // A, B, C, D
                const selected = getAnswer(q.id) === label;
                return (
                  <button
                    key={oi}
                    onClick={() => setAnswer(q.id, label)}
                    className={clsx(
                      "w-full text-left flex items-center gap-3 px-3 py-2 rounded-lg border text-sm transition-all",
                      selected
                        ? "border-brand-500 bg-brand-950 text-brand-200"
                        : "border-gray-700 bg-gray-800 text-gray-300 hover:border-gray-600"
                    )}
                  >
                    <span className={clsx("w-6 h-6 rounded flex items-center justify-center text-xs font-bold shrink-0",
                      selected ? "bg-brand-500 text-white" : "bg-gray-700 text-gray-400")}>
                      {label}
                    </span>
                    {opt}
                  </button>
                );
              })}
            </div>
          )}

          {(q.type === "short_answer" || q.type === "fill_blank") && (
            <textarea
              className="input resize-none ml-6"
              rows={3}
              placeholder={q.type === "fill_blank" ? "Fill in the blank…" : "Write your answer…"}
              value={getAnswer(q.id)}
              onChange={(e) => setAnswer(q.id, e.target.value)}
            />
          )}
        </div>
      ))}
    </div>
  );
}

// ── FeedbackView ──────────────────────────────────────────────────────────────

interface FeedbackViewProps {
  feedback: AssessmentFeedback | null;
  xpEarned: number;
  journeyId: string;
}

export function FeedbackView({ feedback, xpEarned, journeyId }: FeedbackViewProps) {
  if (!feedback) {
    return (
      <div className="max-w-2xl mx-auto p-6 space-y-6 text-center">
        <div className="text-4xl">🎉</div>
        <h2 className="text-xl font-bold text-gray-100">Lesson Complete!</h2>
        <p className="text-gray-400">Great work. No assessment was recorded.</p>
        <div className="flex justify-center gap-3">
          <Link href={`/journey/${journeyId}/map`} className="btn-primary">
            Back to Map
          </Link>
        </div>
      </div>
    );
  }

  const passed = feedback.pass;

  return (
    <div className="max-w-2xl mx-auto p-6 space-y-6">
      {/* Score hero */}
      <div className={clsx("card text-center", passed ? "border-emerald-500/50" : "border-red-500/50")}>
        <div className="text-5xl font-black mb-2" style={{ color: passed ? "#10b981" : "#ef4444" }}>
          {Math.round(feedback.score)}
        </div>
        <p className="text-gray-400 text-sm mb-3">out of 100</p>
        <div className={clsx("inline-flex items-center gap-2 px-4 py-1.5 rounded-full text-sm font-semibold",
          passed ? "bg-emerald-900/50 text-emerald-300" : "bg-red-900/50 text-red-300")}>
          {passed ? <CheckCircle className="w-4 h-4" /> : <XCircle className="w-4 h-4" />}
          {passed ? "Passed" : "Needs Review"}
        </div>
        {xpEarned > 0 && (
          <p className="text-yellow-400 font-bold mt-3">+{xpEarned} XP earned</p>
        )}
      </div>

      {/* Strengths */}
      {feedback.strengths.length > 0 && (
        <div className="card">
          <h3 className="text-sm font-semibold text-emerald-400 mb-3">✓ Strengths</h3>
          <ul className="space-y-1">
            {feedback.strengths.map((s, i) => (
              <li key={i} className="text-gray-300 text-sm flex gap-2">
                <CheckCircle className="w-4 h-4 text-emerald-500 shrink-0 mt-0.5" />
                {s}
              </li>
            ))}
          </ul>
        </div>
      )}

      {/* Weaknesses */}
      {feedback.weaknesses.length > 0 && (
        <div className="card">
          <h3 className="text-sm font-semibold text-red-400 mb-3">✗ Areas to Improve</h3>
          <ul className="space-y-1">
            {feedback.weaknesses.map((w, i) => (
              <li key={i} className="text-gray-300 text-sm flex gap-2">
                <XCircle className="w-4 h-4 text-red-500 shrink-0 mt-0.5" />
                {w}
              </li>
            ))}
          </ul>
        </div>
      )}

      {/* Recommendations */}
      {feedback.recommendations.length > 0 && (
        <div className="card">
          <h3 className="text-sm font-semibold text-blue-400 mb-3">→ Recommendations</h3>
          <ul className="space-y-1">
            {feedback.recommendations.map((r, i) => (
              <li key={i} className="text-gray-300 text-sm">{r}</li>
            ))}
          </ul>
        </div>
      )}

      <div className="flex justify-center gap-3 pt-2">
        <Link href={`/journey/${journeyId}/map`} className="btn-primary">
          Back to Map
        </Link>
        <Link href="/dashboard" className="btn-secondary">
          Dashboard
        </Link>
      </div>
    </div>
  );
}
