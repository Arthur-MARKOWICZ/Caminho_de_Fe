/**
 * NotFound — página 404 (DESIGN.md › Estados globais). Sem props.
 * Numeral "404", "Esta página não existe." e "Voltar ao início →".
 */
import { Link } from 'react-router'

import { useDocumentTitle } from '@/hooks/useDocumentTitle'

export function NotFound() {
  useDocumentTitle('Página não encontrada')
  return (
    <section className="space-y-6 border-t-2 border-rule pt-6">
      <p aria-hidden="true" className="type-numeral text-foreground">
        404
      </p>
      <h1 className="type-title text-foreground">Esta página não existe.</h1>
      <p>
        <Link
          to="/"
          className="type-ui inline-flex min-h-11 items-center font-bold text-primary hover:underline"
        >
          Voltar ao início →
        </Link>
      </p>
    </section>
  )
}
