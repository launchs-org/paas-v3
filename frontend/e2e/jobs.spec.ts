import { expect, test, type Page } from "@playwright/test"

// ジョブ: 作る → 今すぐ実行 → 成功 → ログ。失敗するコマンド → 失敗と理由。

const SUFFIX = Math.random().toString(36).slice(2, 8)
const USER = "e2ej" + SUFFIX
const PASSWORD = "correct-horse-battery-9X"

/** 同じ origin の API を、ログイン済みの Cookie で呼ぶ(ワークロードを作る準備にだけ使う) */
async function apiPost(page: Page, path: string, body: unknown) {
  const origin = new URL(page.url()).origin
  const response = await page.request.post(origin + "/api/v1" + path, { data: body, headers: { Origin: origin } })
  expect(response.status(), path).toBeLessThan(300)
  return response.json()
}

test("ジョブを作って動かし、成功と失敗を確かめる", async ({ page }) => {
  await page.goto("/signup")
  await page.fill('input[autocomplete="username"]', USER)
  await page.fill('input[type="password"]', PASSWORD)
  await page.getByRole("button", { name: "登録する" }).click()
  await page.getByRole("button", { name: "＋ プロジェクトを作る" }).click()
  await page.getByLabel("プロジェクトの名前").fill("ジョブの確認")
  await page.getByRole("button", { name: "作る", exact: true }).click()
  await expect(page.getByRole("heading", { name: "構成図" })).toBeVisible()
  const projectUrl = page.url()
  await page.goto(projectUrl + "/workloads")
  const projectId = projectUrl.split("/projects/")[1]

  // プロジェクトが使えるようになってから、ジョブの元になる spec を、ワークロードを作って用意する
  await expect
    .poll(async () => ((await (await page.request.get("/api/v1/projects/" + projectId)).json()) as { status: string }).status, { timeout: 2 * 60 * 1000 })
    .toBe("active")
  await apiPost(page, "/projects/" + projectId + "/workloads", { name: "base", image: "busybox:1.36", command: ["sleep", "3600"], cpu: 0.1, memory_mb: 64 })

  await page.goto(projectUrl + "/jobs")
  await expect(page.getByText("専有のボリュームは、ジョブにはつなげません").first()).toBeVisible()

  // 成功するジョブ
  await page.getByRole("button", { name: /ジョブを作る/ }).click()
  await page.getByLabel("名前", { exact: true }).fill("あいさつ")
  await page.getByLabel("実行するコマンド").fill("echo hello-from-job")
  await page.getByRole("button", { name: "作る", exact: true }).click()
  await expect(page.getByRole("heading", { name: "あいさつ" })).toBeVisible()
  await page.getByRole("button", { name: "あいさつ を今すぐ動かす" }).click()
  await page.getByRole("button", { name: "動かす", exact: true }).click()
  await expect(page.getByText("✓ 成功しました").first()).toBeVisible({ timeout: 4 * 60 * 1000 })
  await page.getByRole("button", { name: "あいさつ のログを見る" }).first().click()
  await expect(page.getByRole("dialog").getByLabel("ログ")).toContainText("hello-from-job", { timeout: 60_000 })
  await page.getByRole("button", { name: "閉じる" }).click()

  // 失敗するジョブ(終了コードが 3)
  await page.getByRole("button", { name: /ジョブを作る/ }).click()
  await page.getByLabel("名前", { exact: true }).fill("こわれる")
  await page.getByLabel("実行するコマンド").fill("sh -c 'exit 3'")
  await page.getByRole("button", { name: "作る", exact: true }).click()
  await expect(page.getByRole("heading", { name: "こわれる" })).toBeVisible()
  await page.getByRole("button", { name: "こわれる を今すぐ動かす" }).click()
  await page.getByRole("button", { name: "動かす", exact: true }).click()
  await expect(page.getByText("▲ 失敗しました").first()).toBeVisible({ timeout: 4 * 60 * 1000 })
  await expect(page.getByText(/終了コード 3/).first()).toBeVisible()

  // 一時停止と再開は、決まった時間のジョブだけ。変える画面では、手で動かすジョブは「予定を休む」が出ない
  await expect(page.getByRole("button", { name: "こわれる の予定を休む" })).toHaveCount(0)

  // 後始末(自分のプロジェクトだけを消す)
  await page.goto(projectUrl + "/settings")
  await page.getByRole("button", { name: "プロジェクトを削除する" }).click()
  await page.getByRole("button", { name: "削除する", exact: true }).click()
  await expect(page.getByRole("heading", { name: "プロジェクト一覧" })).toBeVisible()
})
