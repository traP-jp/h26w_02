export type Glyph = {
  start: number
  end: number
  left: number
  right: number
}

let words: Intl.Segmenter | undefined
const noStart =
  /^[、。，．！？）」』】〉》〕］｝…・：；ーぁぃぅぇぉっゃゅょァィゥェォッャュョ,.!?:;)\]}]/u
const noEnd = /[（「『【〈《〔［｛(\[{]$/u

// A penalty is measured in units of the squared container width.
// An infinite penalty forbids that boundary, even in a narrow container.
export function breakPenalties(
  text: string,
  glyphs: Glyph[],
  wordSegmentation = true
): number[] {
  const boundaries = wordSegmentation ? new Set<number>() : undefined
  if (boundaries) {
    words ??= new Intl.Segmenter('ja', { granularity: 'word' })
    for (const part of words.segment(text)) {
      boundaries.add(part.index + part.segment.length)
    }
  }
  return glyphs.map(({ start, end }, i) => {
    const next = glyphs[i + 1]
    if (!next) return 0
    const before = text.slice(start, end)
    const after = text.slice(next.start, next.end)
    if (noStart.test(after) || noEnd.test(before)) return Infinity
    if (next.start > end) return 0
    // KaTeX forms en/em dashes and quote pairs in text mode.
    if (before === after && /^[-'\x60]$/.test(before)) return Infinity
    return boundaries && !boundaries.has(end) ? 1 : 0
  })
}

// right[j] includes all frames opened through glyph j. left[i] includes
// frames closed before i. Their difference pays once per intersected frame.
// Pack each line up to its last legal boundary. Once a later start is
// chosen, the limit can only grow. Any scanned glyphs beyond the chosen
// cut had forbidden boundaries, so the cursor never needs to backtrack.
export function greedyBreaks(
  glyphs: Glyph[],
  penalties: number[],
  width: number
): number[] | null {
  const ends: number[] = []
  let start = 0
  let cursor = 0
  while (start < glyphs.length) {
    const limit = glyphs[start].left + width
    let cut = start
    while (cursor < glyphs.length && glyphs[cursor].right <= limit) {
      if (cursor + 1 === glyphs.length || Number.isFinite(penalties[cursor])) {
        cut = cursor + 1
      }
      cursor++
    }
    if (cut === start) return null
    ends.push(cut)
    start = cut
  }
  return ends
}

export function optimalBreaks(
  glyphs: Glyph[],
  penalties: number[],
  target: number,
  width = target
): number[] | null {
  const n = glyphs.length
  const best = Array<number>(n + 1).fill(Infinity)
  const next = Array<number>(n)
  best[n] = 0
  for (let i = n - 1; i >= 0; i--) {
    const limit = glyphs[i].left + target
    if (glyphs[n - 1].right <= limit) {
      // All costs are nonnegative and the last line has no slack cost.
      best[i] = 0
      next[i] = n
      continue
    }
    for (let j = i; j < n && glyphs[j].right <= limit; j++) {
      const slack = limit - glyphs[j].right
      const cost = best[j + 1] + slack * slack + penalties[j] * width * width
      if (cost < best[i]) {
        best[i] = cost
        next[i] = j + 1
      }
    }
  }
  if (!Number.isFinite(best[0])) return null
  const ends: number[] = []
  for (let i = 0; i < n; i = next[i]) ends.push(next[i])
  return ends
}
