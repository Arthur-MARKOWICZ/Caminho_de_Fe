/**
 * RouteFocus — move o foco para o conteúdo novo a cada troca de rota.
 *
 * Props
 * - mainId?: string — id do <main> (padrão "conteudo").
 *
 * Não renderiza nada. A cada mudança de `pathname` (não no primeiro
 * carregamento, nem em mudanças só de `?busca` ou `#âncora`), foca o `h1`
 * da página; se ele ainda não existe (dados carregando), foca o <main> e
 * passa o foco ao `h1` assim que ele aparecer, se o leitor não tiver movido
 * o foco nesse meio-tempo (até 5s).
 */
import { useEffect, useRef } from 'react'
import { useLocation } from 'react-router'

const WAIT_FOR_HEADING_MS = 5000

function focusHeading(main: HTMLElement): boolean {
  const heading = main.querySelector<HTMLElement>('h1')
  if (!heading) {
    return false
  }
  if (!heading.hasAttribute('tabindex')) {
    heading.setAttribute('tabindex', '-1')
  }
  heading.focus()
  return true
}

export function RouteFocus({ mainId = 'conteudo' }: { mainId?: string }) {
  const { pathname } = useLocation()
  const previous = useRef(pathname)

  useEffect(() => {
    if (previous.current === pathname) {
      return
    }
    previous.current = pathname
    const main = document.getElementById(mainId)
    if (!main || focusHeading(main)) {
      return
    }
    main.focus()
    const observer = new MutationObserver(() => {
      if (document.activeElement !== main) {
        observer.disconnect()
        return
      }
      if (focusHeading(main)) {
        observer.disconnect()
      }
    })
    observer.observe(main, { childList: true, subtree: true })
    const timer = window.setTimeout(() => observer.disconnect(), WAIT_FOR_HEADING_MS)
    return () => {
      observer.disconnect()
      window.clearTimeout(timer)
    }
  }, [pathname, mainId])

  return null
}
