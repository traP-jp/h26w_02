import type { components } from '../types/openapi'

type Joke = components['schemas']['Joke']
type Message = components['schemas']['Message']

function demoMessage(
  id: string,
  content: string,
  authorId: string,
  authorName: string,
  createdAt: string
): Message {
  return {
    id,
    content,
    imageUrl: null,
    // 検索結果に表示名はないので、デモではユーザー名を代用する。
    author: { id: authorId, name: authorName, displayName: authorName },
    createdAt
  }
}

function demoJoke(
  promptMessage: Message,
  answerMessage: Message,
  wStampCount: number,
  totalStampCount: number
): Joke {
  return {
    // boQete の ID は検索結果にないので、デモ用の安定したキーに traQ の ID を使う。
    id: answerMessage.id,
    prompt: { id: promptMessage.id, message: promptMessage },
    message: answerMessage,
    wStampCount,
    totalStampCount
  }
}

// #gps/ogiri の検索結果から抜粋。回答末尾のお題への URL はカードのリンクと重複するため省く。
// 草数は w_stamp_count、合計は stamps[].count の和。本文中の「w」の数とは区別する。
export const demoJokes: Joke[] = [
  demoJoke(
    demoMessage(
      '01a27f27-9929-70e7-afc9-5de25865af11',
      'お題「Codexだけではなく何でもリセットできるようになったTiboにリセットしてほしいものとは？」',
      '0195ec26-c876-781a-90d9-d4003952ed7c',
      'BOT_ogiri',
      '2026-12-16T14:00:31.275712Z'
    ),
    demoMessage(
      '01a27f4d-de53-7165-8910-3e3811b80e6a',
      'Claude',
      'ba994be3-eac0-48a2-9632-b7af1a09b879',
      'inutamago_dogegg',
      '2026-12-16T14:42:19.350111Z'
    ),
    8,
    10
  ),
  demoJoke(
    demoMessage(
      '01a2729f-12eb-76f9-9136-b8165d2cc733',
      'お題「『闇鍋の神回』で起きたこととは」',
      'fe037eb8-5790-4b3c-b22a-e1eb163ebf7d',
      'cobalt',
      '2026-12-14T03:35:57.422949Z'
    ),
    demoMessage(
      '01a2729f-cbdf-76f9-b3aa-ebc75c9222f2',
      '全員具材として水しか持ってこなかった',
      '22241106-eaf2-40d6-ad78-026a97b2a499',
      'MP',
      '2026-12-14T03:36:44.769337Z'
    ),
    20,
    22
  ),
  demoJoke(
    demoMessage(
      '01a2729f-12eb-76f9-9136-b8165d2cc733',
      'お題「『闇鍋の神回』で起きたこととは」',
      'fe037eb8-5790-4b3c-b22a-e1eb163ebf7d',
      'cobalt',
      '2026-12-14T03:35:57.422949Z'
    ),
    {
      id: 'demo-answer',
      content: '全員が鍋を持ってきたので、鍋の中から鍋が出てきた。',
      author: null,
      imageUrl: null,
      createdAt: '2026-12-14T04:20:00Z'
    },
    10,
    29
  ),
  demoJoke(
    demoMessage(
      '01a234eb-6bd4-71aa-8983-00dd6b57394f',
      'お題「掃除担当、洗濯担当みたいに、絶対に必要ない役割の人が居るシェアハウス」',
      'fe037eb8-5790-4b3c-b22a-e1eb163ebf7d',
      'cobalt',
      '2026-12-02T04:02:53.529102Z'
    ),
    demoMessage(
      '01a2356f-7525-7203-a5dd-e62f3a723d22',
      '窓枠を指でシュッて撫でて「これはなあに？」って小言を言う係',
      'bd0466e1-b237-4c14-be3d-e9cbb65459ac',
      'kegra',
      '2026-12-02T06:27:06.663943Z'
    ),
    20,
    20
  ),
  demoJoke(
    demoMessage(
      '01a1ce80-56ab-763f-8c11-5c6b9f0565c8',
      'お題「何かを受動態にしてください」',
      '0195ec26-c876-781a-90d9-d4003952ed7c',
      'BOT_ogiri',
      '2026-11-12T06:44:39.725326Z'
    ),
    demoMessage(
      '01a1cee2-8791-7693-b990-64042b6c1c60',
      '$\\text{\\textcolor{red}{\\colorbox{yellow}{ソビエトロシアでは、酒があなたに呑まれる}}}$',
      '019618d7-1812-7962-8709-04150b642b23',
      'Suima',
      '2026-11-12T08:31:54.771751Z'
    ),
    0,
    24
  ),
  demoJoke(
    demoMessage(
      '01a1a9e1-3fc0-7d23-841b-29cc423c71d8',
      'お題「訳アリで出品されてた太陽系を買ってみて、どうでしたか？」',
      'fe037eb8-5790-4b3c-b22a-e1eb163ebf7d',
      'cobalt',
      '2026-11-05T04:04:33.858585Z'
    ),
    demoMessage(
      '01a1a9ea-8caa-7d48-a100-37e3ab8b29f1',
      '★★★★☆\n地球だけちっちゃいグミでした\n観賞用には問題なし',
      '37423485-4253-4ba4-84fe-16f88d7f7d70',
      'tobuhitodesu',
      '2026-11-05T04:14:43.373683Z'
    ),
    11,
    11
  )
].sort((a, b) => b.message.createdAt.localeCompare(a.message.createdAt))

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
