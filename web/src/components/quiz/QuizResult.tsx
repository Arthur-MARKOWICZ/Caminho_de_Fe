/**
 * QuizResult — tela de resultado do quiz (DESIGN.md › Telas 6).
 *
 * Props
 * - lessonTitle: string — rótulo "QUIZ · <TÍTULO>".
 * - quiz: Quiz — perguntas e opções (para mostrar os textos).
 * - result: QuizAttemptResult — correção devolvida pela API.
 * - lessonHref: string — "Reler a lição".
 * - next?: { title, href } — próxima lição (aprovado); sem ela, o primário
 *   vira "Voltar à trilha →" (trailHref).
 * - trailHref: string
 * - onRetry: () => void — "Refazer quiz".
 *
 * Acertos em Numeral ("2/3"), situação em Title no h1 (recebe o foco ao
 * montar, com tabIndex=-1, e a página rola ao topo), XP ganho, lista das
 * perguntas com ✓ (verde de acerto) ou ✕ (tinta) e explicação expansível,
 * e "Suas tentativas" recolhido.
 */
import { useEffect, useRef } from 'react'
import { Link } from 'react-router'

import { ReportProblem } from '@/components/ReportProblem'
import { SignInInvite } from '@/components/SignInInvite'
import type { Quiz, QuizAttemptResult } from '@/lib/api'
import { cn } from '@/lib/utils'

import { AttemptHistory } from './AttemptHistory'
import { primaryButton, secondaryButton } from './buttons'
import { optionLetter } from './optionLetter'

