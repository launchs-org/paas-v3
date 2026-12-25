"use client"

// 動かすリポジトリを選ぶ一覧: 検索、所有者と言語での絞り込み、枠の中のスクロール

import { useState } from "react"
import { ago } from "@/lib/format"
import type { GithubRepo } from "./api"

/** 所有者(「所有者/名前」の前半) */
function ownerOf(repo: GithubRepo): string {
  return repo.full_name.split("/")[0]
}

/** 重なりを除いて、名前の順に並べる */
function unique(values: (string | null)[]): string[] {
  return [...new Set(values.filter((value): value is string => !!value))].sort((left, right) => left.localeCompare(right))
}

/** 絞り込みの 1 つ。選べるものが 1 種類しか無ければ出さない */
function Filter({ label, value, values, onChange }: { label: string; value: string; values: string[]; onChange: (value: string) => void }) {
  if (values.length < 2) return null
  return (
    <label>
      {label}
      <select value={value} onChange={(event) => onChange(event.target.value)}>
        <option value="">すべて</option>
        {values.map((item) => (
          <option key={item} value={item}>
            {item}
          </option>
        ))}
      </select>
    </label>
  )
}

/** リポジトリの一覧。chosen は、選んでいる「所有者/名前」 */
export function RepoList({ repos, chosen, onChoose }: { repos: GithubRepo[]; chosen: string; onChoose: (fullName: string) => void }) {
  const [search, setSearch] = useState("")
  const [owner, setOwner] = useState("")
  const [language, setLanguage] = useState("")
  const words = search.trim().toLowerCase()
  const matches = (repo: GithubRepo) =>
    (!owner || ownerOf(repo) === owner) &&
    (!language || repo.language === language) &&
    (!words || [repo.full_name, repo.description].some((text) => text?.toLowerCase().includes(words)))
  // 選んだものは、条件に当てはまらなくても残す(何を選んだかが、見えなくならないように)。
  const shown = repos.filter((repo) => repo.full_name === chosen || matches(repo))
  return (
    <>
      <div className="filters">
        <label style={{ flex: "1 1 240px" }}>
          リポジトリを探す
          <input type="search" value={search} onChange={(event) => setSearch(event.target.value)} placeholder="名前か説明" />
        </label>
        <Filter label="所有者" value={owner} values={unique(repos.map(ownerOf))} onChange={setOwner} />
        <Filter label="言語" value={language} values={unique(repos.map((repo) => repo.language))} onChange={setLanguage} />
      </div>
      <p className="sub" role="status">
        {shown.length === repos.length ? repos.length + " 件" : repos.length + " 件のうち " + shown.length + " 件"}
      </p>
      {shown.length === 0 && <p className="notice">当てはまるリポジトリはありません。</p>}
      {shown.length > 0 && (
        <div className="repos" role="group" aria-label="リポジトリの一覧">
          {shown.map((repo) => (
            <button key={repo.full_name} className="choice" aria-pressed={chosen === repo.full_name} disabled={repo.archived} onClick={() => onChoose(repo.full_name)}>
              <span aria-hidden="true" className="dot" />
              <span>
                <strong>{repo.full_name}</strong>
                {repo.description && <span className="about">{repo.description}</span>}
                <span className="sub facts">
                  {repo.archived && <span>アーカイブされているので選べません</span>}
                  {repo.language && <span>{repo.language}</span>}
                  <span>{"ブランチ " + repo.default_branch}</span>
                  {repo.pushed_at && <span>{ago(repo.pushed_at) + "に更新"}</span>}
                </span>
              </span>
            </button>
          ))}
        </div>
      )}
    </>
  )
}
