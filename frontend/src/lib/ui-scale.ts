// 画面の大きさに合わせた拡大率。globals.css の html の font-size と同じ値を、px で計算する所で使う。

export function uiScale(): number {
  if (typeof document === 'undefined') return 1
  return (Number.parseFloat(getComputedStyle(document.documentElement).fontSize) || 16) / 16
}
