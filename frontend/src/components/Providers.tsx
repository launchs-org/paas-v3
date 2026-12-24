"use client"

// 画面全体で共有するもの(読み取りの設定、確かめの窓、公開 URL の設定)

import { createContext, useContext, type ReactNode } from "react"
import useSWR, { SWRConfig } from "swr"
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
  const { data } = useSWR<AppConfig>("/config", (url: string) => fetch(url).then((response) => response.json()), {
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
