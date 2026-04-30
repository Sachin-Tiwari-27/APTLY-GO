/** @type {import('tailwindcss').Config} */
module.exports = {
  content: ["./src/**/*.{js,ts,jsx,tsx,mdx}"],
  theme: {
    extend: {
      colors: {
        brand: {
          50:  "#eff6ff",
          100: "#dbeafe",
          500: "#3b82f6",
          600: "#2563eb",
          700: "#1d4ed8",
          900: "#1e3a8a",
        },
        node: {
          locked:      "#6b7280",
          available:   "#3b82f6",
          in_progress: "#f59e0b",
          completed:   "#10b981",
          failed:      "#ef4444",
          skipped:     "#8b5cf6",
        },
      },
      animation: {
        "pulse-slow": "pulse 3s cubic-bezier(0.4, 0, 0.6, 1) infinite",
        "bounce-in":  "bounceIn 0.5s ease-out",
        "slide-up":   "slideUp 0.3s ease-out",
        "glow":       "glow 2s ease-in-out infinite alternate",
      },
      keyframes: {
        bounceIn: {
          "0%":   { transform: "scale(0.3)", opacity: "0" },
          "50%":  { transform: "scale(1.05)" },
          "70%":  { transform: "scale(0.9)" },
          "100%": { transform: "scale(1)", opacity: "1" },
        },
        slideUp: {
          "0%":   { transform: "translateY(20px)", opacity: "0" },
          "100%": { transform: "translateY(0)", opacity: "1" },
        },
        glow: {
          "0%":   { boxShadow: "0 0 5px rgba(59,130,246,0.4)" },
          "100%": { boxShadow: "0 0 20px rgba(59,130,246,0.8)" },
        },
      },
    },
  },
  plugins: [],
};
