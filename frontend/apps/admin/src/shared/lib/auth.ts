import { normalizeApiBaseUrl } from "@aqua/http"

export function redirectToLogin() {
  // Empty VITE_PASSPORT_URL falls back to same-origin login, which only works
  // behind a single-origin gateway; multi-port deployments must set it.
  const passportOrigin = normalizeApiBaseUrl(import.meta.env.VITE_PASSPORT_URL)
  const loginUrl = `${passportOrigin || window.location.origin}/?from=${encodeURIComponent(window.location.href)}`
  window.location.href = loginUrl
}
