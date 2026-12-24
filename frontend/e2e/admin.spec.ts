import { expect, test, type Browser, type Page } from "@playwright/test"

// 管理者: 招待の発行(コードは 1 回だけ見える)、BAN で入れなくなる、一時のパスワード、管理者でない人にはタブも画面も無い。
// 管理者は、事前に作っておく(task admin:create)。E2E_ADMIN_USER と E2E_ADMIN_PASSWORD で渡す。

const SUFFIX = Math.random().toString(36).slice(2, 8)
const ADMIN_USER = process.env.E2E_ADMIN_USER ?? ""
const ADMIN_PASSWORD = process.env.E2E_ADMIN_PASSWORD ?? ""
const PASSWORD = "correct-horse-battery-9X"
const NEW_PASSWORD = "another-horse-battery-7Y"

/** 登録する(登録のあとは、ログインした状態になる) */
async function signup(page: Page, name: string) {
  await page.goto("/signup")
  await page.fill('input[autocomplete="username"]', name)
  await page.fill('input[type="password"]', PASSWORD)
  await page.getByRole("button", { name: "登録する" }).click()
  await expect(page.getByRole("heading", { name: "プロジェクト一覧" })).toBeVisible()
}

/** 別の人の画面(Cookie が混ざらない) */
async function another(browser: Browser) {
  const context = await browser.newContext()
  return { context, page: await context.newPage() }
}

test("管理者の画面", async ({ browser, page }) => {
  test.skip(!ADMIN_USER || !ADMIN_PASSWORD, "E2E_ADMIN_USER と E2E_ADMIN_PASSWORD が無いので、管理者の画面は確かめられません")
  const banned = "e2eb" + SUFFIX
  const reset = "e2er" + SUFFIX
  const plain = "e2ep" + SUFFIX

  // 管理者でない人には、タブが出ず、URL を開いても中身が出ない
  await signup(page, plain)
  await expect(page.getByRole("link", { name: "管理" })).toHaveCount(0)
  await page.goto("/admin")
  await expect(page.getByRole("heading", { name: "プロジェクト一覧" })).toBeVisible()
  await expect(page.getByRole("navigation", { name: "管理のメニュー" })).toHaveCount(0)
  const apiStatus = await page.request.get("/api/v1/admin/users")
  expect(apiStatus.status()).toBe(403)

  // BAN される人と、一時のパスワードを出される人
  const bannedSide = await another(browser)
  await signup(bannedSide.page, banned)
  const resetSide = await another(browser)
  await signup(resetSide.page, reset)

  // 管理者でログイン
  const admin = await another(browser)
  await admin.page.goto("/login")
  await admin.page.fill('input[autocomplete="username"]', ADMIN_USER)
  await admin.page.fill('input[type="password"]', ADMIN_PASSWORD)
  await admin.page.getByRole("button", { name: "ログインする" }).click()
  await admin.page.getByRole("link", { name: "管理" }).click()
  await expect(admin.page.getByRole("heading", { name: "管理" })).toBeVisible()
  await expect(admin.page.getByText("アクセスログは、いまは保留です。")).toBeVisible()

  // 招待: コードは作った直後の 1 回だけ
  await admin.page.getByRole("link", { name: "招待" }).click()
  await admin.page.getByLabel("メモ(誰に渡すか)").fill("e2e-" + SUFFIX)
  await admin.page.getByRole("button", { name: "招待コードを作る" }).click()
  const code = (await admin.page.getByTestId("once-secret").innerText()).trim()
  expect(code.length).toBeGreaterThan(10)
  await admin.page.getByRole("button", { name: "控えたので閉じる" }).click()
  await expect(admin.page.getByText(code)).toHaveCount(0)
  await expect(admin.page.getByText("e2e-" + SUFFIX)).toBeVisible()
  await admin.page.reload()
  await expect(admin.page.getByText(code)).toHaveCount(0)
  await admin.page.getByRole("button", { name: /を取り消す/ }).first().click()
  await admin.page.getByRole("button", { name: "取り消す", exact: true }).last().click()
  await expect(admin.page.getByText("取り消しました").first()).toBeVisible()

  // BAN: 入れなくなる
  await admin.page.getByRole("link", { name: "ユーザー" }).click()
  await admin.page.getByLabel("ユーザー名で探す").fill(banned)
  await admin.page.getByRole("button", { name: "探す" }).click()
  await admin.page.getByRole("button", { name: banned + " を BAN する" }).click()
  await admin.page.getByRole("button", { name: "BAN する", exact: true }).last().click()
  await expect(admin.page.getByText("BAN", { exact: true }).first()).toBeVisible()
  const loginPage = await another(browser)
  await loginPage.page.goto("/login")
  await loginPage.page.fill('input[autocomplete="username"]', banned)
  await loginPage.page.fill('input[type="password"]', PASSWORD)
  await loginPage.page.getByRole("button", { name: "ログインする" }).click()
  await expect(loginPage.page.getByRole("alert")).toBeVisible()
  await expect(loginPage.page.getByRole("heading", { name: "プロジェクト一覧" })).toHaveCount(0)

  // 一時のパスワード: 1 回だけ見える。使うと、パスワードの変更の画面になる
  await admin.page.getByLabel("ユーザー名で探す").fill(reset)
  await admin.page.getByRole("button", { name: "探す" }).click()
  await admin.page.getByRole("button", { name: reset + " に一時のパスワードを出す" }).click()
  await admin.page.getByRole("button", { name: "出す", exact: true }).click()
  const temporary = (await admin.page.getByTestId("once-secret").innerText()).trim()
  await admin.page.getByRole("button", { name: "控えたので閉じる" }).click()
  await expect(admin.page.getByText(temporary)).toHaveCount(0)
  const resetLogin = await another(browser)
  await resetLogin.page.goto("/login")
  await resetLogin.page.fill('input[autocomplete="username"]', reset)
  await resetLogin.page.fill('input[type="password"]', temporary)
  await resetLogin.page.getByRole("button", { name: "ログインする" }).click()
  await expect(resetLogin.page.getByText("パスワードを変えてください。")).toBeVisible()
  await resetLogin.page.getByLabel("今のパスワード").fill(temporary)
  await resetLogin.page.getByLabel("新しいパスワード(12 文字以上)").fill(NEW_PASSWORD)
  await resetLogin.page.getByRole("button", { name: "パスワードを変える" }).click()
  await expect(resetLogin.page.getByText("✓ パスワードを変えました。")).toBeVisible()

  // ほかのタブが開ける
  for (const [tab, text] of [
    ["概要", "ユーザー"],
    ["ログイン履歴", "ログイン"],
    ["ワークロード", "ワークロード"],
    ["上限", "既定の上限"],
    ["セキュリティ", "ブロックする"],
    ["監査ログ", "招待を作った"],
  ]) {
    await admin.page.getByRole("link", { name: tab, exact: true }).click()
    await expect(admin.page.getByText(text, { exact: false }).locator("visible=true").first()).toBeVisible()
  }
  await admin.page.setViewportSize({ width: 390, height: 844 })
  const overflow = await admin.page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(overflow).toBeLessThanOrEqual(0)

  for (const side of [bannedSide, resetSide, admin, loginPage, resetLogin]) await side.context.close()
})
