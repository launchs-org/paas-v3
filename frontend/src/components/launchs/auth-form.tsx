import { LoaderCircle } from 'lucide-react'
import { useState } from 'react'
import { useSWRConfig } from 'swr'
import { api, ApiError, errorText } from '@/api/client'
import { useAuthConfig } from '@/api/session'
import type { User } from '@/api/types'
import { Link, useRouter, useSearchParams } from '@/lib/router'
import { LaunchsMark } from '@/components/launchs/app-shell'
import { AuthStage } from '@/components/launchs/auth-stage'
import { Field } from '@/components/launchs/controls'
import { Turnstile } from '@/components/launchs/turnstile'
import { Callout, inputClass } from '@/components/launchs/ui'
import { BlurFade } from '@/components/ui/blur-fade'
import { BorderBeam } from '@/components/ui/border-beam'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

const USERNAME = /^[A-Za-z0-9_-]{3,32}$/

export function AuthForm({ mode }: { mode: 'login' | 'signup' }) {
  const router = useRouter()
  const isSignup = mode === 'signup'
  const [userName, setUserName] = useState('')
  const [password, setPassword] = useState('')
  const [invite, setInvite] = useState('')
  const [touched, setTouched] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const [formError, setFormError] = useState('')
  // 人の操作の確認。token は 1 回しか使えないので、送るたびに attempt を進めて取り直す。
  const [humanToken, setHumanToken] = useState('')
  const [attempt, setAttempt] = useState(0)
  const { data: config } = useAuthConfig()
  const { mutate } = useSWRConfig()
  const search = useSearchParams()

  const userNameError = isSignup
    ? userName.trim() === ''
      ? 'ユーザー名を入れてください。'
      : !USERNAME.test(userName.trim())
        ? '3〜32 文字の英数字と - _ が使えます。'
        : ''
    : userName.trim() === ''
      ? 'ユーザー名を入れてください。'
      : ''
  const passwordError = password === ''
    ? 'パスワードを入れてください。'
    : isSignup && password.length < 12
      ? '12 文字以上で入れてください。'
      : ''
  const needsInvite = isSignup && config?.signup_mode !== 'open'
  const inviteError = needsInvite && invite.trim() === '' ? '招待コードを入れてください。' : ''
  const siteKey = config?.turnstile_site_key ?? ''
  const waitingHuman = !config || (siteKey !== '' && humanToken === '')
  const hasError = Boolean(userNameError || passwordError || inviteError)

  async function submit() {
    setTouched(true)
    setFormError('')
    if (hasError || submitting || waitingHuman) return
    setSubmitting(true)
    try {
      const body = { user_name: userName.trim(), password, turnstile_token: humanToken, ...(needsInvite ? { invitation_code: invite.trim() } : {}) }
      const user = await api.post<User>(isSignup ? '/auth/signup' : '/auth/login', body)
      await mutate(() => true, undefined, { revalidate: false })
      // 戻り先は、このサイトの中のパスだけ(外へ飛ばされないように)。
      const next = search.get('next')
      router.replace(user.must_change_password ? '/account' : next && next.startsWith('/') && !next.startsWith('//') ? next : '/')
    } catch (failure) {
      setSubmitting(false)
      setHumanToken('')
      setAttempt((count) => count + 1)
      setFormError(failure instanceof ApiError && failure.status === 401 ? 'ユーザー名かパスワードが違います。' : errorText(failure))
    }
  }

  return (
    <div className="grid min-h-dvh bg-background lg:grid-cols-[1.15fr_1fr]">
      <AuthStage />

      <div className="ls-aurora flex flex-col">
        <header className="flex h-14 items-center px-4 lg:hidden">
          <Link href="/" className="inline-flex items-center gap-2 text-[14px] font-semibold">
            <LaunchsMark />
            launchs
          </Link>
        </header>

        <main className="flex flex-1 items-start justify-center px-4 pt-6 pb-12 sm:items-center sm:pt-0">
          <BlurFade className="w-full max-w-[380px]">
            <div className="mb-5">
              <h1 className="text-[26px] font-bold tracking-tight">{isSignup ? 'アカウントを登録する' : 'おかえりなさい'}</h1>
              <p className="mt-1 text-[14px] text-muted-foreground">
                {isSignup ? '招待コードをお持ちの方が登録できます。' : 'ユーザー名とパスワードでログインします。'}
              </p>
            </div>

          <div className="relative rounded-card border border-line bg-surface p-6 shadow-float">
            <form
              className="space-y-3.5"
              noValidate
              onSubmit={(event) => {
                event.preventDefault()
                submit()
              }}
            >
              <Field
                label="ユーザー名"
                htmlFor="auth-user"
                hint={isSignup ? '3〜32 文字の英数字と - _ が使えます。' : undefined}
                error={touched ? userNameError : ''}
              >
                <input
                  id="auth-user"
                  value={userName}
                  autoComplete="username"
                  autoCapitalize="none"
                  spellCheck={false}
                  onChange={(event) => setUserName(event.target.value)}
                  className={cn(inputClass, touched && userNameError && 'border-danger')}
                />
              </Field>

              <Field
                label="パスワード"
                htmlFor="auth-password"
                hint={isSignup ? '12 文字以上で入れてください。' : undefined}
                error={touched ? passwordError : ''}
              >
                <input
                  id="auth-password"
                  type="password"
                  value={password}
                  autoComplete={isSignup ? 'new-password' : 'current-password'}
                  onChange={(event) => setPassword(event.target.value)}
                  className={cn(inputClass, touched && passwordError && 'border-danger')}
                />
              </Field>

              {needsInvite && (
                <Field label="招待コード" htmlFor="auth-invite" error={touched ? inviteError : ''}>
                  <input
                    id="auth-invite"
                    value={invite}
                    spellCheck={false}
                    onChange={(event) => setInvite(event.target.value)}
                    className={cn(inputClass, 'font-mono text-[13.5px]', touched && inviteError && 'border-danger')}
                  />
                </Field>
              )}

              {siteKey !== '' && <Turnstile siteKey={siteKey} attempt={attempt} onToken={setHumanToken} />}

              {formError && (
                <Callout tone="danger" className="py-2">
                  {formError}
                </Callout>
              )}

              <Button type="submit" variant="primary" size="lg" className="w-full" disabled={submitting || waitingHuman}>
                {submitting && <LoaderCircle className="size-4 ls-spin" aria-hidden />}
                {submitting ? (isSignup ? '登録しています...' : 'ログインしています...') : isSignup ? '登録する' : 'ログインする'}
              </Button>
            </form>
            <BorderBeam size={90} duration={8} colorFrom="var(--kind-route)" colorTo="var(--kind-service)" />
          </div>

            <p className="mt-5 text-center text-[13.5px] text-muted-foreground">
              {isSignup ? '登録済みの方は' : '招待コードをお持ちの方は'}{' '}
              <Link href={isSignup ? '/login' : '/signup'} className="font-medium text-accent underline-offset-4 hover:underline">
                {isSignup ? 'ログイン' : '登録'}
              </Link>
            </p>
          </BlurFade>
        </main>
      </div>
    </div>
  )
}
