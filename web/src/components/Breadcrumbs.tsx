/**
 * Breadcrumbs — migalhas "Início / Trilha / Módulo / Lição 03".
 *
 * Props
 * - items: Crumb[] — `{ label, href }` em ordem, normalmente vindos de
 *   `breadcrumbsFor(catalog, path)` (lib/catalog.ts). O último é a página
 *   atual: vira texto com `aria-current="page"` (o href dele é ignorado).
 * - className?: string
 *
 * Renderiza `<nav aria-label="Você está em">` com `<ol>`; separadores "/"
 * são decorativos (aria-hidden). Não renderiza nada sem itens.
 */
import { Link } from 'react-router'

import type { Crumb } from '@/lib/catalog'
import { cn } from '@/lib/utils'

export function Breadcrumbs({
  items,
  className,
}: {
  items: Crumb[]
  className?: string
}) {
  if (items.length === 0) {
    return null
  }
  const lastIndex = items.length - 1
  return (
    <nav aria-label="Você está em" className={cn('type-ui', className)}>
      <ol className="flex flex-wrap items-center gap-x-2 text-muted-foreground">
        {items.map((item, index) => (
          <li key={`${item.href}-${index}`} className="flex items-center gap-x-2">
            {index > 0 ? <span aria-hidden="true">/</span> : null}
            {index === lastIndex ? (
              <span aria-current="page" className="font-bold text-foreground">
                {item.label}
              </span>
            ) : (
              <Link
                to={item.href}
                className="inline-flex min-h-11 items-center hover:text-foreground hover:underline"
              >
                {item.label}
              </Link>
            )}
          </li>
        ))}
      </ol>
    </nav>
  )
}
