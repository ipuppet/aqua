/// <reference types="vite/client" />

interface ImportMetaEnv {
  readonly VITE_API?: string
  readonly VITE_AUTH_COOKIE_DOMAIN?: string
  readonly VITE_TURNSTILE_SITE_KEY?: string
  readonly VITE_HOME_URL?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}

declare module "*.vue" {
  import type { DefineComponent } from "vue"
  const component: DefineComponent<object, object, unknown>
  export default component
}
