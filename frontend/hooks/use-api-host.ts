import { useEffect, useState } from "react";
import { LOCAL_URL, PRODUCTION_URL } from "@/constants";
import { isLocalEnv } from "@/lib/utils";

const STORAGE_KEY = "apiHost";

export const useApiHost = () => {
  const [apiHost, setApiHost] = useState<string>(() => {
    if (typeof window === "undefined") {
      return PRODUCTION_URL;
    }
    const stored = localStorage.getItem(STORAGE_KEY);
    if (stored) return stored;
    return isLocalEnv ? LOCAL_URL : PRODUCTION_URL;
  });

  useEffect(() => {
    if (typeof window === "undefined") return;
    localStorage.setItem(STORAGE_KEY, apiHost);
  }, [apiHost]);

  const toggleApiHost = () => {
    setApiHost((prev) => (prev === LOCAL_URL ? PRODUCTION_URL : LOCAL_URL));
  };

  return { apiHost, setApiHost, toggleApiHost };
};
