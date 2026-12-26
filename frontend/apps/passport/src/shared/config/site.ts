export interface SiteConfig {
  title: string
  links: { title: string; href: string }[]
}

const homeURL = import.meta.env.VITE_HOME_URL?.trim()

export const siteConfig: SiteConfig = {
  title: "Aqua",
  links: homeURL ? [{ title: "Home", href: homeURL }] : []
}
