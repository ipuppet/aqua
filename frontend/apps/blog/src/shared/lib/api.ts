import { createAquaClient } from "@aqua/http"

export const client = createAquaClient({
  authMode: "none",
  cookieDomain: import.meta.env.VITE_AUTH_COOKIE_DOMAIN
})
