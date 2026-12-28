import { ElMessage } from "element-plus"
import { createAquaClient } from "@aqua/http"
import { redirectToLogin } from "#/shared/lib/auth"

export const client = createAquaClient({
  authMode: "refresh",
  cookieDomain: import.meta.env.VITE_AUTH_COOKIE_DOMAIN,
  onAuthFailure: (message: string) => {
    ElMessage.error(message)
    redirectToLogin()
  },
  onRefreshError: (message: string) => {
    ElMessage.error(`刷新登录状态失败，请稍后重试：${message}`)
  }
})
