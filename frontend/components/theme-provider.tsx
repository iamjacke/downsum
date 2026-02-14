import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";

export type ThemeName = "default" | "minimal" | "warm";
export type ColorMode = "light" | "dark" | "system";

interface ThemeContextValue {
  theme: ThemeName;
  colorMode: ColorMode;
  resolvedMode: "light" | "dark";
  setTheme: (t: ThemeName) => void;
  setColorMode: (m: ColorMode) => void;
}

const ThemeContext = createContext<ThemeContextValue | null>(null);

const THEME_KEY = "ds-theme";
const COLOR_MODE_KEY = "ds-color-mode";

function getSystemPreference(): "light" | "dark" {
  if (typeof window === "undefined") return "light";
  return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

function applyToDOM(theme: ThemeName, resolved: "light" | "dark") {
  const el = document.documentElement;
  // Remove all theme classes
  el.classList.remove("theme-default", "theme-minimal", "theme-warm", "dark");
  // Apply theme class
  el.classList.add(`theme-${theme}`);
  // Apply dark if needed
  if (resolved === "dark") {
    el.classList.add("dark");
  }
}

export const ThemeProvider = ({ children }: { children: React.ReactNode }) => {
  const [theme, setThemeState] = useState<ThemeName>(() => {
    const saved = localStorage.getItem(THEME_KEY);
    if (saved === "default" || saved === "minimal" || saved === "warm") return saved;
    return "default";
  });

  const [colorMode, setColorModeState] = useState<ColorMode>(() => {
    const saved = localStorage.getItem(COLOR_MODE_KEY);
    if (saved === "light" || saved === "dark" || saved === "system") return saved;
    // Migrate from old "theme" key (was "dark"/"light")
    const oldTheme = localStorage.getItem("theme");
    if (oldTheme === "dark" || oldTheme === "light") {
      localStorage.removeItem("theme");
      return oldTheme;
    }
    return "system";
  });

  const [systemPref, setSystemPref] = useState<"light" | "dark">(getSystemPreference);

  const resolvedMode = colorMode === "system" ? systemPref : colorMode;

  // Listen for system theme changes
  useEffect(() => {
    const media = window.matchMedia("(prefers-color-scheme: dark)");
    const handler = (e: MediaQueryListEvent) => setSystemPref(e.matches ? "dark" : "light");
    media.addEventListener("change", handler);
    return () => media.removeEventListener("change", handler);
  }, []);

  // Apply to DOM whenever theme or resolved mode changes
  useEffect(() => {
    applyToDOM(theme, resolvedMode);
  }, [theme, resolvedMode]);

  const setTheme = useCallback((t: ThemeName) => {
    setThemeState(t);
    localStorage.setItem(THEME_KEY, t);
  }, []);

  const setColorMode = useCallback((m: ColorMode) => {
    setColorModeState(m);
    localStorage.setItem(COLOR_MODE_KEY, m);
  }, []);

  const value = useMemo<ThemeContextValue>(
    () => ({ theme, colorMode, resolvedMode, setTheme, setColorMode }),
    [theme, colorMode, resolvedMode, setTheme, setColorMode]
  );

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
};

export function useTheme() {
  const ctx = useContext(ThemeContext);
  if (!ctx) throw new Error("useTheme must be used within ThemeProvider");
  return ctx;
}

// Backward-compatible exports
export const toggleTheme = () => {
  const isDark = document.documentElement.classList.contains("dark");
  const newMode = isDark ? "light" : "dark";
  localStorage.setItem(COLOR_MODE_KEY, newMode);
  // Apply immediately
  if (newMode === "dark") {
    document.documentElement.classList.add("dark");
  } else {
    document.documentElement.classList.remove("dark");
  }
};

export const getTheme = () => {
  return document.documentElement.classList.contains("dark") ? "dark" : "light";
};
