import type { Glyph } from './breaks.js'
import type { TextMath } from './text.js'

const characters = new Intl.Segmenter('ja', { granularity: 'grapheme' })
const fullWidth = /^[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}]+$/u
const ligatures = new Map([
  ['—', '---'],
  ['–', '--'],
  ['“', '\x60\x60'],
  ['”', "''"]
])

function advances(content: Element, text: string, parts: Intl.SegmentData[]) {
  const doc = content.ownerDocument
  const nodes = doc.createTreeWalker(content, NodeFilter.SHOW_TEXT)
  const range = doc.createRange()
  const widths: number[] = []
  for (let node = nodes.nextNode(); node; node = nodes.nextNode()) {
    // KaTeX's vlist spacer and accent overlay have no horizontal advance.
    if (node.parentElement?.closest('.vlist-s, .accent-body')) continue
    const value = node.textContent ?? ''
    if (fullWidth.test(value)) {
      // Adjacent CJK letters in one KaTeX text node share a font and size.
      // Use one range for the run, then verify the final lines in the DOM.
      range.selectNodeContents(node)
      const count = Array.from(value).length
      const average = range.getBoundingClientRect().width / count
      for (let i = 0; i < count; i++) widths.push(average)
      continue
    }
    for (const { index, segment } of characters.segment(value)) {
      range.setStart(node, index)
      range.setEnd(node, index + segment.length)
      const width = range.getBoundingClientRect().width
      const source = ligatures.get(segment)
      const offset = parts[widths.length]?.index
      if (source && offset !== undefined && text.startsWith(source, offset)) {
        for (let i = 0; i < source.length; i++)
          widths.push(width / source.length)
      } else {
        widths.push(width)
      }
    }
  }
  return widths
}

export function measureText(
  math: TextMath,
  content: Element,
  totalWidth: number
) {
  const parts: Intl.SegmentData[] = []
  for (const part of characters.segment(math.text)) {
    if (parts.length === 512) return null
    parts.push(part)
  }
  if (parts.length < 2) return null

  const widths = advances(content, math.text, parts)
  const textWidth = widths.reduce((sum, width) => sum + width, 0)
  // A box contributes padding exactly when its text intersects the line.
  // Preorder of boxpad elements matches the nesting of the source groups.
  const pads = content.querySelectorAll('.boxpad')
  const opened = new Float64Array(math.text.length + 1)
  const closed = new Float64Array(math.text.length + 1)
  let padding = 0
  if (pads.length === math.boxes.length) {
    pads.forEach((pad, i) => {
      const style = getComputedStyle(pad)
      const width =
        parseFloat(style.paddingLeft) + parseFloat(style.paddingRight)
      const box = math.boxes[i]
      opened[box.start + 1] += width
      closed[box.end] += width
      padding += width
    })
  }

  // At a UTF-16 boundary k, opened counts starts < k and closed counts
  // ends <= k. This also handles a grapheme spanning two styled runs.
  for (let k = 1; k <= math.text.length; k++) {
    opened[k] += opened[k - 1]
    closed[k] += closed[k - 1]
  }
  const glyphs: Glyph[] = []
  let advance = 0
  const fixed = Math.max(0, totalWidth - textWidth - padding)
  for (const [i, { index, segment }] of parts.entries()) {
    const end = index + segment.length
    const startWidth = advance
    // Some TeX substitutions change the number of rendered graphemes.
    advance +=
      widths.length === parts.length ? widths[i] : textWidth / parts.length
    // Whitespace inside a line counts, whitespace at a break disappears.
    if (segment !== ' ') {
      glyphs.push({
        start: index,
        end,
        left: startWidth + closed[index],
        right: advance + opened[end] + fixed
      })
    }
  }
  return glyphs.length < 2 ? null : glyphs
}
