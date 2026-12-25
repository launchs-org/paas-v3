import { expect, test, type Page } from "@playwright/test"

// 登録 → テンプレートの公開 → 公開 URL → ルートのパス → 容量 → 版の巻き戻し → ほかの画面 → 390px
// 同じプロジェクトを順に使うので、1 つのテストの中で流す。公開名は全体で一意なので、乱数を付ける。

const SUFFIX = Math.random().toString(36).slice(2, 8)
const USER = "e2e" + SUFFIX
const PASSWORD = "correct-horse-battery-9X"
const HOST = "e2e-" + SUFFIX
const PUBLIC = process.env.E2E_PUBLIC_URL ?? "http://127.0.0.1:18084"

/** 横にはみ出していないことを確かめる */
async function noOverflow(page: Page) {
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(overflow).toBeLessThanOrEqual(0)
}

test("登録から、公開、変更、巻き戻しまで", async ({ page, request }) => {
  // 登録
  await page.goto("/signup")
  await page.fill('input[autocomplete="username"]', USER)
  await page.fill('input[type="password"]', PASSWORD)
  await page.getByRole("button", { name: "登録する" }).click()
  await expect(page.getByRole("heading", { name: "プロジェクト一覧" })).toBeVisible()

  // プロジェクト
  await page.getByRole("button", { name: "＋ プロジェクトを作る" }).click()
  await page.getByLabel("プロジェクトの名前").fill("はじめてのプロジェクト")
  await page.getByRole("button", { name: "作る", exact: true }).click()
  await expect(page.getByRole("heading", { name: "構成図" })).toBeVisible()
  const projectUrl = page.url()
  await page.goto(projectUrl + "/workloads")

  // テンプレート(Memos: ボリュームと公開 URL がある)
  await page.getByRole("link", { name: "＋ ワークロードを追加する" }).click()
  await page.getByPlaceholder("名前や、やりたいことで探す").fill("Memos")
  await page.getByRole("link", { name: /Memos/ }).click()
  await page.getByLabel("公開 URL の名前").fill(HOST)
  await page.getByRole("button", { name: "この内容で追加する" }).click()
  await expect(page.getByRole("heading", { name: "追加が終わりました" })).toBeVisible({ timeout: 5 * 60 * 1000 })

  // 公開 URL(Host を付けて、公開の入口に聞く)
  await expect
    .poll(async () => (await request.get(PUBLIC + "/", { headers: { Host: HOST + "-run.localtest.me" }, failOnStatusCode: false })).status(), { timeout: 5 * 60 * 1000 })
    .toBe(200)

  // ワークロードの画面
  await page.goto(projectUrl + "/workloads")
  await page.getByRole("link", { name: /memos/ }).first().click()
  await expect(page.getByText("稼働中").first()).toBeVisible({ timeout: 3 * 60 * 1000 })

  // ルートのパスの追加(同じワークロードの /app に届ける)
  await page.goto(projectUrl + "/routes")
  await page.getByRole("button", { name: /にパスを追加する/ }).click()
  await page.getByLabel("パス", { exact: true }).fill("/app")
  await page.getByRole("button", { name: "追加する", exact: true }).click()
  await expect(page.getByText("/app", { exact: true })).toBeVisible()

  // ボリュームの容量の拡大
  await page.goto(projectUrl + "/volumes")
  await page.getByRole("button", { name: /の容量を増やす/ }).first().click()
  await page.getByRole("button", { name: "+1024 MB" }).click()
  await page.getByRole("button", { name: "増やす", exact: true }).click()
  await expect(page.getByText("2048 MB").first()).toBeVisible({ timeout: 2 * 60 * 1000 })

  // 環境変数を変えて反映し、版を巻き戻す
  await page.goto(projectUrl + "/workloads")
  await page.getByRole("link", { name: /memos/ }).first().click()
  await page.getByRole("link", { name: "スペック", exact: true }).click()
  await page.getByRole("link", { name: "spec を直す" }).click()
  await page.getByLabel("環境変数").fill("E2E_FLAG=1")
  await page.getByRole("button", { name: "新しい版にする" }).click()
  await expect(page.getByRole("dialog")).toHaveCount(0, { timeout: 60_000 })
  await page.goto(projectUrl + "/workloads")
  await page.getByRole("link", { name: /memos/ }).first().click()
  await page.getByRole("link", { name: "履歴" }).click()
  await page.getByRole("button", { name: "この版に戻す" }).click()
  await page.getByRole("button", { name: "この版に戻す" }).last().click()
  await expect(page.getByText("✓ 今の版")).toBeVisible()
  await page.getByRole("link", { name: "概要" }).click()
  await expect(page.getByText("・v1 が稼働中")).toBeVisible({ timeout: 60_000 })

  // ほかの画面が開ける
  for (const [path, heading] of [
    ["/services", "サービス"],
    ["/jobs", "ジョブ"],
    ["/logs", "ログ"],
    ["/settings", "設定"],
  ]) {
    await page.goto(projectUrl + path)
    await expect(page.getByRole("heading", { name: heading, exact: true })).toBeVisible()
  }
  await page.goto("/account")
  await expect(page.getByRole("heading", { name: "アカウント" })).toBeVisible()

  // GitHub は設定が無いこの backend では、理由を書いて押せない。ジョブは作れる
  await page.goto(projectUrl + "/add")
  await expect(page.getByRole("button", { name: /リポジトリを選ぶ/ })).toBeDisabled()
  await expect(page.getByText("GitHub との連携が設定されていない")).toBeVisible()
  await page.goto(projectUrl + "/jobs")
  await expect(page.getByRole("button", { name: /ジョブを作る/ })).toBeEnabled()

  // 詳しい設定のあるテンプレートの説明は、「。。」で終わらない
  await page.goto(projectUrl + "/add")
  await page.getByPlaceholder("名前や、やりたいことで探す").fill("Memos")
  await page.getByRole("link", { name: /Memos/ }).click()
  await expect(page.getByText("作るもの", { exact: true })).toBeVisible()
  expect(await page.locator("body").innerText()).not.toContain("。。")

  // 390px で横にはみ出さない
  await page.setViewportSize({ width: 390, height: 844 })
  for (const path of ["", "/add", "/volumes", "/services", "/routes", "/jobs", "/logs", "/settings"]) {
    await page.goto(projectUrl + path)
    await expect(page.locator("h1").first()).toBeVisible()
    await noOverflow(page)
  }
  await page.goto("/account")
  await noOverflow(page)

  // 後始末(自分のプロジェクトだけを消す)
  await page.setViewportSize({ width: 1280, height: 900 })
  await page.goto(projectUrl + "/settings")
  await page.getByRole("button", { name: "プロジェクトを削除する" }).click()
  await page.getByRole("button", { name: "削除する", exact: true }).click()
  await expect(page.getByRole("heading", { name: "プロジェクト一覧" })).toBeVisible()
})
