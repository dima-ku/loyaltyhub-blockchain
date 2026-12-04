/** An error from the API ({error:{code,message},request_id}) or from the network (status 0). */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly requestId?: string;

  constructor(status: number, code: string, message: string, requestId?: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.requestId = requestId;
  }
}

export interface ApiClientOptions {
  /** Base path of the API, same origin: the dev server and nginx proxy it to the Go service. */
  base?: string;
  getToken?: () => string | null;
  /** Called when an authenticated request gets 401: the token expired or is invalid. */
  onUnauthorized?: () => void;
  fetch?: typeof fetch;
}

export type Method = "GET" | "POST" | "PATCH";

export interface ApiClient {
  request<T>(method: Method, path: string, body?: unknown, signal?: AbortSignal): Promise<T>;
}

export function createApiClient(options: ApiClientOptions = {}): ApiClient {
  const base = options.base ?? "/api/v1";
  const doFetch = options.fetch ?? ((input, init) => globalThis.fetch(input, init));

  return {
    async request<T>(method: Method, path: string, body?: unknown, signal?: AbortSignal) {
      const token = options.getToken?.() ?? null;
      const headers: Record<string, string> = { accept: "application/json" };
      if (body !== undefined) headers["content-type"] = "application/json";
      if (token) headers.authorization = `Bearer ${token}`;

      let response: Response;
      try {
        response = await doFetch(base + path, {
          method,
          headers,
          body: body === undefined ? undefined : JSON.stringify(body),
          signal,
        });
      } catch (error) {
        if (signal?.aborted) throw error;
        throw new ApiError(0, "network_error", "The service is unavailable");
      }

      const text = await response.text();
      let data: unknown = null;
      if (text) {
        try {
          data = JSON.parse(text);
        } catch {
          data = null;
        }
      }

      if (!response.ok) {
        // Any 401 outside /auth/ means the session is over, also when the stored token had
        // already expired and was dropped before the request (no Authorization header sent).
        if (response.status === 401 && !path.startsWith("/auth/")) options.onUnauthorized?.();
        throw toApiError(response.status, data);
      }
      return data as T;
    },
  };
}

function toApiError(status: number, data: unknown): ApiError {
  if (data && typeof data === "object" && "error" in data) {
    const body = data as { error?: { code?: unknown; message?: unknown }; request_id?: unknown };
    const code = typeof body.error?.code === "string" ? body.error.code : `http_${status}`;
    const message = typeof body.error?.message === "string" ? body.error.message : `HTTP ${status}`;
    const requestId = typeof body.request_id === "string" ? body.request_id : undefined;
    return new ApiError(status, code, message, requestId);
  }
  // No API error body: a proxy error page or an empty 502, so the Go service is not reachable.
  return new ApiError(status, "network_error", "The service is unavailable");
}
