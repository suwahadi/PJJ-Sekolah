import { type APIRequestContext, request } from "@playwright/test";

export const API_ORIGIN = process.env.E2E_API_ORIGIN ?? "http://localhost:8080";

export class ApiClient {
  private constructor(private readonly context: APIRequestContext) {}

  static async signIn(identifier: string, password: string): Promise<ApiClient> {
    const context = await request.newContext({ baseURL: `${API_ORIGIN}/api/v1/` });
    const client = new ApiClient(context);
    await client.call("GET", "settings/public");
    await client.call("POST", "auth/login", { identifier, password });
    return client;
  }

  async call<T = unknown>(method: string, path: string, body?: unknown): Promise<T> {
    const state = await this.context.storageState();
    const csrf = state.cookies.find((cookie) => cookie.name === "pjj_csrf")?.value;
    const response = await this.context.fetch(path, {
      method,
      headers: csrf ? { "X-CSRF-Token": csrf } : {},
      ...(body === undefined ? {} : { data: body }),
    });
    if (!response.ok()) {
      throw new Error(`${method} ${path} -> ${response.status()} ${await response.text()}`);
    }
    const text = await response.text();
    return (text ? (JSON.parse(text) as { data: T }).data : null) as T;
  }

  async dispose(): Promise<void> {
    await this.context.dispose();
  }
}
