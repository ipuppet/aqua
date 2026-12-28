/**
 * Normalize the API base URL supplied through VITE_API.
 *
 * The value is used as-is apart from trimming whitespace and trailing slashes:
 * an absolute origin such as `http://localhost:8080` or
 * `https://api.example.com`, a path prefix such as `/api`, or `""` for
 * same-origin. No scheme, hostname or port is derived from it.
 */
export function normalizeApiBaseUrl(value?: string): string {
  return (value ?? "").trim().replace(/\/+$/, "")
}

/** API base URL supplied through VITE_API. */
export function getApiBaseUrl(): string {
  return normalizeApiBaseUrl(import.meta.env.VITE_API)
}
