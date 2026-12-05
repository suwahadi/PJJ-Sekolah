import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { api } from "../../../shared/api/client";
import type { SettingGroup } from "../../../shared/api/types";

const settingsKey = ["admin", "settings"] as const;

export function useSettingGroups() {
  return useQuery({
    queryKey: settingsKey,
    queryFn: () => api.get<SettingGroup[]>("/admin/settings"),
  });
}

export function useSaveSettings(group: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (values: Record<string, unknown>) =>
      api.patch<SettingGroup>(`/admin/settings/${group}`, { values }),
    onSuccess: async (saved) => {
      client.setQueryData<SettingGroup[]>(settingsKey, (groups) =>
        groups?.map((item) => (item.group === saved.group ? saved : item)),
      );
      await client.invalidateQueries({ queryKey: ["settings", "public"] });
    },
  });
}
