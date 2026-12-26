// 画面で作った内容を、ファイルとして保存する。

/** text を name というファイルで保存させる */
export function downloadText(name: string, text: string, type: string) {
  const url = URL.createObjectURL(new Blob([text], { type }))
  const link = document.createElement('a')
  link.href = url
  link.download = name
  link.click()
  URL.revokeObjectURL(url)
}

/** 表を CSV にする。表計算ソフトで式として動かないように、= + - @ で始まる値は ' を前に付ける */
export function toCsv(rows: (string | number)[][]) {
  const cell = (value: string | number) => {
    const text = String(value)
    const safe = typeof value === 'string' && /^[=+\-@\t\r]/.test(text) ? `'${text}` : text
    return `"${safe.replaceAll('"', '""')}"`
  }
  // 先頭の BOM は、Excel が日本語を正しく読むため。
  return '\uFEFF' + rows.map((row) => row.map(cell).join(',')).join('\r\n') + '\r\n'
}
