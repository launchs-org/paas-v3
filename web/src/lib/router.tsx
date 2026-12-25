// 画面の移動の部品。react-router の上に、画面が使う形(href を持つ Link と、push、replace)だけを用意する。

import { useMemo } from 'react'
import type { ComponentProps } from 'react'
import { Link as RouterLink, useLocation, useNavigate, useParams as useRouterParams, useSearchParams as useRouterSearch } from 'react-router'

/** 画面の中の移動。行き先は href で書く */
export function Link({ href, scroll, ...rest }: Omit<ComponentProps<typeof RouterLink>, 'to'> & { href: string; scroll?: boolean }) {
  return <RouterLink to={href} preventScrollReset={scroll === false} {...rest} />
}

/** プログラムから画面を移る */
export function useRouter() {
  const navigate = useNavigate()
  return useMemo(
    () => ({
      push: (href: string, options?: { scroll?: boolean }) => navigate(href, { preventScrollReset: options?.scroll === false }),
      replace: (href: string, options?: { scroll?: boolean }) => navigate(href, { replace: true, preventScrollReset: options?.scroll === false }),
      back: () => navigate(-1),
      refresh: () => undefined,
    }),
    [navigate],
  )
}

/** 今の画面のパス */
export function usePathname() {
  return useLocation().pathname
}

/** パスの中の値 */
export function useParams<T extends Record<string, string>>() {
  return useRouterParams() as T
}

/** URL の ? の後ろ */
export function useSearchParams() {
  return useRouterSearch()[0]
}
