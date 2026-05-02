"use client";

import Link from "next/link";
import { ArrowLeft, Map, Wand2 } from "lucide-react";
import { motion } from "framer-motion";

interface Props {
  journeyId: string;
}

export function MapEmptyState({ journeyId }: Props) {
  return (
    <div className="h-screen w-screen bg-gradient-to-br from-gray-950 via-indigo-950 to-slate-950
                    flex flex-col items-center justify-center px-4">

      {/* Back */}
      <div className="absolute top-4 left-4">
        <Link href="/dashboard"
          className="flex items-center gap-2 text-sm text-gray-400 hover:text-white
                     bg-black/30 px-3 py-1.5 rounded-lg border border-white/10 transition-colors">
          <ArrowLeft className="w-4 h-4" />
          Dashboard
        </Link>
      </div>

      <motion.div
        initial={{ opacity: 0, y: 24 }}
        animate={{ opacity: 1, y: 0 }}
        className="text-center max-w-md space-y-6"
      >
        <div className="text-7xl">🗺️</div>
        <div>
          <h2 className="text-2xl font-bold text-gray-100 mb-2">Map not generated yet</h2>
          <p className="text-gray-400 text-sm leading-relaxed">
            Your journey plan hasn't been confirmed yet. Confirm the AI-generated plan
            to activate your map and start your first lesson.
          </p>
        </div>

        <div className="flex flex-col sm:flex-row items-center justify-center gap-3">
          <Link
            href={`/onboarding`}
            className="btn-primary flex items-center gap-2"
          >
            <Wand2 className="w-4 h-4" />
            Complete Setup
          </Link>
          <Link href="/dashboard" className="btn-secondary flex items-center gap-2">
            <Map className="w-4 h-4" />
            Back to Dashboard
          </Link>
        </div>
      </motion.div>
    </div>
  );
}
