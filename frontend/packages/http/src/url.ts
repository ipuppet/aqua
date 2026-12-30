/**
 * Normalize the API base URL supplied through VITE_API.
 *
 * The value is used as-is apart from trimming whitespace and trailing slashes:
 * an absolute origin such as `http://localhost:8080` or
 * `https://api.example.com`, a path prefix such as `/api`, or `""` for
 * same-origin. A bare hostname such as `api.example.com` or `localhost:8080`
 * gains an explicit scheme (`https://`, or `http://` for localhost) so a
 * missing scheme cannot silently become a path on the page's own origin.
 */
const BARE_HOST = /^(?:localhost|(?:[a-z0-9-]+\.)+[a-z]{2,})(?::\d+)?(?:\/|$)/i

export function normalizeApiBaseUrl(value?: string): string {
  const normalized = (value ?? "").trim().replace(/\/+$/, "")
  if (!normalized || normalized.startsWith("/") || /^[a-z][a-z0-9+.-]*:\/\//i.test(normalized)) {
    return normalized
  }
  if (BARE_HOST.test(normalized)) {
    return `${normalized.startsWith("localhost") ? "http" : "https"}://${normalized}`
  }
  return normalized
}

/** API base URL supplied through VITE_API. */
export function getApiBaseUrl(): string {
  return normalizeApiBaseUrl(import.meta.env.VITE_API)
}
