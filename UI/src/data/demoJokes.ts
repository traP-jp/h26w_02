import type { components } from '../types/openapi'

type Joke = components['schemas']['Joke']
type Message = components['schemas']['Message']

// 画面確認用の架空のお題と回答。ID は実際のメッセージと区別する。
function message(id: string, content: string, day: number): Message {
  return {
    id,
    content,
    author: null,
    imageUrl: null,
    createdAt: `2026-01-0${day}T00:00:00Z`
  }
}

function demoJoke(
  day: number,
  prompt: string,
  answer: string,
  wStampCount: number,
  totalStampCount: number
): Joke {
  const question = message(`demo-question-${day}`, prompt, day)
  const reply = message(`demo-answer-${day}`, answer, day)
  return {
    id: reply.id,
    prompt: { id: question.id, message: question },
    message: reply,
    wStampCount,
    totalStampCount
  }
}

export const demoJokes: Joke[] = [
  demoJoke(6, '風船の国で禁止された文房具', '画びょう', 6, 9),
  demoJoke(5, 'ロボットが初めてついた嘘は？', '充電はまだ十分です', 7, 12),
  demoJoke(4, '雲の上のパン屋さん。何が人気？', '耳までふわふわの雷パン', 3, 8),
  demoJoke(3, '寝坊した時計の言い訳は？', 'もう少しだけ時間をください', 9, 10),
  demoJoke(2, '海底の郵便局で困ったこと', '切手が全部はがれる', 0, 3),
  demoJoke(1, '透明人間が苦手な遊びは？', '集合写真の間違い探し', 2, 6)
]

// デモは全6件なので、3件ずつに分けて追加読み込みを確認できるようにする。
export function getDemoJokePage(
  cursor?: string
): components['schemas']['JokePage'] {
  const start = Number(cursor ?? 0)
  const end = start + 3
  return {
    items: demoJokes.slice(start, end),
    nextCursor: end < demoJokes.length ? String(end) : null
  }
}

// お題一覧の2ページ目と、まだボケがないお題の表示を確認するためのサンプル。
const unanswered = [
  'こんな図書館は嫌だ。どんな図書館？',
  '月面のコンビニにだけ売っているもの',
  '猫が駅長になって最初に変えたこと',
  '未来の運動会に追加された競技とは？',
  '魔王が勇者に送った不在票に書かれていた一言',
  '世界一静かな遊園地の目玉アトラクション'
].map((text, index) => {
  const id = `demo-prompt-${index}`
  return {
    id,
    message: {
      id,
      content: `お題「${text}」`,
      imageUrl: null,
      author: null,
      createdAt: '2026-11-01T00:00:00Z'
    }
  }
})

export const demoPrompts: components['schemas']['Prompt'][] = [
  ...new Map(demoJokes.map(({ prompt }) => [prompt.id, prompt])).values(),
  ...unanswered
]
