export function getApiHost(): string {
  return localStorage.getItem("apiHost") || "http://localhost:8080";
}
export const PRODUCTION_URL = "https://downsum-production.up.railway.app";
export const LOCAL_URL = "http://localhost:8080";

export const API_HOST = getApiHost();
export const INITIAL_DATE = "1970-01-01T00:00:00Z";
export const FETCH_TIMEOUT_MS = 18000;
