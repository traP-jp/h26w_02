import { stampPlugin, type Store } from '@traptitech/traq-markdown-it'

import { shallowReactive } from 'vue'

import type MarkdownIt from 'markdown-it'

import { apiUrl } from '../api/client'
import grass from '../assets/w.png'

// traq-markdown-it uses CSS backgrounds. Keep the source text visible until
// the image loads, including when the stamp is unknown or has been deleted.
const loaded = shallowReactive(new Set<string>())
const pending = new Set<string>()

function available(url: string) {
  if (loaded.has(url)) return true
  if (!pending.has(url)) {
    pending.add(url)
    const image = new Image()
    image.onload = () => {
      pending.delete(url)
      loaded.add(url)
    }
    image.onerror = () => {
      window.setTimeout(() => pending.delete(url), 60_000)
    }
    image.src = url
  }
  return false
}

// The store's fileId is an opaque key passed back to generateStampHref.
// Resolve only stamp names and public user icons, never arbitrary file IDs.
const store: Pick<
  Store,
  'getStampByName' | 'getUserByName' | 'generateStampHref'
> = {
  getStampByName(name) {
    const url =
      name === 'w' ? grass : apiUrl(`/stamps/${encodeURIComponent(name)}/image`)
    return name === 'w' || available(url) ? { name, fileId: url } : undefined
  },
  getUserByName(name) {
    const url = `https://q.trap.jp/api/v3/public/icon/${encodeURIComponent(name)}`
    return available(url) ? { iconFileId: url } : undefined
  },
  generateStampHref: url => url
}

export function traqStamps(md: MarkdownIt) {
  md.use(stampPlugin, store)
}
