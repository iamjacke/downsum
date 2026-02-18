import React, {
  createContext,
  useContext,
  useEffect,
  useState,
  useCallback,
  useRef,
  useMemo,
} from "react";
import { UserProfile } from "@/types";
import { useApiHost } from "@/hooks/use-api-host";
import { ApiClient } from "@/lib/api-client";

export type AuthState = "loading" | "authenticated" | "unauthenticated";

interface AuthContextValue {
  authState: AuthState;
  user: UserProfile | null;
  login: () => void;
  logout: () => Promise<void>;
  refreshAuth: () => Promise<boolean>;
  isLoggingOut: boolean;
  authError: string | null;
  clearAuthError: () => void;
  apiClient: ApiClient;
  apiHost: string;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const { apiHost } = useApiHost();
  const [authState, setAuthState] = useState<AuthState>("loading");
  const [user, setUser] = useState<UserProfile | null>(null);
  const [isLoggingOut, setIsLoggingOut] = useState(false);
  const [authError, setAuthError] = useState<string | null>(null);
  const initAttempted = useRef(false);

  // Refresh auth function - defined early so apiClient can use it
  const refreshAuthInternal = useCallback(async (): Promise<boolean> => {
    try {
      const response = await fetch(`${apiHost}/api/v1/auth/refresh`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
      });

      if (response.ok) {
        // Tokens refreshed, fetch user profile
        const meResponse = await fetch(`${apiHost}/api/v1/me`, {
          method: "GET",
          credentials: "include",
          headers: { "Content-Type": "application/json" },
        });

        if (meResponse.ok) {
          const data: UserProfile = await meResponse.json();
          setUser(data);
          setAuthState("authenticated");
          return true;
        }
      }
      return false;
    } catch (error) {
      console.error("[AuthContext] refreshAuth failed:", error);
      return false;
    }
  }, [apiHost]);

  // Create API client instance
  const apiClient = useMemo(() => {
    return new ApiClient({
      baseUrl: apiHost,
      onRefreshNeeded: refreshAuthInternal,
      onAuthFailed: () => {
        setUser(null);
        setAuthState("unauthenticated");
      },
    });
  }, [apiHost, refreshAuthInternal]);

  // Update apiClient config when apiHost changes
  useEffect(() => {
    apiClient.updateConfig({ baseUrl: apiHost });
  }, [apiHost, apiClient]);

  const checkAuth = useCallback(async () => {
    try {
      const response = await fetch(`${apiHost}/api/v1/me`, {
        method: "GET",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
      });

      if (response.ok) {
        const data: UserProfile = await response.json();
        setUser(data);
        setAuthState("authenticated");
        return true;
      } else if (response.status === 401) {
        // Try to refresh token
        const refreshed = await refreshAuthInternal();
        if (!refreshed) {
          setAuthState("unauthenticated");
          setUser(null);
        }
        return refreshed;
      } else {
        setAuthState("unauthenticated");
        setUser(null);
        return false;
      }
    } catch (error) {
      console.error("[AuthContext] checkAuth failed:", error);
      setAuthState("unauthenticated");
      setUser(null);
      return false;
    }
  }, [apiHost, refreshAuthInternal]);

  // Check authentication on mount
  useEffect(() => {
    if (initAttempted.current) return;
    initAttempted.current = true;

    // Check for OAuth return
    const params = new URLSearchParams(window.location.search);
    if (params.get("auth") === "success") {
      const savedPath = sessionStorage.getItem("auth_return_path");
      sessionStorage.removeItem("auth_return_path");
      window.history.replaceState({}, "", savedPath || window.location.pathname);
    } else if (params.get("auth") === "error" || params.get("error")) {
      const reason = params.get("error_description") || params.get("error") || "Login failed";
      setAuthError(reason);
      window.history.replaceState({}, "", window.location.pathname);
    }

    checkAuth();
  }, [checkAuth]);

  const login = useCallback(() => {
    // Fetch the OAuth URL and redirect
    fetch(`${apiHost}/api/v1/auth/login`, {
      method: "GET",
      credentials: "include",
      headers: { "Content-Type": "application/json" },
    })
      .then((res) => res.json())
      .then((data) => {
        if (data.url) {
          // Store current location for return after OAuth
          sessionStorage.setItem("auth_return_path", window.location.pathname);
          window.location.href = data.url;
        }
      })
      .catch((error) => {
        console.error("[AuthContext] login failed:", error);
      });
  }, [apiHost]);

  const logout = useCallback(async () => {
    setIsLoggingOut(true);
    try {
      await fetch(`${apiHost}/api/v1/auth/logout`, {
        method: "POST",
        credentials: "include",
        headers: { "Content-Type": "application/json" },
      });
      setUser(null);
      setAuthState("unauthenticated");
    } catch (error) {
      console.error("[AuthContext] logout failed:", error);
      throw error;
    } finally {
      setIsLoggingOut(false);
    }
  }, [apiHost]);

  const clearAuthError = useCallback(() => setAuthError(null), []);

  return (
    <AuthContext.Provider
      value={{
        authState,
        user,
        login,
        logout,
        refreshAuth: refreshAuthInternal,
        isLoggingOut,
        authError,
        clearAuthError,
        apiClient,
        apiHost,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used within an AuthProvider");
  }
  return context;
}

// Convenience hook to get just the API client
export function useApiClient() {
  const { apiClient } = useAuth();
  return apiClient;
}
