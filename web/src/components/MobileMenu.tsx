/**
 * MobileMenu — menu do celular (plano UX › 01; DESIGN.md › Navigation).
 *
 * Sem props. Renderiza o botão "☰ Menu" (visível só abaixo de 768px) com
 * `aria-expanded`, `aria-controls="menu-principal"` e rótulo
 * "Abrir menu"/"Fechar menu". Aberto, cobre a tela sobre o Fundo com os
 * destinos de `mainNav` numerados 01–06 em Title (≥48px), o atual com
 * numeral em sinal e `aria-current="page"`, e o "◑" no fim. "Para revisar"
 * mostra a contagem de `reviewLessonSet` quando houver.
 *
 * Comportamento: ao abrir, o foco vai ao primeiro destino e fica preso no
 * menu; `Esc` ou "✕" fecham e devolvem o foco ao botão; escolher um destino
 * fecha (o foco segue para a nova página, ver RouteFocus); escolher o destino
 * atual devolve o foco ao botão; o corpo não rola com o menu aberto; passar
 * para ≥768px fecha o menu (com o foco dentro dele, o foco vai ao `main`).
 */
import { useQuery } from '@tanstack/react-query'
import { useCallback, useEffect, useRef, useState, type KeyboardEvent } from 'react'
import { Link, NavLink, useLocation } from 'react-router'

import { SearchForm } from '@/components/SearchForm'
import { SessionControls } from '@/components/SessionControls'
import { ThemeToggle } from '@/components/ThemeToggle'
import { fetchProgress } from '@/lib/api'
import { reviewLessonSet } from '@/lib/catalog'
import { mainNav, reviewCountLabel } from '@/lib/navigation'
import { useSession } from '@/lib/session'
import { cn } from '@/lib/utils'

const MENU_ID = 'menu-principal'

const focusableSelector =
  'a[href], button:not([disabled]), input:not([disabled]), [tabindex]:not([tabindex="-1"])'

export function MobileMenu() {
  const [open, setOpen] = useState(false)
  const toggleRef = useRef<HTMLButtonElement>(null)
  const panelRef = useRef<HTMLDivElement>(null)
  // Choosing the page already shown does not change the route, so RouteFocus
  // does not move focus: hand it back to the toggle instead.
  const { pathname } = useLocation()

  const session = useSession()
  const progressQuery = useQuery({
    queryKey: ['progress'],
    queryFn: fetchProgress,
    enabled: open && session.status === 'authenticated',
  })
  const reviewCount = progressQuery.data
    ? reviewLessonSet(progressQuery.data).size
    : 0

  const close = useCallback((returnFocus: boolean) => {
    setOpen(false)
    if (returnFocus) {
      // Wait for the panel to unmount before focusing the toggle again.
      requestAnimationFrame(() => toggleRef.current?.focus())
    }
  }, [])

  // Focus the first destination and lock page scroll while open.
  useEffect(() => {
    if (!open) {
      return
    }
    panelRef.current
      ?.querySelector<HTMLElement>('nav a[href]')
      ?.focus()
    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = previousOverflow
    }
  }, [open])

  // Close when the viewport grows to the desktop header.
  useEffect(() => {
    if (!open) {
      return
    }
    const media = window.matchMedia?.('(min-width: 48rem)')
    if (!media) {
      return
    }
    const onChange = () => {
      if (media.matches) {
        const hadFocus = panelRef.current?.contains(document.activeElement) ?? false
        setOpen(false)
        if (hadFocus) {
          // The toggle is hidden at this width; focus the main content.
          requestAnimationFrame(() => document.getElementById('conteudo')?.focus())
        }
      }
    }
    media.addEventListener('change', onChange)
    return () => media.removeEventListener('change', onChange)
  }, [open])

  function onPanelKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (event.key === 'Escape') {
      event.preventDefault()
      close(true)
      return
    }
    if (event.key !== 'Tab' || !panelRef.current) {
      return
    }
    const focusable = Array.from(
      panelRef.current.querySelectorAll<HTMLElement>(focusableSelector),
    )
    if (focusable.length === 0) {
      return
    }
    const first = focusable[0]
    const last = focusable[focusable.length - 1]
    const active = document.activeElement
    if (event.shiftKey && (active === first || !panelRef.current.contains(active))) {
      event.preventDefault()
      last.focus()
    } else if (!event.shiftKey && (active === last || !panelRef.current.contains(active))) {
      event.preventDefault()
      first.focus()
    }
  }

  return (
    <>
      <button
        ref={toggleRef}
        type="button"
        aria-expanded={open}
        aria-controls={MENU_ID}
        aria-label={open ? 'Fechar menu' : 'Abrir menu'}
        onClick={() => (open ? close(true) : setOpen(true))}
        className="type-ui inline-flex min-h-11 items-center gap-2 px-1 font-bold text-foreground md:hidden"
      >
        <span aria-hidden="true" className="text-xl leading-none">
          ☰
        </span>
        <span aria-hidden="true">Menu</span>
      </button>

      {open ? (
        <div
          ref={panelRef}
          id={MENU_ID}
          role="dialog"
          aria-modal="true"
          aria-label="Menu principal"
          onKeyDown={onPanelKeyDown}
          className="fixed inset-0 z-50 overflow-y-auto bg-background md:hidden"
        >
          <div className="border-b-2 border-rule">
            <div className="page-grid items-center pt-5 pb-3">
              <Link
                to="/"
                onClick={() => close(pathname === '/')}
                className="col-span-8 type-title font-extrabold tracking-[-0.025em] text-foreground"
              >
                Caminhos
                <br />
                da Fé
              </Link>
              <div className="col-span-4 flex justify-end">
                <button
                  type="button"
                  aria-label="Fechar menu"
                  onClick={() => close(true)}
                  className="type-ui inline-flex min-h-11 items-center gap-2 px-1 font-bold text-foreground"
                >
                  <span aria-hidden="true" className="text-xl leading-none">
                    ✕
                  </span>
                  <span aria-hidden="true">Fechar</span>
                </button>
              </div>
            </div>
          </div>

          <div className="page-grid pt-6 pb-10">
            <SearchForm className="col-span-12 mb-6" onSubmitted={() => close(false)} />
            <nav aria-label="Principal" className="col-span-12">
              <ol className="border-t-2 border-rule">
                {mainNav.map((item, index) => {
                  const showCount = item.to === '/revisar' && reviewCount > 0
                  return (
                    <li key={item.to} className="border-b border-border">
                      <NavLink
                        to={item.to}
                        end={item.end}
                        onClick={() => close(pathname === item.to)}
                        className="group flex min-h-14 items-baseline gap-4 py-3 text-foreground"
                      >
                        {({ isActive }) => (
                          <>
                            <span
                              aria-hidden="true"
                              className={cn(
                                'type-title w-10 shrink-0 tabular-nums',
                                isActive ? 'text-primary' : 'text-muted-foreground',
                              )}
                            >
                              {String(index + 1).padStart(2, '0')}
                            </span>
                            <span className="type-title group-hover:underline">
                              {item.label}
                            </span>
                            {showCount ? (
                              <span className="type-ui ml-auto text-muted-foreground">
                                <span className="sr-only">: </span>
                                {reviewCountLabel(reviewCount)}
                              </span>
                            ) : null}
                          </>
                        )}
                      </NavLink>
                    </li>
                  )
                })}
              </ol>
              <ul className="border-b border-border">
                <SessionControls layout="menu" onNavigate={() => close(false)} />
              </ul>
              <ThemeToggle showLabel className="type-ui mt-6 min-h-12" />
            </nav>
          </div>
        </div>
      ) : null}
    </>
  )
}
