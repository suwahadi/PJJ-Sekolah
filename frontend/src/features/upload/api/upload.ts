import { useMutation } from "@tanstack/react-query";

import { api, query } from "../../../shared/api/client";
import type { FileInfo } from "../../../shared/api/types";

export type UploadPurpose = "material" | "assignment" | "submission" | "question" | "branding";

export function uploadFile(file: File, purpose: UploadPurpose): Promise<FileInfo> {
  const form = new FormData();
  form.append("file", file, file.name);
  return api.upload<FileInfo>(`/uploads${query({ purpose })}`, form);
}

export function useUpload(purpose: UploadPurpose) {
  return useMutation({ mutationFn: (file: File) => uploadFile(file, purpose) });
}

export function downloadUrl(fileId: string, inline = false): string {
  return `/api/v1/files/${fileId}/download${inline ? "?inline=true" : ""}`;
}
