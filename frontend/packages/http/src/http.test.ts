import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import {
  ACCESS_TOKEN_KEY,
  REFRESH_TOKEN_KEY,
  clearAuthTokens,
  configureCookies,
  createAquaClient,
  delCookie,
  getCookie,
  normalizeApiBaseUrl,
  setCookie
} from "./index"

function installCookieJar(hostname = "admin.example.com", protocol = "http:") {
  const jar = new Map<string, string>()
  const writes: string[] = []
  Object.defineProperty(globalThis, "document", {
    configurable: true,
    value: {
      get cookie() {
        return Array.from(jar.entries())
          .map(([k, v]) => `${k}=${v}`)
          .join("; ")
      },
      set cookie(raw: string) {
        writes.push(raw)
        const [pair] = raw.split(";")
        const eq = pair.indexOf("=")
        const name = pair.slice(0, eq).trim()
        const value = pair.slice(eq + 1).trim()
        if (raw.includes("expires=Thu, 01 Jan 1970")) jar.delete(name)
        else jar.set(name, value)
      }
    }
  })
  Object.defineProperty(globalThis, "window", {
    configurable: true,
    value: { location: { hostname, protocol } }
  })
  return { jar, writes }
}

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" }
  })
}

describe("cookies", () => {
  afterEach(() => configureCookies({ domain: "" }))

  it("writes domain + Secure; SameSite=Lax on HTTPS", () => {
    const { writes } = installCookieJar("admin.example.com", "https:")
    configureCookies({ domain: ".example.com" })
    setCookie("k", "v", 1)
    expect(writes[0]).toContain("domain=.example.com")
    expect(writes[0]).toContain("Secure")
    expect(writes[0]).toContain("SameSite=Lax")
  })

  it("uses non-Secure cookies over HTTP on loopback and private hosts", () => {
    for (const host of ["localhost", "127.0.0.1", "192.168.1.8", "10.0.0.5", "172.16.0.9"]) {
      const { writes } = installCookieJar(host, "http:")
      configureCookies({ domain: "" })
      setCookie("k", "v", 1)
      expect(writes[0]).not.toContain("domain=")
      expect(writes[0]).toContain("SameSite=Lax")
      expect(writes[0]).not.toContain("Secure")
    }
  })

  it("keeps Secure over HTTP on public hostnames (fail closed)", () => {
    const { writes } = installCookieJar("admin.example.com", "http:")
    configureCookies({ domain: "" })
    setCookie("k", "v", 1)
    expect(writes[0]).toContain("Secure")
    expect(writes[0]).toContain("SameSite=Lax")
  })

  it("round-trips get/set/del and clearAuthTokens also removes legacy refresh cookie", () => {
    installCookieJar()
    configureCookies({ domain: "" })
    setCookie(ACCESS_TOKEN_KEY, "a")
    setCookie(REFRESH_TOKEN_KEY, "r")
    expect(getCookie(ACCESS_TOKEN_KEY)).toBe("a")
    delCookie(ACCESS_TOKEN_KEY)
    expect(getCookie(ACCESS_TOKEN_KEY)).toBeNull()
    setCookie(ACCESS_TOKEN_KEY, "a2")
    clearAuthTokens()
    expect(getCookie(ACCESS_TOKEN_KEY)).toBeNull()
    expect(getCookie(REFRESH_TOKEN_KEY)).toBeNull()
  })
})

describe("normalizeApiBaseUrl", () => {
  it("keeps the configured base URL unchanged", () => {
    expect(normalizeApiBaseUrl("http://localhost:8080")).toBe("http://localhost:8080")
    expect(normalizeApiBaseUrl("https://api.example.com")).toBe("https://api.example.com")
    expect(normalizeApiBaseUrl("/api")).toBe("/api")
    expect(normalizeApiBaseUrl("http://localhost:8080/")).toBe("http://localhost:8080")
    expect(normalizeApiBaseUrl("")).toBe("")
    expect(normalizeApiBaseUrl()).toBe("")
  })

  it("adds a scheme to a bare hostname instead of treating it as a path", () => {
    expect(normalizeApiBaseUrl("api.samuelwei.dev")).toBe("https://api.samuelwei.dev")
    expect(normalizeApiBaseUrl("api.example.com/")).toBe("https://api.example.com")
    expect(normalizeApiBaseUrl("api.example.com:8443/v1")).toBe("https://api.example.com:8443/v1")
    expect(normalizeApiBaseUrl("localhost:8080")).toBe("http://localhost:8080")
  })
})

