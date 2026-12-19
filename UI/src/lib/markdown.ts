import katexPlugin from '@traptitech/markdown-it-katex'

import MarkdownIt from 'markdown-it'

import { breakableKatexPlugin } from '../plugins/breakable-katex'

const md = new MarkdownIt({ html: false, breaks: true, linkify: true })
md.use(katexPlugin, { maxSize: 100 })
md.use(breakableKatexPlugin)

export function renderMarkdown(content: string): string {
  return md.render(content)
}

export function hasMarkdownImage(content: string, url: string): boolean {
  if (!content.includes('![')) return false
  const src = md.normalizeLink(url)
  return md
    .parse(content, {})
    .some(token =>
      token.children?.some(
        child => child.type === 'image' && child.attrGet('src') === src
      )
    )
}
