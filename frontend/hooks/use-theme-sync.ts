import { useEffect, useRef } from "react";
import { useAuth } from "@/contexts/AuthContext";
import { useTheme, type ThemeName, type ColorMode } from "@/components/theme-provider";

const SYNC_DEBOUNCE_MS = 1000;

/**
 * Syncs theme settings with the backend when authenticated.
 * - On auth: fetches user settings and applies theme/colorMode
 * - On change: debounced PUT to save settings
 * - Unauthenticated: localStorage only (handled by ThemeProvider)
 */
export function useThemeSync() {
  const { authState, apiClient } = useAuth();
  const { theme, colorMode, setTheme, setColorMode } = useTheme();
  const hasFetched = useRef(false);
  const saveTimeout = useRef<ReturnType<typeof setTimeout>>();

  // Fetch settings from backend on auth
  useEffect(() => {
    if (authState !== "authenticated" || hasFetched.current) return;
    hasFetched.current = true;

    apiClient
      .get("/api/v1/user/settings")
      .then((res) => {
        if (!res.ok) return;
        return res.json();
      })
      .then((data) => {
        if (!data) return;
        if (data.theme && data.theme !== "default" && data.theme !== theme) {
          setTheme(data.theme as ThemeName);
        }
        if (data.color_mode && data.color_mode !== colorMode) {
          setColorMode(data.color_mode as ColorMode);
        }
      })
      .catch((err) => {
        console.warn("[useThemeSync] failed to fetch settings:", err);
      });
  }, [authState]);

  // Save settings to backend on change (debounced)
  useEffect(() => {
    if (authState !== "authenticated" || !hasFetched.current) return;

    if (saveTimeout.current) {
      clearTimeout(saveTimeout.current);
    }

    saveTimeout.current = setTimeout(() => {
      apiClient
        .put("/api/v1/user/settings", {
          theme,
          color_mode: colorMode,
        })
        .catch((err) => {
          console.warn("[useThemeSync] failed to save settings:", err);
        });
    }, SYNC_DEBOUNCE_MS);

    return () => {
      if (saveTimeout.current) {
        clearTimeout(saveTimeout.current);
      }
    };
  }, [authState, theme, colorMode]);
}
