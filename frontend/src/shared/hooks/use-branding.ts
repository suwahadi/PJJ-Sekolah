import { useQuery } from "@tanstack/react-query";
import { useEffect } from "react";

import { api } from "../api/client";
import type { PublicSettings } from "../api/types";

export function usePublicSettings() {
  return useQuery({
    queryKey: ["settings", "public"],
    queryFn: () => api.get<PublicSettings>("/settings/public"),
    staleTime: 5 * 60_000,
  });
}

export function useBranding() {
  const settings = usePublicSettings();
  const appName = settings.data?.["branding.app_name"];
  const color = settings.data?.["branding.primary_color"];
  useEffect(() => {
    if (appName) {
      document.title = appName;
    }
    if (color) {
      document.documentElement.style.setProperty("--brand-primary", color);
      document.querySelector('meta[name="theme-color"]')?.setAttribute("content", color);
    }
  }, [appName, color]);
}
