import { useQuery } from "@tanstack/react-query";
import { useEffect } from "react";

import { api } from "../api/client";
import type { PublicSettings } from "../api/types";
import { brandPalette } from "../lib/color";
import { setTimeZone } from "../lib/format";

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
  const timeZone = settings.data?.["academic.timezone"];
  useEffect(() => {
    setTimeZone(timeZone);
  }, [timeZone]);
  useEffect(() => {
    if (appName) {
      document.title = appName;
    }
    const palette = color ? brandPalette(color) : null;
    if (!palette) {
      return;
    }
    const root = document.documentElement.style;
    root.setProperty("--brand-primary", palette.primary);
    root.setProperty("--brand-on", palette.on);
    root.setProperty("--brand-text", palette.text);
    root.setProperty("--brand-soft", palette.soft);
    document.querySelector('meta[name="theme-color"]')?.setAttribute("content", palette.primary);
  }, [appName, color]);
}
