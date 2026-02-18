type RefreshCallback = () => Promise<boolean>;
type AuthFailedCallback = () => void;

interface ApiClientConfig {
  baseUrl: string;
  onRefreshNeeded: RefreshCallback;
  onAuthFailed: AuthFailedCallback;
}

// Custom error for auth failures
export class AuthError extends Error {
  status: number;

  constructor(message: string, status: number) {
    super(message);
    this.name = "AuthError";
    this.status = status;
  }
}

// Custom error for rate limiting
export class RateLimitError extends Error {
  resetAt: number | null;

  constructor(resetAt: number | null) {
    super("Rate limit exceeded");
    this.name = "RateLimitError";
    this.resetAt = resetAt;
  }
}

class ApiClient {
  private config: ApiClientConfig;
  private refreshPromise: Promise<boolean> | null = null;

  constructor(config: ApiClientConfig) {
    this.config = config;
  }

  updateConfig(config: Partial<ApiClientConfig>) {
    this.config = { ...this.config, ...config };
  }

  private async executeWithRetry(
    url: string,
    options: RequestInit = {}
  ): Promise<Response> {
    const fullUrl = url.startsWith("http")
      ? url
      : `${this.config.baseUrl}${url}`;

    const response = await fetch(fullUrl, {
      ...options,
      credentials: "include",
      headers: {
        "Content-Type": "application/json",
        ...options.headers,
      },
    });

    // Handle 429 - rate limited
    if (response.status === 429) {
      const resetHeader = response.headers.get("X-RateLimit-Reset");
      const resetAt = resetHeader ? parseInt(resetHeader, 10) * 1000 : null;
      throw new RateLimitError(resetAt);
    }

    // Handle 401 - try to refresh token
    if (response.status === 401) {
      const refreshed = await this.handleTokenRefresh();

      if (refreshed) {
        // Retry the original request
        return fetch(fullUrl, {
          ...options,
          credentials: "include",
          headers: {
            "Content-Type": "application/json",
            ...options.headers,
          },
        });
      } else {
        // Refresh failed, notify auth context
        this.config.onAuthFailed();
        throw new AuthError("Authentication failed", 401);
      }
    }

    // Handle 403 - forbidden, user not authorized for this resource
    if (response.status === 403) {
      this.config.onAuthFailed();
      throw new AuthError("Access forbidden", 403);
    }

    return response;
  }

  private async handleTokenRefresh(): Promise<boolean> {
    // If already refreshing, wait for that promise
    if (this.refreshPromise) {
      return this.refreshPromise;
    }

    // Start refresh
    this.refreshPromise = this.config.onRefreshNeeded();

    try {
      const result = await this.refreshPromise;
      return result;
    } finally {
      this.refreshPromise = null;
    }
  }

  async get(url: string, options: RequestInit = {}): Promise<Response> {
    return this.executeWithRetry(url, { ...options, method: "GET" });
  }

  async post(
    url: string,
    body?: unknown,
    options: RequestInit = {}
  ): Promise<Response> {
    return this.executeWithRetry(url, {
      ...options,
      method: "POST",
      body: body ? JSON.stringify(body) : undefined,
    });
  }

  async put(
    url: string,
    body?: unknown,
    options: RequestInit = {}
  ): Promise<Response> {
    return this.executeWithRetry(url, {
      ...options,
      method: "PUT",
      body: body ? JSON.stringify(body) : undefined,
    });
  }

  async delete(url: string, options: RequestInit = {}): Promise<Response> {
    return this.executeWithRetry(url, { ...options, method: "DELETE" });
  }

  // For requests that should work for guests (no 401 retry)
  // But still notify on auth errors so UI can react
  async getPublic(url: string, options: RequestInit = {}): Promise<Response> {
    const fullUrl = url.startsWith("http")
      ? url
      : `${this.config.baseUrl}${url}`;

    const response = await fetch(fullUrl, {
      ...options,
      method: "GET",
      credentials: "include",
      headers: {
        "Content-Type": "application/json",
        ...options.headers,
      },
    });

    // Handle 429 - rate limited
    if (response.status === 429) {
      const resetHeader = response.headers.get("X-RateLimit-Reset");
      const resetAt = resetHeader ? parseInt(resetHeader, 10) * 1000 : null;
      throw new RateLimitError(resetAt);
    }

    // For public endpoints, 401/403 means the endpoint requires auth
    // Notify auth context so it can show login UI
    if (response.status === 401 || response.status === 403) {
      this.config.onAuthFailed();
      throw new AuthError(
        response.status === 401 ? "Authentication required" : "Access forbidden",
        response.status
      );
    }

    return response;
  }
}

// Singleton instance - will be configured by AuthProvider
let apiClientInstance: ApiClient | null = null;

export function initApiClient(config: ApiClientConfig): ApiClient {
  apiClientInstance = new ApiClient(config);
  return apiClientInstance;
}

export function getApiClient(): ApiClient | null {
  return apiClientInstance;
}

export { ApiClient };
export type { ApiClientConfig };
