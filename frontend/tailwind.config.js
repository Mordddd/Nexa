/** @type {import('tailwindcss').Config} */
export default {
  darkMode: ["class"],
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        bg: "#141415",
        surface: "#19191b",
        elevated: "#232325",
        line: "rgba(237,237,237,0.08)",
        accent: "#E8A33D",
        accentDark: "#C98A2E",
        ink: "#ededed",
        muted: "#a1a1a6",
        faint: "#85858b",
        success: "#4cc38a",
        warning: "#E5A83B",
        error: "#e5484d",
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
