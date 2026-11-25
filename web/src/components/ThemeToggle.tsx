/**
 * ThemeToggle — alternador de tema "◑" (claro ⇄ escuro Azul-Noite).
 *
 * Props
 * - showLabel?: boolean — mostra o texto da ação ("Mudar para o tema
 *   escuro") ao lado do glifo (usado no menu do celular). Sem ele, só o
 *   glifo, e o texto vira o nome acessível.
 * - className?: string
 *
 * Alterna a classe `.dark` no <html> e guarda a escolha em localStorage
 * (lib/theme.ts). Sem escolha guardada, segue `prefers-color-scheme`.
 * Todos os alternadores na tela ficam em sincronia.
 */
import { useSyncExternalStore } from 'react'

import { currentTheme, setTheme, subscribeTheme } from '@/lib/theme'
import { cn } from '@/lib/utils'

export function ThemeToggle({
  showLabel = false,
  className,
}: {
  showLabel?: boolean
  className?: string
}) {
  const theme = useSyncExternalStore(subscribeTheme, currentTheme, () => 'light' as const)
  const next = theme === 'dark' ? 'light' : 'dark'
  const action = next === 'dark' ? 'Mudar para o tema escuro' : 'Mudar para o tema claro'

  return (
    <button
      type="button"
      onClick={() => setTheme(next)}
      aria-label={showLabel ? undefined : action}
      title={showLabel ? undefined : action}
      className={cn(
        'inline-flex min-h-11 min-w-11 items-center gap-3 text-foreground hover:text-muted-foreground',
        showLabel ? 'justify-start' : 'justify-center',
        className,
      )}
    >
      <span aria-hidden="true" className="text-xl leading-none">
        ◑
      </span>
      {showLabel ? <span>{action}</span> : null}
    </button>
  )
}
