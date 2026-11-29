import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { Link, Navigate, useLocation } from 'react-router'

import { primaryButton } from '@/components/quiz/buttons'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { AuthError, loginLearner, registerLearner } from '@/lib/api'
import { sessionKey, useSession } from '@/lib/session'

const MIN_PASSWORD = 10

const input =
  'type-ui block min-h-12 w-full border-[1.5px] border-foreground bg-background px-3 py-3 text-foreground'

type Mode = 'login' | 'register'

const copy = {
  login: {
    title: 'Entrar',
    submit: 'Entrar',
    lead: 'Entre para salvar seu progresso e ganhar XP.',
    otherLead: 'Ainda não tem conta?',
    otherLabel: 'Criar conta',
    otherTo: '/criar-conta',
  },
  register: {
    title: 'Criar conta',
    submit: 'Criar conta',
    lead: 'Uma conta guarda suas lições concluídas, quizzes, favoritos e XP.',
    otherLead: 'Já tem conta?',
    otherLabel: 'Entrar',
    otherTo: '/entrar',
  },
} as const

function messageFor(mode: Mode, error: unknown): string {
  if (error instanceof AuthError) {
    if (error.status === 429) {
      return 'Muitas tentativas. Espere alguns minutos e tente de novo.'
    }
    if (mode === 'login' && error.status === 401) {
      return 'E-mail ou senha incorretos.'
    }
    if (mode === 'register' && error.status === 409) {
      return 'Já existe uma conta com este e-mail. Tente entrar.'
    }
    if (mode === 'register' && error.status === 400) {
      return `Confira o e-mail e use uma senha com pelo menos ${MIN_PASSWORD} caracteres.`
    }
  }
  return 'Não foi possível concluir agora. Tente de novo.'
}

export function AuthPage({ mode }: { mode: Mode }) {
  const text = copy[mode]
  useDocumentTitle(text.title)
  const location = useLocation()
  const queryClient = useQueryClient()
  const session = useSession()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [localError, setLocalError] = useState<string | null>(null)

  const from = (location.state as { from?: string } | null)?.from ?? '/'

  const submit = useMutation({
    mutationFn: () =>
      (mode === 'login' ? loginLearner : registerLearner)({ email: email.trim(), password }),
    onSuccess: (account) => {
      queryClient.setQueryData(sessionKey, account)
      void queryClient.invalidateQueries({ queryKey: ['progress'] })
      void queryClient.invalidateQueries({ queryKey: ['favorites'] })
    },
  })

  // Signed in (just now, or already): leave for where the visitor came from.
  if (session.status === 'authenticated') {
    return <Navigate to={from} replace />
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    if (mode === 'register' && password.length < MIN_PASSWORD) {
      setLocalError(`A senha precisa ter pelo menos ${MIN_PASSWORD} caracteres.`)
      return
    }
    setLocalError(null)
    submit.mutate()
  }

  const error = localError ?? (submit.isError ? messageFor(mode, submit.error) : null)

  return (
    <div className="max-w-[420px] space-y-8">
      <div className="space-y-3">
        <h1 className="type-headline text-foreground">{text.title}</h1>
        <p className="type-body text-body">{text.lead}</p>
      </div>
      <form onSubmit={onSubmit} className="space-y-6" noValidate>
        <div className="space-y-2">
          <label htmlFor="auth-email" className="type-label block text-foreground">
            E-mail
          </label>
          <input
            id="auth-email"
            type="email"
            name="email"
            autoComplete="email"
            required
            value={email}
            onChange={(event) => setEmail(event.target.value)}
            className={input}
          />
        </div>
        <div className="space-y-2">
          <label htmlFor="auth-password" className="type-label block text-foreground">
            Senha
          </label>
          <input
            id="auth-password"
            type="password"
            name="password"
            autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
            required
            minLength={mode === 'register' ? MIN_PASSWORD : undefined}
            aria-describedby={mode === 'register' ? 'auth-password-hint' : undefined}
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            className={input}
          />
          {mode === 'register' ? (
            <p id="auth-password-hint" className="type-ui text-muted-foreground">
              Pelo menos {MIN_PASSWORD} caracteres.
            </p>
          ) : null}
        </div>
        {error ? (
          <p role="alert" className="type-ui font-bold text-foreground">
            <span aria-hidden="true">✕ </span>
            {error}
          </p>
        ) : null}
        <button type="submit" disabled={submit.isPending} className={primaryButton}>
          <span>{text.submit}</span>
          <span aria-hidden="true">→</span>
        </button>
      </form>
      <p className="type-ui text-muted-foreground">
        {text.otherLead}{' '}
        <Link
          to={text.otherTo}
          state={location.state}
          className="inline-flex min-h-11 items-center font-bold text-primary hover:underline"
        >
          {text.otherLabel}
        </Link>
      </p>
    </div>
  )
}
