import katexPlugin from '@traptitech/markdown-it-katex'

import MarkdownIt from 'markdown-it'

const md = new MarkdownIt({ html: false, breaks: true, linkify: true })
md.use(katexPlugin, { maxSize: 100 })

export function renderMarkdown(content: string): string {
  return md.render(content)
}
