import { expect, test } from "@playwright/test"

// GitHub: つなぐ → 9 つの質問 → ビルドの失敗 → やり直し → 公開 URL が開く → push で入れ替わる → 結び付けの解除。
// 偽の GitHub と、それにつないだ backend(backend/e2e/stack)と、その backend につないだ画面を、先に起動しておく。
// 本物の GitHub と ghcr.io には、何も送らない。

const FRONT = process.env.E2E_GITHUB_URL ?? ""
const CONTROL = process.env.E2E_GITHUB_CONTROL ?? ""
const PUBLIC = process.env.E2E_PUBLIC_URL ?? "http://127.0.0.1:18084"
const SUFFIX = Math.random().toString(36).slice(2, 8)
const USER = "e2eg" + SUFFIX
const HOST = "e2eg-" + SUFFIX
const PASSWORD = "correct-horse-battery-9X"

test("GitHub から追加して、失敗をやり直し、push で入れ替える", async ({ page, request }) => {
  test.skip(!FRONT || !CONTROL, "E2E_GITHUB_URL と E2E_GITHUB_CONTROL が無いので、GitHub の画面は確かめられません")
  test.setTimeout(15 * 60 * 1000)

  await page.goto(FRONT + "/signup")
  await page.fill('input[autocomplete="username"]', USER)
  await page.fill('input[type="password"]', PASSWORD)
  await page.getByRole("button", { name: "登録する" }).click()
  await page.getByRole("button", { name: "＋ プロジェクトを作る" }).click()
  await page.getByLabel("プロジェクトの名前").fill("GitHub の確認")
  await page.getByRole("button", { name: "作る", exact: true }).click()
  await expect(page.getByRole("heading", { name: "構成図" })).toBeVisible()
  const projectUrl = page.url()
  await page.goto(projectUrl + "/workloads")

  // 許可を拒否すると、理由が出て、さっきの画面に戻る
  await request.post(CONTROL + "/control/deny?on=1")
  await page.goto(projectUrl + "/add")
  await page.getByRole("link", { name: /リポジトリを選ぶ/ }).click()
  await page.getByRole("button", { name: "GitHub につなぐ" }).click()
  await expect(page.getByText("GitHub で許可されませんでした。")).toBeVisible()
  await expect(page).toHaveURL(/\/add\/code/)
  await request.post(CONTROL + "/control/deny?on=0")

  // つなぐ
  await page.getByRole("button", { name: "GitHub につなぐ" }).click()
  await expect(page.getByText("GitHub につながりました。")).toBeVisible()
  await expect(page.getByText("e2e-owner/site")).toBeVisible()

  // 10 の質問
  await page.getByRole("button", { name: /e2e-owner\/site/ }).click()
  await page.getByRole("button", { name: "次へ" }).click()
  await page.getByRole("button", { name: "次へ" }).click()
  await page.getByRole("button", { name: /Dockerfile を使う/ }).click()
  await page.getByRole("button", { name: "次へ" }).click()
  await page.getByRole("button", { name: "次へ" }).click()
  await page.getByRole("button", { name: "次へ" }).click()
  await expect(page.getByLabel("どのポートで待ち受けていますか?")).toHaveValue("8080")
  await page.getByLabel("ドメインの前の部分").fill(HOST)
  await page.getByRole("button", { name: "次へ" }).click()
  await page.getByRole("button", { name: "次へ" }).click()
  await page.getByRole("button", { name: "次へ" }).click()
  await page.getByRole("button", { name: /0.5 コア.*512 MB/ }).click()
  await page.getByRole("button", { name: "次へ" }).click()
  await expect(page.getByText("起動する(0.5 コア・512 MB × 1 台)")).toBeVisible()
  await page.getByRole("button", { name: "この内容で追加する" }).click()

  // ビルドの待ち → 失敗(理由と、失敗した手順が出る) → やり直し
  await expect(page.getByRole("heading", { name: "ビルドしています" })).toBeVisible({ timeout: 60_000 })
  await request.post(CONTROL + "/control/build?success=0&step=build")
  await expect(page.getByText("何が起きたか:ビルドに失敗しました。")).toBeVisible({ timeout: 60_000 })
  await expect(page.getByText("失敗した手順:イメージを組み立てる")).toBeVisible()
  await request.post(CONTROL + "/control/build?success=1")
  await page.getByRole("button", { name: "もう一度やる" }).click()

  // 完了と、公開 URL
  await expect(page.getByRole("heading", { name: "追加が終わりました" })).toBeVisible({ timeout: 5 * 60 * 1000 })
  await expect(page.getByRole("link", { name: new RegExp(HOST + "-run") })).toBeVisible()
  await expect
    .poll(async () => (await request.get(PUBLIC + "/", { headers: { Host: HOST + "-run.localtest.me" }, failOnStatusCode: false })).status(), { timeout: 5 * 60 * 1000 })
    .toBeLessThan(400)

  // ワークロードの一覧: 中身は GitHub のリポジトリ
  await page.goto(projectUrl + "/workloads")
  await expect(page.getByText("GitHub e2e-owner/site")).toBeVisible()

  // push: イメージが入れ替わる
  await request.post(CONTROL + "/control/second")
  await request.post(CONTROL + "/control/build?success=1")
  await page.getByRole("link", { name: /site/ }).first().click()
  await expect(page.getByText(/nginx-unprivileged:1.26-alpine/).first()).toBeVisible({ timeout: 3 * 60 * 1000 })

  // 自動更新の切り替えと、解除
  await page.getByRole("button", { name: "自動更新を止める" }).click()
  await expect(page.getByRole("button", { name: "自動更新を始める" })).toBeVisible()
  await page.getByRole("button", { name: "結び付けを解除する" }).click()
  await page.getByRole("button", { name: "解除する", exact: true }).click()
  await expect(page.getByRole("button", { name: "結び付けを解除する" })).toHaveCount(0)
  await expect(page.getByRole("heading", { name: "site" }).first()).toBeVisible()

  // 後始末(自分のプロジェクトだけを消す)
  await page.goto(projectUrl + "/settings")
  await page.getByRole("button", { name: "プロジェクトを削除する" }).click()
  await page.getByRole("button", { name: "削除する", exact: true }).click()
  await expect(page.getByRole("heading", { name: "プロジェクト一覧" })).toBeVisible()
})
