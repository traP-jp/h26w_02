// ローカルでの表示確認用。デモデータは本番ビルドに含めない。
const useDemo = false
export const demoData =
  import.meta.env.DEV && useDemo ? import('./data/demo') : null
