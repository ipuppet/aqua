export interface SiteConfig {
  title: string
  description: string
  author: string
  authorImage: string
  github: {
    name: string
    link: string
  }
}

export const siteConfig: SiteConfig = {
  title: "Samuel's Blog",
  description: "Hi there, welcome to my blog!",
  author: "Samuel",
  authorImage: "https://share.ipuppet.top/d/images/user/2026-03-01/b6263e5299e399c9822f9d738853e0ef.jpg",
  github: {
    name: "ipuppet",
    link: "https://github.com/ipuppet"
  }
}
