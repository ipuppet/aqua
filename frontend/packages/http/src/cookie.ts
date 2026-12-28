export type CookieOptions = {
  /** Empty/undefined = host-only cookie (no Domain attribute). */
  domain?: string
}

let defaultDomain: string | undefined

/**
 * Set the default Domain attribute for subsequent set/del cookie calls.
 * Pass "" or omit to use host-only cookies (local / preview).
 */
export function configureCookies(options: CookieOptions = {}): void {
  defaultDomain = options.domain || undefined
}

export function getCookieDomain(): string | undefined {
  return defaultDomain
}

function resolveDomain(domain?: string | null): string | undefined {
  if (domain === null) return undefined
  if (domain !== undefined) return domain || undefined
  return defaultDomain
}

function isLocalOrPrivateHost(hostname: string): boolean {
  const host = hostname.toLowerCase().replace(/^\[|\]$/g, "")
  if (host === "localhost" || host.endsWith(".localhost")) return true
  if (host === "::1" || host.startsWith("fc") || host.startsWith("fd") || host.startsWith("fe80:")) return true
  if (host.endsWith(".local") || host.endsWith(".internal")) return true
  const parts = host.split(".")
  if (parts.length !== 4 || parts.some(part => !/^\d{1,3}$/.test(part) || Number(part) > 255)) return false
  const [a, b] = parts.map(Number)
  return (
    a === 10 || a === 127 || (a === 172 && b >= 16 && b <= 31) || (a === 192 && b === 168) || (a === 169 && b === 254)
  )
}

function shouldUseSecureCookies(): boolean {
  if (typeof window === "undefined") return true
  if (window.location.protocol === "https:") return true
  // Fail closed on plain HTTP to public hostnames; loopback and private
  // network hosts keep working so the bundled HTTP demo can log in.
  return !isLocalOrPrivateHost(window.location.hostname)
}

function securityAttrs(): string {
  return shouldUseSecureCookies() ? "; Secure; SameSite=Lax" : "; SameSite=Lax"
}

export function getCookie(name: string): string | null {
  if (typeof document === "undefined") return null
  const value = `; ${document.cookie}`
  const parts = value.split(`; ${name}=`)
  if (parts.length === 2) return parts.pop()?.split(";").shift() ?? null
  return null
}

export function setCookie(name: string, value: string, days?: number, domain?: string | null): void {
  if (typeof document === "undefined") return
  let expires = ""
  if (days != null) {
    const date = new Date()
    date.setTime(date.getTime() + days * 24 * 60 * 60 * 1000)
    expires = `; expires=${date.toUTCString()}`
  }
  const resolved = resolveDomain(domain)
  const domainStr = resolved ? `; domain=${resolved}` : ""
  document.cookie = `${name}=${value}${expires}; path=/${domainStr}${securityAttrs()}`
}

export function delCookie(name: string, domain?: string | null): void {
  if (typeof document === "undefined") return
  const resolved = resolveDomain(domain)
  const domainStr = resolved ? `; domain=${resolved}` : ""
  document.cookie = `${name}=; expires=Thu, 01 Jan 1970 00:00:00 GMT; path=/${domainStr}${securityAttrs()}`
}