export function QuizResult({
  lessonTitle,
  quiz,
  result,
  lessonHref,
  next,
  trailHref,
  onRetry,
}: {
  lessonTitle: string
  quiz: Quiz
  result: QuizAttemptResult
  lessonHref: string
  next?: { title: string; href: string }
  trailHref: string
  onRetry: () => void
}) {
  const headingRef = useRef<HTMLHeadingElement>(null)

  useEffect(() => {
    const root = document.scrollingElement
    if (root) {
      root.scrollTop = 0
    }
    headingRef.current?.focus({ preventScroll: true })
  }, [])

  const resultByQuestion = new Map(
    result.results.map((res) => [res.questionId, res]),
  )

  return (
    <section className="space-y-10" aria-labelledby="resultado-quiz">
      <header className="space-y-4">
        <p className="type-label text-foreground">Quiz · {lessonTitle}</p>
        <div className="space-y-3 border-t-2 border-rule pt-6">
          <p aria-hidden="true" className="type-numeral tabular-nums text-foreground">
            {result.correct}/{result.total}
          </p>
          <h1
            id="resultado-quiz"
            ref={headingRef}
            tabIndex={-1}
            className="type-title text-foreground"
          >
            <span className="sr-only">
              Você acertou {result.correct} de {result.total}.{' '}
            </span>
            {result.passed
              ? result.saved
                ? 'Aprovado · lição concluída'
                : 'Aprovado'
              : 'Ainda não foi desta vez'}
          </h1>
          {result.saved ? (
            <p className="type-ui font-bold text-foreground">
              +{result.xpAwarded} XP
              {result.xpAwarded === 0
                ? ' — você só ganha XP quando supera sua melhor nota neste quiz.'
                : ''}
            </p>
          ) : (
            <SignInInvite className="border-t-0 pt-0">
              Entre para salvar seu progresso e ganhar XP. Esta tentativa foi corrigida, mas não
              foi salva.
            </SignInInvite>
          )}
          {result.passed ? (
            result.saved && result.correct < result.total ? (
              <p className="type-body text-body">
                Ela fica marcada para revisar até você acertar tudo.
              </p>
            ) : null
          ) : (
            <p className="type-body text-body">
              Leia as explicações e tente de novo.
              {result.lessonCompleted ? ' A lição continua concluída.' : ''}
            </p>
          )}
        </div>
        <div className="flex flex-col gap-3 pt-2 sm:flex-row sm:items-center">
          {result.passed ? (
            <>
              {next ? (
                <Link to={next.href} className={primaryButton}>
                  <span>Próxima lição: {next.title}</span>
                  <span aria-hidden="true">→</span>
                </Link>
              ) : (
                <Link to={trailHref} className={primaryButton}>
                  <span>Voltar à trilha</span>
                  <span aria-hidden="true">→</span>
                </Link>
              )}
              <button type="button" className={secondaryButton} onClick={onRetry}>
                Refazer quiz
              </button>
            </>
          ) : (
            <>
              <button type="button" className={primaryButton} onClick={onRetry}>
                <span>Refazer quiz</span>
                <span aria-hidden="true">→</span>
              </button>
              <Link to={lessonHref} className={secondaryButton}>
                Reler a lição
              </Link>
            </>
          )}
        </div>
      </header>

      <section aria-labelledby="respostas-quiz" className="space-y-4">
        <h2 id="respostas-quiz" className="type-label text-foreground">
          Suas respostas
        </h2>
        <ol className="border-t-2 border-rule">
          {quiz.questions.map((question, index) => {
            const res = resultByQuestion.get(question.id)
            if (!res) {
              return null
            }
            const optionText = (optionId: string) =>
              question.options.find((option) => option.id === optionId)?.text ??
              optionId
            const chosenIndex = question.options.findIndex(
              (option) => option.id === res.chosenOptionId,
            )
            const correctIndex = question.options.findIndex(
              (option) => option.id === res.correctOptionId,
            )
            return (
              <li
                key={question.id}
                className={cn(
                  'grid grid-cols-[30px_1fr] gap-x-3 py-4',
                  index > 0 &&
                    (res.isCorrect
                      ? 'border-t-2 border-correct'
                      : 'border-t border-border'),
                )}
              >
                <span
                  aria-hidden="true"
                  className={cn(
                    'type-ui font-extrabold',
                    res.isCorrect ? 'text-correct' : 'text-foreground',
                  )}
                >
                  {res.isCorrect ? '✓' : '✕'}
                </span>
                <div className="min-w-0 space-y-2">
                  <p className="type-ui text-base font-bold text-foreground">
                    <span className="sr-only">Pergunta {index + 1}: </span>
                    {question.prompt}
                  </p>
                  <p
                    className={cn(
                      'type-label',
                      res.isCorrect ? 'text-correct' : 'text-foreground',
                    )}
                  >
                    {res.isCorrect ? 'Correta' : 'Incorreta'}
                  </p>
                  <details>
                    <summary className="type-ui inline-flex min-h-11 cursor-pointer items-center font-bold text-foreground hover:underline">
                      Ver explicação
                    </summary>
                    <div
                      className={cn(
                        'type-body mt-2 space-y-2 border-l-4 pl-4 text-body',
                        res.isCorrect
                          ? 'border-correct'
                          : 'border-dashed border-foreground',
                      )}
                    >
                      <p>
                        Sua resposta:{' '}
                        {chosenIndex >= 0
                          ? `${optionLetter(question, res.chosenOptionId, chosenIndex)} · `
                          : ''}
                        {optionText(res.chosenOptionId)}
                      </p>
                      {!res.isCorrect ? (
                        <p>
                          Resposta correta:{' '}
                          {correctIndex >= 0
                            ? `${optionLetter(question, res.correctOptionId, correctIndex)} · `
                            : ''}
                          {optionText(res.correctOptionId)}
                        </p>
                      ) : null}
                      <p>{res.explanation}</p>
                    </div>
                  </details>
                </div>
              </li>
            )
          })}
        </ol>
      </section>

      <ReportProblem kind="quiz" id={quiz.id} label="este quiz" />

      {result.saved ? (
        <details className="border-t-2 border-rule pt-4">
          <summary className="type-section inline-flex min-h-11 cursor-pointer items-center text-foreground">
            Suas tentativas
          </summary>
          <div className="mt-4">
            <AttemptHistory quizId={quiz.id} />
          </div>
        </details>
      ) : null}
    </section>
  )
}
