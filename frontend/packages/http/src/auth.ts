import { getCookie, delCookie } from "./cookie"

export const ACCESS_TOKEN_KEY = "access_token"
/** JS-readable refresh cookie; the active refresh token is an HttpOnly cookie set by IAM. */
export const REFRESH_TOKEN_KEY = "refresh_token"

export function hasAuthToken(): boolean {
  const accessToken = getCookie(ACCESS_TOKEN_KEY)
  return Boolean(accessToken?.trim())
}

export function clearAuthTokens(domain?: string | null): void {
  delCookie(ACCESS_TOKEN_KEY, domain)
  // Remove cookies left behind by older versions that stored the refresh token in JS.
  delCookie(REFRESH_TOKEN_KEY, domain)
}
