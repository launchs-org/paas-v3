import { LoaderCircle } from 'lucide-react'
import { Link } from '@/lib/router'
import { useRouter } from '@/lib/router'
import { useState } from 'react'
import { LaunchsMark } from '@/components/launchs/app-shell'
import { Field } from '@/components/launchs/controls'
import { NoticeDialog } from '@/components/launchs/dialog'
import { Callout, FieldError, inputClass } from '@/components/launchs/ui'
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
  const [failures, setFailures] = useState(0)
  const [done, setDone] = useState(false)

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
  const inviteError = isSignup && invite.trim().length < 6 ? '招待コードを入れてください。' : ''
  const hasError = Boolean(userNameError || passwordError || inviteError)

  async function submit() {
    setTouched(true)
    setFormError('')
    if (hasError || submitting) return
    setSubmitting(true)
    await new Promise((resolve) => setTimeout(resolve, 600))

    if (!isSignup) {
      // モック: 短すぎるパスワードは違うものとして扱う
      if (password.length < 8) {
        setSubmitting(false)
        setFailures((n) => n + 1)
        setFormError('ユーザー名かパスワードが違います。')
        return
      }
      router.push('/')
      return
    }

    setSubmitting(false)
    if (invite.trim().toUpperCase().startsWith('EXPIRED')) {
      setFormError('この招待コードは期限が切れています。新しいものをお願いします。')
      return
    }
    setDone(true)
  }

  return (
    <div className="flex min-h-dvh flex-col bg-background">
      <header className="flex h-12 items-center px-4 lg:px-6">
        <Link href="/" className="inline-flex items-center gap-2 text-[14px] font-semibold tracking-tight">
          <LaunchsMark />
          launchs
        </Link>
      </header>

      <main className="flex flex-1 items-start justify-center px-4 pt-6 pb-12 sm:items-center sm:pt-0">
        <div className="w-full max-w-[380px]">
          <div className="mb-5 text-center">
            <h1 className="text-[20px] font-semibold tracking-tight">{isSignup ? 'アカウントを登録する' : 'おかえりなさい'}</h1>
            <p className="mt-1 text-[13px] text-muted-foreground">
              {isSignup ? '招待コードをお持ちの方が登録できます。' : 'ユーザー名とパスワードでログインします。'}
            </p>
          </div>

          <div className="rounded-card border border-line bg-surface p-5 shadow-card">
            <form
              className="space-y-3.5"
              noValidate
              onSubmit={(e) => {
                e.preventDefault()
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
                  onChange={(e) => setUserName(e.target.value)}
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
                  onChange={(e) => setPassword(e.target.value)}
                  className={cn(inputClass, touched && passwordError && 'border-danger')}
                />
              </Field>

              {isSignup && (
                <Field label="招待コード" htmlFor="auth-invite" error={touched ? inviteError : ''}>
                  <input
                    id="auth-invite"
                    value={invite}
                    spellCheck={false}
                    onChange={(e) => setInvite(e.target.value)}
                    className={cn(inputClass, 'font-mono text-[12.5px]', touched && inviteError && 'border-danger')}
                  />
                </Field>
              )}

              {formError && (
                <Callout tone="danger" className="py-2">
                  {formError}
                  {failures >= 3 && ' 何度も間違えているため、しばらく待ってからお試しください。'}
                </Callout>
              )}

              <Button type="submit" variant="primary" size="lg" className="w-full" disabled={submitting}>
                {submitting && <LoaderCircle className="size-4 ls-spin" aria-hidden />}
                {submitting ? (isSignup ? '登録しています...' : 'ログインしています...') : isSignup ? '登録する' : 'ログインする'}
              </Button>
            </form>
          </div>

          <p className="mt-4 text-center text-[12.5px] text-muted-foreground">
            {isSignup ? (
              <>
                登録済みの方は{' '}
                <Link href="/login" className="font-medium text-accent underline-offset-4 hover:underline">
                  ログイン
                </Link>
              </>
            ) : (
              <>
                はじめての方は{' '}
                <Link href="/signup" className="font-medium text-accent underline-offset-4 hover:underline">
                  登録
                </Link>
                <span className="mx-1.5 text-faint" aria-hidden>
                  ·
                </span>
                招待コードをお持ちの方は{' '}
                <Link href="/signup" className="font-medium text-accent underline-offset-4 hover:underline">
                  登録
                </Link>
              </>
            )}
          </p>
          <FieldError className="text-center" />
        </div>
      </main>

      <NoticeDialog
        open={done}
        onOpenChange={(open) => {
          if (!open) router.push('/')
        }}
        title="登録できました"
        closeLabel="はじめる"
      >
        ようこそ。まずはプロジェクトを作って、アプリを動かしてみましょう。
      </NoticeDialog>
    </div>
  )
}
