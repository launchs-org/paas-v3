// backend の API を呼ぶ入口。同じ origin の /api を通す(Next.js が backend へ中継する)。

/** API が返したエラー。code は変わらない文字列で、message は利用者に見せてよい日本語 */
export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly details: { field: string; message: string }[]

  /** エラーの内容を持つ */
  constructor(status: number, code: string, message: string, details: { field: string; message: string }[] = []) {
    super(message)
    this.name = "ApiError"
    this.status = status
    this.code = code
    this.details = details
  }
}

const BASE = "/api/v1"

/** 要求を送って、応答を読む。204 は undefined を返す */
export async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  let response: Response
  try {
    response = await fetch(BASE + path, {
      method,
      credentials: "same-origin",
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
  } catch {
    throw new ApiError(0, "network", "サーバーにつながりません。ネットワークを確かめて、もう一度試してください。")
  }
  if (response.status === 204) return undefined as T
  let payload: unknown = null
  try {
    payload = await response.json()
  } catch {
    payload = null
  }
  if (!response.ok) {
    const error = (payload as { error?: { code?: string; message?: string; details?: { field: string; message: string }[] } } | null)?.error
    throw new ApiError(response.status, error?.code ?? "unknown", error?.message ?? "うまくいきませんでした。しばらくしてから、もう一度試してください。", error?.details ?? [])
  }
  return payload as T
}

/** メソッドごとの呼び出し */
export const api = {
  get: <T>(path: string) => request<T>("GET", path),
  post: <T>(path: string, body?: unknown) => request<T>("POST", path, body ?? {}),
  put: <T>(path: string, body?: unknown) => request<T>("PUT", path, body ?? {}),
  patch: <T>(path: string, body: unknown) => request<T>("PATCH", path, body),
  del: <T = void>(path: string) => request<T>("DELETE", path),
}

/** エラーを、画面に出す文にする */
export function errorText(error: unknown): string {
  if (error instanceof ApiError) {
    const detail = error.details.length ? "(" + error.details.map((item) => item.message).join("、") + ")" : ""
    return error.message + detail
  }
  return "うまくいきませんでした。しばらくしてから、もう一度試してください。"
}