describe("createAquaClient", () => {
  beforeEach(() => {
    installCookieJar()
    configureCookies({ domain: "" })
    vi.stubEnv("VITE_API", "https://api.example")
    vi.restoreAllMocks()
  })

  afterEach(() => {
    vi.unstubAllEnvs()
    vi.unstubAllGlobals()
  })

  it("authMode=none attaches the token and does not refresh on 401", async () => {
    setCookie(ACCESS_TOKEN_KEY, "at")

    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const request = input instanceof Request ? input : new Request(String(input))
      expect(request.headers.get("Authorization")).toBe("Bearer at")
      expect(request.credentials).toBe("include")
      return jsonResponse(401, { message: "expired" })
    })
    vi.stubGlobal("fetch", fetchMock)

    const client = createAquaClient({
      authMode: "none"
    })
    const { response, error } = await client.GET("/v1/about")
    expect(response.status).toBe(401)
    expect(error).toBeDefined()
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })

  it("authMode=refresh single-flights concurrent 401s into one cookie-based refresh", async () => {
    // No JS refresh_token cookie exists: the browser sends the HttpOnly cookie
    // automatically with credentials:"include".
    setCookie(ACCESS_TOKEN_KEY, "old")

    let refreshCalls = 0
    const refreshRequests: Request[] = []
    const fetchMock = vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
      const request = input instanceof Request ? input : new Request(String(input), init)
      const url = request.url

      if (url.endsWith("/v1/auth/token")) {
        refreshCalls += 1
        refreshRequests.push(request.clone())
        await new Promise(r => setTimeout(r, 30))
        return jsonResponse(200, { accessToken: "new-at", refreshToken: "new-rt" })
      }

      if (request.headers.get("Authorization") === "Bearer new-at") {
        return jsonResponse(200, { articles: [] })
      }
      return jsonResponse(401, { message: "expired" })
    })
    vi.stubGlobal("fetch", fetchMock)

    const client = createAquaClient({
      authMode: "refresh"
    })

    const [a, b] = await Promise.all([client.GET("/v1/about"), client.GET("/v1/tags")])
    expect(a.error).toBeUndefined()
    expect(b.error).toBeUndefined()
    expect(refreshCalls).toBe(1)
    expect(getCookie(ACCESS_TOKEN_KEY)).toBe("new-at")
    expect(refreshRequests).toHaveLength(1)
    const refreshRequest = refreshRequests[0]!
    expect(refreshRequest.url).toBe("https://api.example/v1/auth/token")
    expect(refreshRequest.credentials).toBe("include")
    const refreshBody = JSON.parse(await refreshRequest.text())
    expect(refreshBody).toEqual({ accessToken: "old" })
    expect(refreshBody).not.toHaveProperty("refreshToken")
    // The refresh token from the response must never be copied into JS cookies.
    expect(getCookie(REFRESH_TOKEN_KEY)).toBeNull()
  })

  it("authMode=refresh parses string exp from protojson for cookie lifetime", async () => {
    const { writes } = installCookieJar()
    setCookie(ACCESS_TOKEN_KEY, "old")

    const expSeconds = Math.floor(Date.now() / 1000) + 10 * 60
    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const request = input instanceof Request ? input : new Request(String(input))
      if (request.url.endsWith("/v1/auth/token")) {
        return jsonResponse(200, { accessToken: "new-at", refreshToken: "new-rt", exp: String(expSeconds) })
      }
      return request.headers.get("Authorization") === "Bearer new-at"
        ? jsonResponse(200, { articles: [] })
        : jsonResponse(401, { message: "expired" })
    })
    vi.stubGlobal("fetch", fetchMock)

    const client = createAquaClient({
      authMode: "refresh"
    })

    await client.GET("/v1/about")

    const accessCookie = writes.find(write => write.startsWith(`${ACCESS_TOKEN_KEY}=new-at`))
    expect(accessCookie).toBeDefined()
    const expiresAt = Date.parse(/expires=([^;]+)/.exec(accessCookie ?? "")?.[1] ?? "")
    expect(expiresAt).toBeGreaterThan(Date.now() + 9 * 60 * 1000)
    expect(expiresAt).toBeLessThan(Date.now() + 11 * 60 * 1000)
    expect(getCookie(REFRESH_TOKEN_KEY)).toBeNull()
  })

  it("authMode=refresh clears session and notifies onAuthFailure on 401/403 refresh failure", async () => {
    setCookie(ACCESS_TOKEN_KEY, "at")
    setCookie(REFRESH_TOKEN_KEY, "legacy-rt")

    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const request = input instanceof Request ? input : new Request(String(input))
      if (request.url.endsWith("/v1/auth/token")) {
        return jsonResponse(401, { message: "refresh unauthorized" })
      }
      return jsonResponse(401, { message: "expired" })
    })
    vi.stubGlobal("fetch", fetchMock)

    const onAuthFailure = vi.fn()
    const onRefreshError = vi.fn()
    const client = createAquaClient({
      authMode: "refresh",
      onAuthFailure,
      onRefreshError
    })

    await client.GET("/v1/about")
    await client.GET("/v1/about")
    expect(onAuthFailure).toHaveBeenCalledTimes(1)
    expect(onAuthFailure.mock.calls[0]?.[0]).toContain("refresh unauthorized")
    expect(onRefreshError).not.toHaveBeenCalled()
    expect(getCookie(ACCESS_TOKEN_KEY)).toBeNull()
    expect(getCookie(REFRESH_TOKEN_KEY)).toBeNull()
  })

  it("authMode=refresh keeps login state and calls onRefreshError on 500", async () => {
    setCookie(ACCESS_TOKEN_KEY, "at")

    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const request = input instanceof Request ? input : new Request(String(input))
      if (request.url.endsWith("/v1/auth/token")) {
        return jsonResponse(500, { message: "refresh boom" })
      }
      return jsonResponse(401, { message: "expired" })
    })
    vi.stubGlobal("fetch", fetchMock)

    const onAuthFailure = vi.fn()
    const onRefreshError = vi.fn()
    const client = createAquaClient({
      authMode: "refresh",
      onAuthFailure,
      onRefreshError
    })

    const { response } = await client.GET("/v1/about")
    expect(response.status).toBe(401)
    expect(onAuthFailure).not.toHaveBeenCalled()
    expect(onRefreshError).toHaveBeenCalledTimes(1)
    expect(onRefreshError.mock.calls[0]?.[0]).toContain("refresh boom")
    expect(getCookie(ACCESS_TOKEN_KEY)).toBe("at")
  })

  it("authMode=refresh treats network failure during refresh as transient", async () => {
    setCookie(ACCESS_TOKEN_KEY, "at")

    const fetchMock = vi.fn(async (input: RequestInfo | URL) => {
      const request = input instanceof Request ? input : new Request(String(input))
      if (request.url.endsWith("/v1/auth/token")) {
        throw new TypeError("Failed to fetch")
      }
      return jsonResponse(401, { message: "expired" })
    })
    vi.stubGlobal("fetch", fetchMock)

    const onAuthFailure = vi.fn()
    const onRefreshError = vi.fn()
    const client = createAquaClient({
      authMode: "refresh",
      onAuthFailure,
      onRefreshError
    })

    await client.GET("/v1/about")
    expect(onAuthFailure).not.toHaveBeenCalled()
    expect(onRefreshError).toHaveBeenCalledTimes(1)
    expect(onRefreshError.mock.calls[0]?.[0]).toContain("Failed to fetch")
    expect(getCookie(ACCESS_TOKEN_KEY)).toBe("at")
  })

  it("does not attempt refresh for the token endpoint itself", async () => {
    setCookie(ACCESS_TOKEN_KEY, "at")

    const fetchMock = vi.fn(async () => jsonResponse(401, { message: "bad token" }))
    vi.stubGlobal("fetch", fetchMock)

    const client = createAquaClient({
      authMode: "refresh"
    })

    const { response } = await client.POST("/v1/auth/token", {
      body: { accessToken: "at" }
    })
    expect(response.status).toBe(401)
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })
})
