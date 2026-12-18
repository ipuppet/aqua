import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import {
  ACCESS_TOKEN_KEY,
  REFRESH_TOKEN_KEY,
  buildApiUrl,
  clearAuthTokens,
  configureCookies,
  createAquaClient,
  delCookie,
  getCookie,
  setCookie
} from "./index"

function installCookieJar(hostname = "admin.example.com") {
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
    value: { location: { hostname } }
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

  it("writes domain + Secure; SameSite=Lax on non-localhost", () => {
    const { writes } = installCookieJar("admin.example.com")
    configureCookies({ domain: ".example.com" })
    setCookie("k", "v", 1)
    expect(writes[0]).toContain("domain=.example.com")
    expect(writes[0]).toContain("Secure")
    expect(writes[0]).toContain("SameSite=Lax")
  })

  it("uses host-only cookies when domain is empty on localhost", () => {
    const { writes } = installCookieJar("localhost")
    configureCookies({ domain: "" })
    setCookie("k", "v", 1)
    expect(writes[0]).not.toContain("domain=")
    expect(writes[0]).toContain("SameSite=Lax")
    expect(writes[0]).not.toContain("Secure")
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

describe("buildApiUrl", () => {
  it("maps local hosts to per-service ports", () => {
    expect(buildApiUrl("admin", "localhost")).toBe("http://localhost:8082")
    expect(buildApiUrl("passport", "127.0.0.1")).toBe("http://127.0.0.1:8081")
    expect(buildApiUrl("blog", "192.168.1.8")).toBe("http://192.168.1.8:8084")
  })

  it("uses the gateway path in production", () => {
    expect(buildApiUrl("admin", "api.example.com")).toBe("https://api.example.com/admin")
  })

  it("inserts eo to match the current hostname", () => {
    expect(buildApiUrl("blog", "api.example.com", "www.eo.example.com")).toBe("https://api.eo.example.com/blog")
  })
})

describe("createAquaClient", () => {
  beforeEach(() => {
    installCookieJar()
    configureCookies({ domain: "" })
    vi.restoreAllMocks()
  })

  afterEach(() => {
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
      baseUrl: "https://api.example/blog",
      authMode: "none"
    })
    const { response, error } = await client.GET("/api/about")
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

      if (url.endsWith("/api/token")) {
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
      baseUrl: "https://api.example/admin",
      passportApiUrl: "https://api.example/passport",
      authMode: "refresh"
    })

    const [a, b] = await Promise.all([client.GET("/api/about"), client.GET("/api/tags")])
    expect(a.error).toBeUndefined()
    expect(b.error).toBeUndefined()
    expect(refreshCalls).toBe(1)
    expect(getCookie(ACCESS_TOKEN_KEY)).toBe("new-at")
    expect(refreshRequests).toHaveLength(1)
    const refreshRequest = refreshRequests[0]!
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
      if (request.url.endsWith("/api/token")) {
        return jsonResponse(200, { accessToken: "new-at", refreshToken: "new-rt", exp: String(expSeconds) })
      }
      return request.headers.get("Authorization") === "Bearer new-at"
        ? jsonResponse(200, { articles: [] })
        : jsonResponse(401, { message: "expired" })
    })
    vi.stubGlobal("fetch", fetchMock)

    const client = createAquaClient({
      baseUrl: "https://api.example/admin",
      passportApiUrl: "https://api.example/passport",
      authMode: "refresh"
    })

    await client.GET("/api/about")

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
      if (request.url.endsWith("/api/token")) {
        return jsonResponse(401, { message: "refresh unauthorized" })
      }
      return jsonResponse(401, { message: "expired" })
    })
    vi.stubGlobal("fetch", fetchMock)

    const onAuthFailure = vi.fn()
    const onRefreshError = vi.fn()
    const client = createAquaClient({
      baseUrl: "https://api.example/admin",
      passportApiUrl: "https://api.example/passport",
      authMode: "refresh",
      onAuthFailure,
      onRefreshError
    })

    await client.GET("/api/about")
    await client.GET("/api/about")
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
      if (request.url.endsWith("/api/token")) {
        return jsonResponse(500, { message: "refresh boom" })
      }
      return jsonResponse(401, { message: "expired" })
    })
    vi.stubGlobal("fetch", fetchMock)

    const onAuthFailure = vi.fn()
    const onRefreshError = vi.fn()
    const client = createAquaClient({
      baseUrl: "https://api.example/admin",
      passportApiUrl: "https://api.example/passport",
      authMode: "refresh",
      onAuthFailure,
      onRefreshError
    })

    const { response } = await client.GET("/api/about")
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
      if (request.url.endsWith("/api/token")) {
        throw new TypeError("Failed to fetch")
      }
      return jsonResponse(401, { message: "expired" })
    })
    vi.stubGlobal("fetch", fetchMock)

    const onAuthFailure = vi.fn()
    const onRefreshError = vi.fn()
    const client = createAquaClient({
      baseUrl: "https://api.example/admin",
      passportApiUrl: "https://api.example/passport",
      authMode: "refresh",
      onAuthFailure,
      onRefreshError
    })

    await client.GET("/api/about")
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
      baseUrl: "https://api.example/passport",
      passportApiUrl: "https://api.example/passport",
      authMode: "refresh"
    })

    const { response } = await client.POST("/api/token", {
      body: { accessToken: "at" }
    })
    expect(response.status).toBe(401)
    expect(fetchMock).toHaveBeenCalledTimes(1)
  })
})
