import katex from 'katex'

import { breakPenalties, greedyBreaks, optimalBreaks } from './breaks.js'
import { measureText } from './measure.js'
import { parseTextMath, sliceLatex, type TextMath } from './text.js'

type Strategy = 'greedy' | 'dp'

type LayoutOptions = {
  force?: boolean
  /** Greedy packs each line. DP also scores word boundaries and slack. */
  strategy?: Strategy
}

type State = {
  original: Element
  source: string
  math: TextMath
  first: Element
  font: string
  ready: Promise<FontFaceSet> | null
  width: number
  natural: number
  glyphs?: ReturnType<typeof measureText>
  strategy: Strategy
  penalties?: number[]
  ends?: number[]
}
const states = new WeakMap<HTMLElement, State>()

// Inline Markdown wrappers such as <strong> and <a> have no line width.
function lineWidth(
  element: HTMLElement,
  root: HTMLElement,
  widths: Map<Element, number>
) {
  let container = element.parentElement
  while (container) {
    const cached = widths.get(container)
    if (cached !== undefined) return cached
    const style = getComputedStyle(container)
    if (container === root || !['inline', 'contents'].includes(style.display)) {
      const width =
        container.clientWidth -
        parseFloat(style.paddingLeft) -
        parseFloat(style.paddingRight)
      widths.set(container, width)
      return width
    }
    container = container.parentElement
  }
  return 0
}

// KaTeX's vlist-t2 offsets a 2px baseline cell with a negative margin.
// Its scrollable extent can exceed the inline box reported by the DOMRect.
function occupiedWidth(element: Element) {
  return Math.max(element.getBoundingClientRect().width, element.scrollWidth)
}

function restore(element: HTMLElement, state: State) {
  if (element.classList.contains('is-broken')) {
    element.replaceChildren(state.original)
    state.first = state.original
    state.ends = undefined
    element.classList.remove('is-broken')
    element.removeAttribute('role')
    element.removeAttribute('aria-label')
  }
  if (element.classList.contains('is-overflowing')) {
    element.classList.remove('is-overflowing')
  }
}

function* candidates(state: State, cache: Map<string, string>) {
  const { glyphs, penalties } = state
  if (!glyphs || !penalties) return
  let previous: number[] | undefined
  for (const reserve of [0, 0.06, 0.12, 0.2]) {
    const target = state.width * (1 - reserve)
    const ends =
      state.strategy === 'greedy'
        ? greedyBreaks(glyphs, penalties, target)
        : optimalBreaks(glyphs, penalties, target, state.width)
    if (!ends) return
    if (ends.length < 2 || ends.every((end, i) => end === previous?.[i]))
      continue
    previous = ends
    // Adjacent resize events often give the same optimum. Recheck the
    // existing DOM against the new width without rebuilding any lines.
    if (ends.every((end, i) => end === state.ends?.[i])) {
      yield null
      continue
    }
    const lines: string[] = []
    let start = 0
    for (const end of ends) {
      const latex = sliceLatex(
        state.math,
        glyphs[start].start,
        glyphs[end - 1].end
      )
      let html = cache.get(latex)
      if (!html) {
        try {
          // The containing element supplies one accessible label for all lines.
          html = katex.renderToString(latex, {
            maxSize: 100,
            trust: false,
            output: 'html',
            strict: false
          })
        } catch {
          // A renderer with custom macros may accept input that KaTeX rejects.
          return
        }
        cache.set(latex, html)
      }
      lines.push(
        '<span class="breakable-katex-line" aria-hidden="true">' +
          html +
          '</span>'
      )
      start = end
    }
    state.ends = ends
    yield lines.join('<br aria-hidden="true">')
  }
}

type Job = {
  element: HTMLElement
  state: State
  lines: Generator<string | null>
}

function renderLines(jobs: Job[]) {
  // Batch writes before checking geometry, including on retries. Otherwise
  // each post can cause a synchronous layout of the entire document.
  while (jobs.length) {
    const rendered: Job[] = []
    for (const job of jobs) {
      const { element, state, lines } = job
      const candidate = lines.next()
      if (candidate.done) {
        restore(element, state)
        element.classList.add('is-overflowing')
        continue
      }
      rendered.push(job)
      if (candidate.value === null) continue
      element.innerHTML = candidate.value
      state.first = element.firstElementChild!
      element.classList.remove('is-overflowing')
      element.classList.add('is-broken')
      element.setAttribute('role', 'math')
      element.setAttribute('aria-label', state.math.text)
    }
    jobs = rendered.filter(({ element, state }) => {
      for (const line of element.querySelectorAll('.breakable-katex-line')) {
        if (occupiedWidth(line) > state.width) return true
      }
      return false
    })
  }
}

export function layoutBreakableKatex(
  root: HTMLElement,
  { force = false, strategy = 'greedy' }: LayoutOptions = {}
): void {
  const fonts = root.ownerDocument.fonts
  const widths = new Map<Element, number>()
  const pending: { element: HTMLElement; state: State }[] = []
  for (const element of root.querySelectorAll<HTMLElement>(
    '.breakable-katex'
  )) {
    const first = element.firstElementChild
    const source = element.dataset.tex
    if (!first || !source) continue
    const width = lineWidth(element, root, widths)
    if (width <= 0) continue

    const style = getComputedStyle(element.querySelector('.katex') ?? element)
    const font = [
      style.font,
      style.fontSize,
      style.letterSpacing,
      style.wordSpacing
    ].join('|')
    // A loading cycle replaces fonts.ready. Measurements made with a
    // fallback font cannot be reused when the load completes.
    const ready = fonts.status === 'loaded' ? fonts.ready : null
    let state = states.get(element)
    if (!state || state.first !== first || state.source !== source) {
      const math = parseTextMath(source)
      if (!math || element.classList.contains('is-broken')) continue
      state = {
        original: first,
        source,
        math,
        first,
        font,
        ready,
        width,
        strategy,
        natural: 0
      }
      states.set(element, state)
    } else if (
      force ||
      !ready ||
      state.ready !== ready ||
      state.font !== font
    ) {
      state.ready = ready
      state.font = font
      state.natural = 0
      state.glyphs = undefined
      state.penalties = undefined
    }
    if (state.strategy !== strategy) {
      state.strategy = strategy
      state.penalties = undefined
    } else if (state.width === width && state.natural > 0) {
      continue
    }
    state.width = width
    pending.push({ element, state })
  }

  for (const { element, state } of pending) {
    if (!state.natural || state.natural <= state.width) restore(element, state)
  }

  const jobs: Job[] = []
  const cache = new Map<string, string>()
  for (const { element, state } of pending) {
    if (!state.natural) state.natural = occupiedWidth(element)
    if (state.natural <= state.width) continue
    if (state.glyphs === undefined) {
      const content = state.original.querySelector('.katex-html')
      if (!content) continue
      state.glyphs = measureText(state.math, content, state.natural)
    }
    if (state.glyphs && !state.penalties) {
      state.penalties = breakPenalties(
        state.math.text,
        state.glyphs,
        strategy === 'dp'
      )
    }
    jobs.push({ element, state, lines: candidates(state, cache) })
  }
  renderLines(jobs)
}
