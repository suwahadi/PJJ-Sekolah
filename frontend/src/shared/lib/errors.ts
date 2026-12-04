import { ApiError, NetworkError } from "../api/client";
import { t } from "./i18n";

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError && error.message) {
    return error.message;
  }
  if (error instanceof NetworkError) {
    return t("app.network_error");
  }
  return t("app.error_generic");
}

export function fieldError(error: unknown, field: string): string | undefined {
  return error instanceof ApiError ? error.fields[field] : undefined;
}
