// A deliberately small grammar. A group spans UTF-16 offsets in the decoded
// text, so slicing across siblings can keep one shared frame on each line.
type Group = {
  start: number
  end: number
  open: string
  close: string
  children: Group[]
}

export type TextMath = {
  text: string
  root: Group
  boxes: Group[]
}

const textCommands = new Set([
  'text',
  'textbf',
  'textit',
  'textsf',
  'texttt',
  'textrm',
  'textnormal',
  'textup',
  'textmd',
  'emph',
  'colorbox',
  'fcolorbox',
  'fbox',
  'hbox'
])
const mathCommands = new Set([
  'bold',
  'mathrm',
  'mathbf',
  'mathit',
  'mathsf',
  'mathtt',
  'mathsfit',
  'mathnormal',
  'underline',
  'overline',
  'sout',
  'boxed'
])
const switches = new Set([
  'Huge',
  'huge',
  'LARGE',
  'Large',
  'large',
  'normalsize',
  'small',
  'footnotesize',
  'scriptsize',
  'sixptsize',
  'tiny',
  'color',
  'rm',
  'sf',
  'tt',
  'bf',
  'it'
])
const boxCommands = new Set(['boxed', 'fbox', 'colorbox', 'fcolorbox'])
const colorArgument =
  /\{(?:[a-z]+|[a-f0-9]{6}|#(?:[a-f0-9]{3,4}|[a-f0-9]{6}|[a-f0-9]{8}))\}/iy
const commandName = /\\([a-zA-Z]+)[ \t\r\n]*/y
const plain = /[^\\{}$&#%_^~]+/y
const escaped = /\\([{}$&#%_])/y

// Size and math font commands alone don't establish text mode. Require
// evidence of prose and reject mathematical punctuation in these runs.
function looksLikeProse(value: string) {
  return (
    /^[\p{L}\p{M} 、。，．！？「」『』（）]+$/u.test(value) &&
    /[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}]|[A-Za-z]{2} [A-Za-z]{2}/u.test(
      value
    )
  )
}

export function parseTextMath(source: string): TextMath | null {
  if (source.length > 4096) return null
  const boxes: Group[] = []
  let position = 0
  let text = ''
  let commands = 0

  function parseGroup(
    open: string,
    close: string,
    inText: boolean,
    depth: number
  ): Group | null {
    if (depth > 16) return null
    const group: Group = {
      start: text.length,
      end: 0,
      open,
      close,
      children: []
    }
    while (position < source.length && source[position] !== '}') {
      plain.lastIndex = position
      const run = plain.exec(source)
      if (run) {
        position = plain.lastIndex
        const value = run[0].replace(/[ \t\r\n]+/g, ' ')
        if (inText) text += value
        else if (value.trim()) {
          if (!depth || !looksLikeProse(value)) return null
          text += value.replaceAll(' ', '')
        }
        continue
      }
      escaped.lastIndex = position
      const literal = inText && escaped.exec(source)
      if (literal) {
        position = escaped.lastIndex
        text += literal[1]
        continue
      }

      let name = ''
      let prefix = ''
      if (source[position] === '\\') {
        commandName.lastIndex = position
        const match = commandName.exec(source)
        if (!match || ++commands > 128) return null
        position = commandName.lastIndex
        name = match[1]
        if (
          !textCommands.has(name) &&
          !mathCommands.has(name) &&
          !switches.has(name) &&
          name !== 'textcolor'
        )
          return null
        prefix = '\\' + name
        const count = name === 'fcolorbox' ? 2 : name.includes('color') ? 1 : 0
        for (let i = 0; i < count; i++) {
          colorArgument.lastIndex = position
          const color = colorArgument.exec(source)
          if (!color) return null
          position = colorArgument.lastIndex
          prefix += color[0]
        }
      }

      // Declarations consume the remainder of their enclosing group, even
      // when the very next item happens to be braced.
      const declaration = switches.has(name)
      if (!declaration && source[position++] !== '{') return null
      const boxIndex = boxes.length
      const child = parseGroup(
        declaration ? prefix + (name === 'color' ? '' : ' ') : prefix + '{',
        declaration ? '' : '}',
        inText || textCommands.has(name),
        depth + 1
      )
      if (!child) return null
      if (boxCommands.has(name)) {
        if (child.start === child.end) return null
        boxes.splice(boxIndex, 0, child)
      }
      group.children.push(child)
    }
    if (close && source[position++] !== '}') return null
    group.end = text.length
    return group
  }

  const root = parseGroup('', '', false, 0)
  if (!root || position !== source.length || !commands || !text.trim())
    return null
  return { text, root, boxes }
}

export function sliceLatex(math: TextMath, start: number, end: number): string {
  function literal(from: number, to: number) {
    return math.text
      .slice(Math.max(start, from), Math.min(end, to))
      .replace(/[\\{}$&#%_]/g, ch =>
        ch === '\\' ? '\\textbackslash{}' : `\\${ch}`
      )
  }

  function visit(group: Group): string {
    let result = group.open
    let cursor = group.start
    for (const child of group.children) {
      if (child.start >= end) break
      if (child.end > start && child.end > child.start) {
        result += literal(cursor, child.start) + visit(child)
      }
      cursor = child.end
    }
    return result + literal(cursor, group.end) + group.close
  }

  return visit(math.root)
}
