import { ref } from 'vue'
import type { Router } from 'vue-router'

import { ApiError } from '../api/client'
import {
  addWStamp,
  connectStamps,
  disconnectStamps,
  getStampSession,
  type StampSession
} from '../api/stamps'

const session = ref<StampSession>({ available: false, connected: false })
const busy = ref(false)
const notice = ref('')
let timer: number | undefined
const returnKey = 'boqete-stamp-return'

function notify(text: string) {
  notice.value = text
  window.clearTimeout(timer)
  timer = window.setTimeout(() => {
    notice.value = ''
  }, 5500)
}

async function refreshSession() {
  try {
    session.value = await getStampSession()
  } catch {
    session.value = { available: false, connected: false }
  }
}

export async function initStamps(router: Router) {
  const result = location.hash
  if (result === '#stamp-connected' || result === '#stamp-denied') {
    const path = sessionStorage.getItem(returnKey)
    sessionStorage.removeItem(returnKey)
    // Only restore a local route. Never replay the original write after OAuth.
    await router.replace(path && /^\/(?![\\/])/.test(path) ? path : '/')
  }
  await refreshSession()
  if (result === '#stamp-connected' || result === '#stamp-denied') {
    notify(
      session.value.connected
        ? 'traQ と連携しました。草をもう一度押すとスタンプが付きます。'
        : 'traQ と連携できませんでした。スタンプは付いていません。'
    )
  }
}

async function stamp(jokeId: string) {
  if (busy.value || !session.value.available) return false
  busy.value = true
  try {
    if (!session.value.connected) {
      const { url } = await connectStamps()
      const target = new URL(url)
      if (
        target.origin !== 'https://q.trap.jp' ||
        target.pathname !== '/api/v3/oauth2/authorize'
      ) {
        throw new Error('Unexpected authorization URL')
      }
      sessionStorage.setItem(returnKey, location.pathname + location.search)
      location.assign(target.href)
      return false
    }
    await addWStamp(jokeId)
    return true
  } catch (e) {
    if (e instanceof ApiError && (e.status === 401 || e.status === 403)) {
      session.value.connected = false
      notify('traQ との連携を確認してください。草を押すと再連携できます。')
    } else if (
      session.value.connected &&
      e instanceof ApiError &&
      e.status === 404
    ) {
      notify('対象の投稿が見つからず、草スタンプを付けられませんでした。')
    } else if (e instanceof ApiError && e.status === 429) {
      notify('少し待ってから草を押してください。')
    } else {
      notify(
        session.value.connected
          ? 'スタンプの反映を確認できませんでした。traQ でご確認ください。'
          : 'traQ の認可画面を開けませんでした。'
      )
    }
    return false
  } finally {
    busy.value = false
  }
}

async function disconnect() {
  if (busy.value) return
  busy.value = true
  try {
    await disconnectStamps()
    session.value.connected = false
    notify('草スタンプの連携を解除しました。')
  } catch {
    await refreshSession()
    notify('連携の解除を確認できませんでした。traQ の設定でご確認ください。')
  } finally {
    busy.value = false
  }
}

export function useStamps() {
  return { session, busy, notice, stamp, disconnect }
}
