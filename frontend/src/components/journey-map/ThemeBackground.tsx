"use client";

import type { JourneyTheme } from "@/lib/types";

interface Props { theme: JourneyTheme }

// Lightweight SVG/canvas themed backgrounds (PRD §12.3 — SVG for performance)
const themes: Record<JourneyTheme, JSX.Element> = {
  rainforest: (
    <svg className="absolute inset-0 w-full h-full opacity-10" xmlns="http://www.w3.org/2000/svg">
      <defs><pattern id="leaves" x="0" y="0" width="60" height="60" patternUnits="userSpaceOnUse">
        <ellipse cx="30" cy="15" rx="12" ry="6" fill="#22c55e" transform="rotate(-30 30 15)" />
        <ellipse cx="10" cy="40" rx="10" ry="5" fill="#16a34a" transform="rotate(20 10 40)" />
        <ellipse cx="50" cy="45" rx="8"  ry="4" fill="#15803d" transform="rotate(-15 50 45)" />
      </pattern></defs>
      <rect width="100%" height="100%" fill="url(#leaves)" />
    </svg>
  ),
  desert: (
    <svg className="absolute inset-0 w-full h-full opacity-10" xmlns="http://www.w3.org/2000/svg">
      <defs><pattern id="dunes" x="0" y="0" width="120" height="60" patternUnits="userSpaceOnUse">
        <path d="M0 60 Q30 20 60 40 Q90 60 120 30 L120 60 Z" fill="#f59e0b" />
      </pattern></defs>
      <rect width="100%" height="100%" fill="url(#dunes)" />
    </svg>
  ),
  ice_mountain: (
    <svg className="absolute inset-0 w-full h-full opacity-10" xmlns="http://www.w3.org/2000/svg">
      <defs><pattern id="ice" x="0" y="0" width="80" height="80" patternUnits="userSpaceOnUse">
        <polygon points="40,5 70,70 10,70" fill="#bae6fd" />
        <polygon points="20,20 50,75 0,75" fill="#7dd3fc" opacity="0.5" />
      </pattern></defs>
      <rect width="100%" height="100%" fill="url(#ice)" />
    </svg>
  ),
  space: (
    <svg className="absolute inset-0 w-full h-full" xmlns="http://www.w3.org/2000/svg">
      {Array.from({ length: 80 }).map((_, i) => (
        <circle
          key={i}
          cx={`${Math.random() * 100}%`}
          cy={`${Math.random() * 100}%`}
          r={Math.random() * 1.5}
          fill="white"
          opacity={Math.random() * 0.6 + 0.1}
        />
      ))}
    </svg>
  ),
};

export function ThemeBackground({ theme }: Props) {
  return <div className="absolute inset-0 pointer-events-none overflow-hidden">{themes[theme]}</div>;
}
