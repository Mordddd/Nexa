/** @type {import('tailwindcss').Config} */
export default {
  darkMode: ["class"],
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        bg: "#080B14",
        surface: "#101522",
        elevated: "#161D2D",
        line: "rgba(245,247,255,0.08)",
        accent: "#8B7CFF",
        accentDark: "#6F63E6",
        secondary: "#55D6FF",
        ink: "#F5F7FF",
        muted: "#929BB0",
        faint: "#6B7386",
        success: "#36D399",
        warning: "#FBBF24",
        error: "#FB7185",
      },
      fontFamily: {
        sans: ["Inter", "system-ui", "-apple-system", "sans-serif"],
        mono: ["JetBrains Mono", "ui-monospace", "SFMono-Regular", "monospace"],
      },
      borderRadius: { sm: "8px", md: "12px", lg: "16px" },
      boxShadow: { card: "0 1px 2px rgba(0,0,0,0.3)" },
    },
  },
  plugins: [],
};
