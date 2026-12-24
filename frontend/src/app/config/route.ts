// 画面が知る必要のある設定(公開 URL の組み立て方)を、起動のときの環境変数から返す。

export const dynamic = "force-dynamic"

/** 公開 URL は「<名前>-run.<APP_DOMAIN>」。backend の設定と同じ値を渡す(backend の API には出ていない) */
export function GET(): Response {
  return Response.json({
    appDomain: process.env.APP_DOMAIN ?? "localtest.me",
    scheme: process.env.APP_URL_SCHEME ?? "http",
  })
}
