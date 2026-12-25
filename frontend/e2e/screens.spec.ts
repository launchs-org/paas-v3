import { expect, test, type Page } from "@playwright/test"

// 変えた画面の写真を、1280px と 390px で撮る(見本との見比べ用)。E2E_SHOTS=出力先 を渡したときだけ動く。
// 写真は git に入れない。

const OUT = process.env.E2E_SHOTS ?? ""
const FRONT = process.env.E2E_GITHUB_URL ?? ""
const CONTROL = process.env.E2E_GITHUB_CONTROL ?? ""
const SUFFIX = Math.random().toString(36).slice(2, 8)
const PASSWORD = "correct-horse-battery-9X"
const SIZES = [
  { name: "1280", width: 1280, height: 900 },
  { name: "390", width: 390, height: 844 },
]

/** 2 つの幅で、いまの画面を撮る */
async function shoot(page: Page, name: string) {
  for (const size of SIZES) {
    await page.setViewportSize({ width: size.width, height: size.height })
    await page.waitForTimeout(400)
    await page.screenshot({ path: OUT + "/" + name + "-" + size.name + ".png", fullPage: true })
  }
  await page.setViewportSize({ width: 1280, height: 900 })
}

test("画面", async ({ page, request }) => {
  test.skip(!OUT, "E2E_SHOTS が無いので、写真は撮りません")
  test.setTimeout(10 * 60 * 1000)
  await page.goto("/signup")
  await page.fill('input[autocomplete="username"]', "shot" + SUFFIX)
  await page.fill('input[type="password"]', PASSWORD)
  await page.getByRole("button", { name: "登録する" }).click()
  await page.getByRole("button", { name: "＋ プロジェクトを作る" }).click()
  await page.getByLabel("プロジェクトの名前").fill("写真")
  await page.getByRole("button", { name: "作る", exact: true }).click()
  await expect(page.getByRole("heading", { name: "構成図" })).toBeVisible()
  const projectUrl = page.url()
  await page.goto(projectUrl + "/workloads")
  await shoot(page, "app-header-project")

  await page.getByRole("link", { name: "＋ ワークロードを追加する" }).click()
  await shoot(page, "app-choose")
  await page.getByPlaceholder("名前や、やりたいことで探す").fill("WordPress")
  await page.getByRole("link", { name: /WordPress/ }).first().click()
  await expect(page.getByText("作るもの", { exact: true })).toBeVisible()
  await shoot(page, "app-template-closed")
  await page.getByRole("button", { name: "変える" }).first().click()
  await shoot(page, "app-template-open")
  await page.getByLabel("公開 URL の名前").fill("shot-" + SUFFIX)
  await page.getByRole("button", { name: "この内容で追加する" }).click()
  await expect(page.getByRole("heading", { name: "追加が終わりました" })).toBeVisible({ timeout: 5 * 60 * 1000 })
  await shoot(page, "app-template-done")

  await page.goto(projectUrl + "/workloads")
  await expect(page.getByText("テンプレート WordPress").first()).toBeVisible()
  await shoot(page, "app-workloads")
  await page.getByRole("link", { name: "web", exact: true }).first().click()
  await page.getByRole("link", { name: "履歴" }).click()
  await expect(page.getByText("最初の版")).toBeVisible()
  await shoot(page, "app-history")
  await page.getByRole("link", { name: "ネットワーク" }).click()
  await expect(page.getByText("データベースにつなぐ")).toBeVisible()
  await shoot(page, "app-network-db")
  await page.goto(projectUrl + "/settings")
  await shoot(page, "app-settings")
  await page.goto(projectUrl + "/jobs")
  await shoot(page, "app-jobs")
  await page.goto(projectUrl + "/add")
  await shoot(page, "app-add-github-disabled")

  // 後始末(自分のプロジェクトだけを消す)
  await page.goto(projectUrl + "/settings")
  await page.getByRole("button", { name: "プロジェクトを削除する" }).click()
  await page.getByRole("button", { name: "削除する", exact: true }).click()
  await expect(page.getByRole("heading", { name: "プロジェクト一覧" })).toBeVisible()
  void request
})

test("GitHub の画面", async ({ page, request }) => {
  test.skip(!OUT || !FRONT || !CONTROL, "E2E_SHOTS と GitHub の設定が無いので、写真は撮りません")
  test.setTimeout(10 * 60 * 1000)
  await page.goto(FRONT + "/signup")
  await page.fill('input[autocomplete="username"]', "gshot" + SUFFIX)
  await page.fill('input[type="password"]', PASSWORD)
  await page.getByRole("button", { name: "登録する" }).click()
  await page.getByRole("button", { name: "＋ プロジェクトを作る" }).click()
  await page.getByLabel("プロジェクトの名前").fill("GitHub の写真")
  await page.getByRole("button", { name: "作る", exact: true }).click()
  await expect(page.getByRole("heading", { name: "構成図" })).toBeVisible()
  const projectUrl = page.url()
  await page.goto(projectUrl + "/workloads")
  await page.goto(projectUrl + "/add/code")
  await shoot(page, "gh-connect")
  await page.getByRole("button", { name: "GitHub につなぐ" }).click()
  await expect(page.getByText("GitHub につながりました。")).toBeVisible()
  await page.getByRole("button", { name: /e2e-owner\/site/ }).click()
  await expect(page.getByText("ブランチ main").first()).toBeVisible()
  await shoot(page, "gh-q1-repo")
  await page.getByRole("button", { name: "次へ" }).click()
  await page.getByRole("button", { name: "次へ" }).click()
  await page.getByRole("button", { name: /Dockerfile を使う/ }).click()
  await shoot(page, "gh-q3-build")
  for (let index = 0; index < 3; index++) await page.getByRole("button", { name: "次へ" }).click()
  await page.getByLabel("ドメインの前の部分").fill("gshot-" + SUFFIX)
  await shoot(page, "gh-q6-public")
  for (let index = 0; index < 3; index++) await page.getByRole("button", { name: "次へ" }).click()
  await shoot(page, "gh-q9-confirm")
  await page.getByRole("button", { name: "この内容で追加する" }).click()
  await expect(page.getByRole("heading", { name: "ビルドしています" })).toBeVisible({ timeout: 60_000 })
  await shoot(page, "gh-building")
  await request.post(CONTROL + "/control/build?success=0&step=build")
  await expect(page.getByText("何が起きたか:ビルドに失敗しました。")).toBeVisible({ timeout: 60_000 })
  await shoot(page, "gh-failed")
  await request.post(CONTROL + "/control/build?success=1")
  await page.getByRole("button", { name: "もう一度やる" }).click()
  await expect(page.getByRole("heading", { name: "追加が終わりました" })).toBeVisible({ timeout: 5 * 60 * 1000 })
  await shoot(page, "gh-done")
  await page.goto(projectUrl + "/workloads")
  await shoot(page, "gh-workloads")
  await page.getByRole("link", { name: /site/ }).first().click()
  await expect(page.getByText("GitHub と結び付いています")).toBeVisible()
  await shoot(page, "gh-workload-link")

  await page.goto(projectUrl + "/settings")
  await page.getByRole("button", { name: "プロジェクトを削除する" }).click()
  await page.getByRole("button", { name: "削除する", exact: true }).click()
  await expect(page.getByRole("heading", { name: "プロジェクト一覧" })).toBeVisible()
})
