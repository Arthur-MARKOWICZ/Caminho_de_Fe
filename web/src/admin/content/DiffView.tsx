/**
 * DiffView — diferença entre duas versões de um documento, linha a linha.
 * Linhas iguais longe de qualquer mudança ficam recolhidas. A marca (+ / −)
 * acompanha a cor, que nunca é o único sinal.
 *
 * Props
 * - lines: { op: 'same' | 'added' | 'removed'; text: string }[]
 * - changed?: boolean — false mostra "Sem diferenças".
 * - label: string — nome acessível da região.
 */
import type { ContentComparison } from '../adminApi'

type Line = ContentComparison['lines'][number]

const CONTEXT = 2

type Row = { kind: 'line'; line: Line; key: number } | { kind: 'gap'; count: number; key: number }

function fold(lines: Line[]): Row[] {
  const near = new Array<boolean>(lines.length).fill(false)
  lines.forEach((line, i) => {
    if (line.op !== 'same') {
      for (let j = Math.max(0, i - CONTEXT); j <= Math.min(lines.length - 1, i + CONTEXT); j++) {
        near[j] = true
      }
    }
  })
  const rows: Row[] = []
  let gap = 0
  lines.forEach((line, i) => {
    if (near[i]) {
      if (gap > 0) {
        rows.push({ kind: 'gap', count: gap, key: -i })
        gap = 0
      }
      rows.push({ kind: 'line', line, key: i })
    } else {
      gap++
    }
  })
  if (gap > 0) {
    rows.push({ kind: 'gap', count: gap, key: -lines.length })
  }
  return rows
}

export function DiffView({ lines, changed = true, label }: { lines: Line[]; changed?: boolean; label: string }) {
  if (!changed) {
    return <p className="type-body text-body">Sem diferenças entre as duas versões.</p>
  }
  return (
    <div role="region" aria-label={label} className="overflow-x-auto border-[1.5px] border-border">
      <ul className="font-mono text-[0.875rem] leading-relaxed">
        {fold(lines).map((row) =>
          row.kind === 'gap' ? (
            <li key={row.key} className="type-ui border-y border-border bg-muted px-3 py-1 text-muted-foreground">
              {row.count} {row.count === 1 ? 'linha igual' : 'linhas iguais'} omitidas
            </li>
          ) : (
            <li
              key={row.key}
              data-op={row.line.op}
              className={
                row.line.op === 'added'
                  ? 'grid grid-cols-[2rem_1fr] border-l-4 border-correct bg-correct/10'
                  : row.line.op === 'removed'
                    ? 'grid grid-cols-[2rem_1fr] border-l-4 border-foreground bg-muted'
                    : 'grid grid-cols-[2rem_1fr] border-l-4 border-transparent'
              }
            >
              <span aria-hidden="true" className="select-none px-2 text-muted-foreground">
                {row.line.op === 'added' ? '+' : row.line.op === 'removed' ? '−' : ' '}
              </span>
              {row.line.op === 'added' ? (
                <ins className="whitespace-pre-wrap break-words no-underline">
                  <span className="sr-only">Adicionada: </span>
                  {row.line.text || ' '}
                </ins>
              ) : row.line.op === 'removed' ? (
                <del className="whitespace-pre-wrap break-words">
                  <span className="sr-only">Removida: </span>
                  {row.line.text || ' '}
                </del>
              ) : (
                <span className="whitespace-pre-wrap break-words">{row.line.text || ' '}</span>
              )}
            </li>
          ),
        )}
      </ul>
    </div>
  )
}
