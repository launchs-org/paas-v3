"use client"

// 環境変数と設定ファイルの入力欄(ワークロードのスペックの画面で使う)

import { pathOk } from "@/lib/format"

/** 設定ファイル 1 つ */
export interface FileDraft {
  path: string
  content: string
}

/** ファイルの中身を、ドロップされたファイルから読み込む */
export function readDropped(event: React.DragEvent, put: (text: string) => void) {
  event.preventDefault()
  const dropped = event.dataTransfer?.files[0]
  if (dropped) dropped.text().then(put)
}

/** 設定ファイルの組に、誤りがあるか(場所の形、重なり) */
export function filesBad(files: FileDraft[]): boolean {
  return files.some((file, index) => !pathOk(file.path) || files.findIndex((other) => other.path === file.path) !== index)
}

/** 設定ファイルの入力欄の並び */
export function FileEditor({ files, onChange }: { files: FileDraft[]; onChange: (files: FileDraft[]) => void }) {
  const put = (index: number, patch: Partial<FileDraft>) => onChange(files.map((file, position) => (position === index ? { ...file, ...patch } : file)))
  return (
    <>
      <div className="lbl">設定ファイル</div>
      {files.map((file, index) => {
        const bad = !pathOk(file.path)
        const dup = !bad && files.findIndex((other) => other.path === file.path) !== index
        return (
          <div className="panel" key={index}>
            <label>
              置き場所(アプリの中のパス)
              <input value={file.path} onChange={(event) => put(index, { path: event.target.value.trim() })} placeholder="/app/config.yaml" />
            </label>
            {bad && (
              <p className="err" role="alert">
                / で始まるファイルの場所を入れてください。
              </p>
            )}
            {dup && (
              <p className="err" role="alert">
                同じ場所のファイルがあります。
              </p>
            )}
            <label>
              中身
              <textarea
                rows={4}
                className="mono"
                value={file.content}
                onChange={(event) => put(index, { content: event.target.value })}
                onDrop={(event) => readDropped(event, (text) => put(index, { content: text }))}
                onDragOver={(event) => event.preventDefault()}
                placeholder="貼り付けるか、ファイルをドロップします"
              />
            </label>
            <div>
              <button className="link" onClick={() => onChange(files.filter((_, position) => position !== index))}>
                このファイルを外す
              </button>
            </div>
          </div>
        )
      })}
      <div>
        <button className="btn" onClick={() => onChange([...files, { path: "", content: "" }])}>
          + ファイルを追加する
        </button>
      </div>
    </>
  )
}
