"use client"

// 画面全体で共有するもの(読み取りの設定、確かめの窓、公開 URL の設定)

import { createContext, useContext, type ReactNode } from "react"
import useSWR, { SWRConfig } from "swr"
import { api } from "@/lib/api"
import { DialogProvider } from "./Dialog"

/** 公開 URL の組み立てに要る設定 */
interface AppConfig {
  appDomain: string
  scheme: string
}

const ConfigContext = createContext<AppConfig>({ appDomain: "localtest.me", scheme: "http" })

/** 公開 URL の設定を読む */
export function useAppConfig(): AppConfig {
  return useContext(ConfigContext)
}

/** 公開 URL の名前から、完全な URL を作る */
export function publicUrl(config: AppConfig, name: string): string {
  return config.scheme + "://" + name + "-run." + config.appDomain
}

/** 設定を 1 回だけ読んで配る */
function ConfigLoader({ children }: { children: ReactNode }) {
  // backend の /auth/config が、公開 URL の組み立て方を返す(画面に同じ設定を二重に持たない)
  const { data } = useSWR<AppConfig>("/api/v1/auth/config", () => api.get<{ app_domain: string; url_scheme: string }>("/auth/config").then((config) => ({ appDomain: config.app_domain, scheme: config.url_scheme })), {
    revalidateOnFocus: false,
    refreshInterval: 0,
  })
  return <ConfigContext.Provider value={data ?? { appDomain: "localtest.me", scheme: "http" }}>{children}</ConfigContext.Provider>
}

/** まとめて包む */
export function Providers({ children }: { children: ReactNode }) {
  return (
    <SWRConfig value={{ dedupingInterval: 1000 }}>
      <ConfigLoader>
        <DialogProvider>{children}</DialogProvider>
      </ConfigLoader>
    </SWRConfig>
  )
}
