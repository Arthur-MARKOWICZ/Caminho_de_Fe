/**
 * ReportProblem — "Reportar um problema" num conteúdo publicado.
 *
 * Props
 * - kind: ReportKind — lesson | library | glossary | timeline | quiz.
 * - id: string — identificador do conteúdo.
 * - label?: string — nome do conteúdo para leitores de tela (padrão: nenhum).
 * - className?: string
 *
 * Botão discreto que abre um `<dialog>` modal (foco preso, Esc fecha e o
 * foco volta ao botão). Em falha o diálogo continua aberto com o texto
 * digitado e uma mensagem; em sucesso fecha e avisa "Reporte enviado".
 */
import { useMutation } from '@tanstack/react-query'
import { useId, useRef, useState, type FormEvent } from 'react'

import { primaryButton, secondaryButton } from '@/components/quiz/buttons'
import { HttpError, submitReport, type ReportKind, type ReportSubmission } from '@/lib/api'
import { errorMessage } from '@/lib/errors'
import { cn } from '@/lib/utils'

const problems: { value: ReportSubmission['problem']; label: string }[] = [
  { value: 'doctrinal', label: 'Erro doutrinário' },
  { value: 'historical', label: 'Erro histórico' },
  { value: 'typo', label: 'Erro de digitação' },
  { value: 'other', label: 'Outro problema' },
]

const field =
  'type-ui block w-full border-0 border-b-2 border-foreground bg-card px-3 py-3 text-foreground placeholder:text-muted-foreground focus:border-primary focus:outline-none'

function reportError(error: unknown): string {
  if (error instanceof HttpError && error.status === 400) {
    return 'Confira o texto (até 2000 caracteres) e o e-mail e tente de novo.'
  }
  if (error instanceof HttpError && error.status === 404) {
    return 'Este conteúdo não foi encontrado para reporte.'
  }
  return errorMessage(error)
}

export function ReportProblem({
  kind,
  id,
  label,
  className,
}: {
  kind: ReportKind
  id: string
  label?: string
  className?: string
}) {
  const dialogRef = useRef<HTMLDialogElement>(null)
  const uid = useId()
  const [problem, setProblem] = useState<ReportSubmission['problem']>('typo')
  const [body, setBody] = useState('')
  const [email, setEmail] = useState('')
  const [sent, setSent] = useState(false)

  const send = useMutation({
    mutationFn: () =>
      submitReport({ kind, id, problem, body: body.trim(), email: email.trim() || undefined }),
    onSuccess: () => {
      setBody('')
      setEmail('')
      setSent(true)
      dialogRef.current?.close()
    },
  })

  function open() {
    send.reset()
    setSent(false)
    dialogRef.current?.showModal()
  }

  function submit(event: FormEvent) {
    event.preventDefault()
    send.mutate()
  }

  return (
    <div className={className}>
      <button
        type="button"
        onClick={open}
        className="type-ui inline-flex min-h-11 items-center text-muted-foreground hover:text-foreground hover:underline"
      >
        Reportar um problema
        {label ? <span className="sr-only"> em {label}</span> : null}
      </button>
      <p role="status" className="type-ui text-muted-foreground empty:hidden">
        {sent ? 'Reporte enviado. Obrigado!' : ''}
      </p>
      <dialog
        ref={dialogRef}
        aria-labelledby={`${uid}-titulo`}
        className={cn(
          'm-auto w-[min(32rem,calc(100%-2rem))] border-2 border-foreground bg-background p-6 text-foreground backdrop:bg-foreground/40',
        )}
      >
        <form onSubmit={submit} className="space-y-5">
          <h2 id={`${uid}-titulo`} className="type-title text-foreground">
            Reportar um problema
          </h2>
          <label className="block space-y-2">
            <span className="type-label block text-muted-foreground">Tipo do problema</span>
            <select
              value={problem}
              onChange={(event) => setProblem(event.target.value as ReportSubmission['problem'])}
              className={field}
            >
              {problems.map((item) => (
                <option key={item.value} value={item.value}>
                  {item.label}
                </option>
              ))}
            </select>
          </label>
          <label className="block space-y-2">
            <span className="type-label block text-muted-foreground">O que está errado?</span>
            <textarea
              required
              maxLength={2000}
              rows={5}
              value={body}
              onChange={(event) => setBody(event.target.value)}
              className={field}
            />
          </label>
          <label className="block space-y-2">
            <span className="type-label block text-muted-foreground">
              E-mail para retorno (opcional)
            </span>
            <input
              type="email"
              maxLength={254}
              autoComplete="email"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              className={field}
            />
          </label>
          <p className="type-ui text-muted-foreground">
            Usamos o que você escrever só para revisar o conteúdo. O e-mail é opcional, só o autor
            o vê e serve apenas para responder. Se você estiver conectado, o reporte fica ligado à
            sua conta.
          </p>
          {send.isError ? (
            <p role="alert" className="type-body text-foreground">
              <span aria-hidden="true">✕ </span>
              {reportError(send.error)}
            </p>
          ) : null}
          <div className="flex flex-col gap-3 sm:flex-row">
            <button type="submit" disabled={send.isPending} className={primaryButton}>
              {send.isPending ? 'Enviando…' : 'Enviar reporte'}
            </button>
            <button
              type="button"
              className={secondaryButton}
              onClick={() => dialogRef.current?.close()}
            >
              Cancelar
            </button>
          </div>
        </form>
      </dialog>
    </div>
  )
}
