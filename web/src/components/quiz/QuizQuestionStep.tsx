/**
 * QuizQuestionStep — uma pergunta do quiz por tela (DESIGN.md › Quiz).
 *
 * Props
 * - lessonTitle: string — vai no cabeçalho "QUIZ · <TÍTULO>" (o h1).
 * - question: QuizQuestion — pergunta atual (sem gabarito).
 * - index: number — posição 0-based; total: number — total de perguntas.
 * - passText: string — regra de aprovação ("Acerte pelo menos 2 de 3…").
 * - answer?: string — id da opção marcada.
 * - onAnswer(optionId) — marca uma opção.
 * - onPrevious?: () => void — mostra "← Anterior" (ausente na primeira).
 * - onNext: () => void — "Próxima →", ou o envio na última pergunta.
 * - submitting?: boolean; submitError?: boolean — estado do envio.
 * - focusOnMount?: boolean — foca a pergunta ao montar (troca de pergunta).
 *
 * A pergunta é um fieldset/legend com radios nativos (setas e Enter
 * funcionam). Cada opção é uma linha inteira clicável com fio fino, a letra
 * (A, B, C ou V, F) numa coluna de 30px; a marcada ganha fio de 2px e a
 * letra preenchida em tinta. "Próxima" fica desabilitado sem resposta.
 */
import { useEffect, useRef } from 'react'

import { SegmentedProgress } from '@/components/SegmentedProgress'
import type { Quiz } from '@/lib/api'
import { cn } from '@/lib/utils'

import { primaryButton, secondaryButton } from './buttons'
import { optionLetter } from './optionLetter'

type QuizQuestion = Quiz['questions'][number]

export function QuizQuestionStep({
  lessonTitle,
  question,
  index,
  total,
  passText,
  answer,
  onAnswer,
  onPrevious,
  onNext,
  submitting = false,
  submitError = false,
  focusOnMount = false,
}: {
  lessonTitle: string
  question: QuizQuestion
  index: number
  total: number
  passText: string
  answer?: string
  onAnswer: (optionId: string) => void
  onPrevious?: () => void
  onNext: () => void
  submitting?: boolean
  submitError?: boolean
  focusOnMount?: boolean
}) {
  const promptRef = useRef<HTMLHeadingElement>(null)
  const isLast = index === total - 1
  const promptId = `pergunta-${question.id}`

  useEffect(() => {
    if (focusOnMount) {
      promptRef.current?.focus()
    }
    // Só ao montar: cada pergunta é montada de novo (key).
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  return (
    <form
      className="space-y-8"
      onSubmit={(event) => {
        event.preventDefault()
        if (answer && !submitting) {
          onNext()
        }
      }}
    >
      <header className="space-y-3">
        <div className="flex items-baseline justify-between gap-4">
          <h1 className="type-label text-foreground">
            Quiz · {lessonTitle}
          </h1>
          <p className="type-label shrink-0 tabular-nums text-foreground">
            <span className="sr-only">Pergunta </span>
            {index + 1} / {total}
          </p>
        </div>
        <SegmentedProgress
          size="quiz"
          total={total}
          completed={index}
          current={index}
          label="Progresso do quiz"
        />
        <p className="type-ui text-muted-foreground">{passText}</p>
      </header>

      <fieldset className="min-w-0">
        <legend className="mb-6 w-full">
          <h2
            id={promptId}
            ref={promptRef}
            tabIndex={-1}
            className="type-title text-foreground"
          >
            {question.prompt}
          </h2>
        </legend>
        <div className="border-b border-border">
          {question.options.map((option, optionIndex) => {
            const selected = answer === option.id
            const textId = `${promptId}-${option.id}`
            return (
              <label
                key={option.id}
                className={cn(
                  'grid min-h-12 cursor-pointer grid-cols-[30px_1fr] items-start gap-x-3 py-[14px] has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-ring',
                  selected
                    ? 'border-t-2 border-foreground'
                    : 'border-t border-border hover:bg-muted/40',
                )}
              >
                <input
                  type="radio"
                  name={question.id}
                  value={option.id}
                  checked={selected}
                  aria-labelledby={textId}
                  onChange={() => onAnswer(option.id)}
                  className="sr-only"
                />
                <span
                  aria-hidden="true"
                  className={cn(
                    'type-ui inline-flex h-6 w-6 items-center justify-center font-extrabold',
                    selected
                      ? 'bg-foreground text-background'
                      : 'text-foreground',
                  )}
                >
                  {optionLetter(question, option.id, optionIndex)}
                </span>
                <span
                  id={textId}
                  className={cn(
                    'type-ui text-base text-foreground',
                    selected && 'font-bold',
                  )}
                >
                  {option.text}
                </span>
              </label>
            )
          })}
        </div>
      </fieldset>

      <div className="flex flex-col-reverse gap-3 sm:flex-row sm:items-center sm:justify-between">
        {onPrevious ? (
          <button type="button" className={secondaryButton} onClick={onPrevious}>
            <span aria-hidden="true">←</span> Anterior
          </button>
        ) : (
          <span className="hidden sm:block" />
        )}
        <button
          type="submit"
          className={primaryButton}
          disabled={!answer || submitting}
        >
          <span>{isLast ? 'Enviar respostas' : 'Próxima'}</span>
          <span aria-hidden="true">→</span>
        </button>
      </div>
      {submitError ? (
        <p role="alert" className="type-ui text-foreground">
          <span aria-hidden="true">✕ </span>
          Não foi possível enviar as respostas. Tente de novo.
        </p>
      ) : null}
    </form>
  )
}
