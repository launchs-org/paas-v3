"use client"

// ワークロードを追加する入口: 自分のコード(GitHub)、イメージの名前、テンプレート

import Link from "next/link"
import { useState } from "react"
import { Terms } from "@/components/Dialog"
import { LoadFailed, Loading } from "@/components/ui"
import { errorText } from "@/lib/api"
import { useApi } from "@/lib/hooks"
import { useProjectId } from "@/lib/project"
import type { TemplateItem } from "@/lib/types"
import useSWR from "swr"
import { githubApi } from "@/features/github/api"

/** テンプレートの分類(見本の並び)と、backend の分類との対応 */
const CATEGORIES: { label: string; keys: string[] }[] = [
  { label: "すべて", keys: [] },
  { label: "サイト", keys: ["web"] },
  { label: "道具", keys: ["tool"] },
  { label: "データベース", keys: ["database", "cache"] },
  { label: "監視とグラフ", keys: ["monitoring"] },
  { label: "開発", keys: ["dev"] },
]

/** 分類の名前を日本語にする */
function categoryLabel(key: string): string {
  return CATEGORIES.find((category) => category.keys.includes(key))?.label ?? key
}

/** 追加の入口の画面 */
export function Choose() {
  const projectId = useProjectId()
  const base = "/projects/" + projectId
  const { data, error, mutate } = useApi<{ items: TemplateItem[] }>("/templates", { refreshInterval: 0 })
  const { data: github } = useSWR("github-status", () => githubApi.status(), { refreshInterval: 0 })
  const [category, setCategory] = useState("すべて")
  const [query, setQuery] = useState("")
  const selected = CATEGORIES.find((item) => item.label === category)
  const needle = query.trim().toLowerCase()
  const found = (data?.items ?? []).filter(
    (template) =>
      (!selected?.keys.length || selected.keys.includes(template.category)) && (template.name + template.description).toLowerCase().includes(needle),
  )
  return (
    <>
      <div>
        <Link className="link" href={base + "/workloads"}>
          ← ワークロードの一覧
        </Link>
      </div>
      <h1>ワークロードを追加する</h1>
      <p className="sub">選んだ内容から、スペック(動かし方の設定)を作って動かします。</p>
      <section className="card pad">
        <div className="titlerow">
          <div style={{ flex: "1 1 320px" }}>
            <h2>自分のコード</h2>
            <p className="sub">GitHub のリポジトリを選んで、質問に答えながら公開します。</p>
            {github && !github.available && (
              <p className="sub">この PaaS には GitHub との連携が設定されていないため、いまは使えません。イメージの名前かテンプレートから追加してください。</p>
            )}
          </div>
          {github && !github.available ? (
            <button className="btn primary" disabled>
              リポジトリを選ぶ(使えません)
            </button>
          ) : (
            <Link className="btn primary" href={base + "/add/code"}>
              リポジトリを選ぶ
            </Link>
          )}
        </div>
      </section>
      <section className="card pad">
        <div className="titlerow">
          <div style={{ flex: "1 1 320px" }}>
            <h2>イメージの名前から</h2>
            <p className="sub">コンテナのイメージの名前(例: nginx:1.27)を入れて動かします。詳しい人向けです。</p>
          </div>
          <Link className="btn primary" href={base + "/add/image"}>
            イメージを入れる
          </Link>
        </div>
      </section>
      <div style={{ display: "flex", flexDirection: "column", gap: 6, marginTop: 12 }}>
        <h2>テンプレート</h2>
        <p className="sub">できあがったアプリを選ぶだけで使えます。要るワークロード、ボリューム、サービス、ルートをまとめて作ります。</p>
        <Terms items={[{ term: "template" }]} />
      </div>
      <div style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "center" }}>
        <div style={{ display: "flex", gap: 8, flexWrap: "wrap", flex: "1 1 480px" }}>
          {CATEGORIES.map((item) => (
            <button key={item.label} className="btn chip" aria-pressed={item.label === category} onClick={() => setCategory(item.label)}>
              {item.label}
            </button>
          ))}
        </div>
        <input
          aria-label="テンプレートを探す"
          placeholder="名前や、やりたいことで探す"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          style={{ flex: "1 1 240px", width: "auto" }}
        />
      </div>
      {error && !data && <LoadFailed message={errorText(error)} retry={() => mutate()} />}
      {!data && !error && <Loading />}
      <div className="grid3">
        {found.map((template) => (
          <Link key={template.id} className="tcard" href={base + "/add/template/" + template.id} style={{ textDecoration: "none", color: "inherit" }}>
            <strong>{template.name}</strong>
            <span className="sub">{template.description}</span>
            <span className="pill" style={{ marginTop: "auto" }}>
              {categoryLabel(template.category)}
            </span>
          </Link>
        ))}
      </div>
      {data && found.length === 0 && <p className="notice">見つかりませんでした。言葉を短くするか、「すべて」を選んでください。</p>}
    </>
  )
}
