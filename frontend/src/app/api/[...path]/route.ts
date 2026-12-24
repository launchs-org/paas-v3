// /api を backend へ中継する。画面と同じ origin にして、Cookie と Origin の確かめ(CSRF)をそのまま通すため。
// 環境変数 BACKEND_URL は、起動のときに読む(ビルドのときではない)。

import type { NextRequest } from "next/server"

export const dynamic = "force-dynamic"

/** 中継するときに渡さない、要求の項目 */
const DROP_REQUEST = ["host", "connection", "content-length", "accept-encoding"]

/** 中継するときに渡さない、応答の項目(本文は読み込み済みで、長さと圧縮が変わるため) */
const DROP_RESPONSE = ["content-encoding", "content-length", "transfer-encoding", "connection", "set-cookie"]

/** backend に要求をそのまま渡して、応答をそのまま返す */
async function proxy(request: NextRequest, context: { params: Promise<{ path: string[] }> }): Promise<Response> {
  const { path } = await context.params
  const backend = process.env.BACKEND_URL ?? "http://127.0.0.1:18191"
  const target = backend + "/api/" + path.join("/") + request.nextUrl.search
  const headers = new Headers(request.headers)
  DROP_REQUEST.forEach((name) => headers.delete(name))
  const hasBody = request.method !== "GET" && request.method !== "HEAD"
  let upstream: Response
  try {
    upstream = await fetch(target, {
      method: request.method,
      headers,
      body: hasBody ? request.body : undefined,
      // 本文を流して渡すときに要る(Node の fetch の決まり)
      ...(hasBody ? { duplex: "half" } : {}),
      redirect: "manual",
      cache: "no-store",
    } as RequestInit)
  } catch {
    return Response.json({ error: { code: "backend_unavailable", message: "サーバーにつながりません。しばらくしてから、もう一度試してください。" } }, { status: 502 })
  }
  const out = new Headers(upstream.headers)
  DROP_RESPONSE.forEach((name) => out.delete(name))
  upstream.headers.getSetCookie().forEach((cookie) => out.append("set-cookie", cookie))
  return new Response(upstream.body, { status: upstream.status, headers: out })
}

export { proxy as GET, proxy as POST, proxy as PUT, proxy as PATCH, proxy as DELETE }
