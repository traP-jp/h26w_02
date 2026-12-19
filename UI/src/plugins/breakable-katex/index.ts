import type MarkdownIt from 'markdown-it'

import { parseTextMath } from './text.js'

export { layoutBreakableKatex } from './layout.js'

export function breakableKatexPlugin(md: MarkdownIt): void {
  const renderKatex = md.renderer.rules.math_inline
  if (!renderKatex) throw new Error('KaTeX renderer is unavailable')

  md.renderer.rules.math_inline = (tokens, index, options, env, self) => {
    const latex = tokens[index].content
    const html = renderKatex(tokens, index, options, env, self)
    if (/class=["']katex-error\b/.test(html) || !parseTextMath(latex))
      return html
    return (
      '<span class="breakable-katex" data-tex="' +
      md.utils.escapeHtml(latex) +
      '">' +
      html +
      '</span>'
    )
  }
}
