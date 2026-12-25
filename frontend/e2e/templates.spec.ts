import { expect, test } from "@playwright/test"

// テンプレートの「詳しい設定」を変えて公開する。変えた CPU・メモリ・環境変数・ボリュームの大きさが、そのまま反映される。
// 公開名は全体で一意なので、乱数を付ける。

const SUFFIX = Math.random().toString(36).slice(2, 8)
const USER = "e2et" + SUFFIX
const PASSWORD = "correct-horse-battery-9X"
const HOST = "e2et-" + SUFFIX
const PUBLIC = process.env.E2E_PUBLIC_URL ?? "http://127.0.0.1:18084"

test("詳しい設定を変えて公開する", async ({ page, request }) => {
  await page.goto("/signup")
  await page.fill('input[autocomplete="username"]', USER)
  await page.fill('input[type="password"]', PASSWORD)
  await page.getByRole("button", { name: "登録する" }).click()
  await page.getByRole("button", { name: "＋ プロジェクトを作る" }).click()
  await page.getByLabel("プロジェクトの名前").fill("詳しい設定")
  await page.getByRole("button", { name: "作る", exact: true }).click()
  await expect(page.getByRole("heading", { name: "構成図" })).toBeVisible()
  const projectUrl = page.url()
  await page.goto(projectUrl + "/workloads")

  await page.getByRole("link", { name: "＋ ワークロードを追加する" }).click()
  await page.getByPlaceholder("名前や、やりたいことで探す").fill("Memos")
  await page.getByRole("link", { name: /Memos/ }).click()

  // 作るものの一覧と、詳しい設定の要約
  await expect(page.getByText("作るもの", { exact: true })).toBeVisible()
  await expect(page.getByText(/環境変数 0 件/)).toBeVisible()
  expect(await page.locator("body").innerText()).not.toContain("。。")

  // 詳しい設定を開いて、変える
  await page.getByRole("button", { name: "変える" }).first().click()
  await page.getByLabel("環境変数").first().fill("E2E_GREETING=こんにちは")
  await expect(page.getByText(/環境変数 1 件/)).toBeVisible()
  await page.getByLabel("公開 URL の名前").fill(HOST)
  await page.getByRole("button", { name: "この内容で追加する" }).click()
  await expect(page.getByRole("heading", { name: "追加が終わりました" })).toBeVisible({ timeout: 5 * 60 * 1000 })

  await expect
    .poll(async () => (await request.get(PUBLIC + "/", { headers: { Host: HOST + "-run.localtest.me" }, failOnStatusCode: false })).status(), { timeout: 5 * 60 * 1000 })
    .toBe(200)

  // 一覧の「中身」は、テンプレートの名前。環境変数の名前が、スペックに入っている
  await page.goto(projectUrl + "/workloads")
  await expect(page.getByText("テンプレート Memos").first()).toBeVisible()
  await page.getByRole("link", { name: /memos/ }).first().click()
  await page.getByRole("link", { name: "スペック", exact: true }).click()
  await expect(page.getByText(/E2E_GREETING/)).toBeVisible()
  // 履歴は、最初の版と書く
  await page.getByRole("link", { name: "履歴" }).click()
  await expect(page.getByText("最初の版")).toBeVisible()
  // データベースにつなぐ欄(データベースがまだ無い)
  await page.getByRole("link", { name: "ネットワーク" }).click()
  await expect(page.getByText("このプロジェクトには、まだデータベースがありません。")).toBeVisible()

  // 名前を変える
  await page.goto(projectUrl + "/settings")
  await page.getByLabel("プロジェクトの名前").fill("名前を変えた")
  await page.getByRole("button", { name: "名前を変える" }).click()
  await expect(page.getByText("名前を変えました。")).toBeVisible()

  // 後始末(自分のプロジェクトだけを消す)
  await page.getByRole("button", { name: "プロジェクトを削除する" }).click()
  await page.getByRole("button", { name: "削除する", exact: true }).click()
  await expect(page.getByRole("heading", { name: "プロジェクト一覧" })).toBeVisible()
})
