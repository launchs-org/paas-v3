import { defineConfig } from "@playwright/test"

// 画面の通しの確認。画面(13000)と backend が起動していること(task up)
export default defineConfig({
  testDir: "./e2e",
  timeout: 10 * 60 * 1000,
  expect: { timeout: 20_000 },
  workers: 1,
  reporter: [["list"]],
  use: { actionTimeout: 30_000, baseURL: process.env.E2E_BASE_URL ?? "http://127.0.0.1:13000", screenshot: "only-on-failure" },
})
