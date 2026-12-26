import { clearAuthTokens } from "@aqua/http"
import { redirectToLogin } from "#/shared/lib/auth"
import { client, buildApiUrl } from "#/shared/lib/api"

export function useSession() {
  async function logout() {
    try {
      // The passport service reads the HttpOnly refresh cookie and invalidates
      // the whole session (both access and refresh credentials).
      await client.POST("/v1/auth/logout", {
        baseUrl: buildApiUrl("passport"),
        body: {}
      })
    } catch {
      // Ignore API errors and continue clearing local auth state.
    } finally {
      clearAuthTokens()
      redirectToLogin()
    }
  }

  return { logout }
}
