/**
 * SearchForm — campo de busca do cabeçalho e do menu móvel.
 *
 * Props
 * - onSubmitted?: () => void — chamado depois de navegar (ex.: fechar o menu).
 * - className?: string
 *
 * `<form role="search">` com `GET /busca?q=`; Enter envia e a SPA navega sem
 * recarregar. Em `/busca` o campo mostra o `q` da URL (recarregar mantém o termo).
 */
import { useId, type FormEvent } from 'react'
import { useLocation, useNavigate, useSearchParams } from 'react-router'

export function SearchForm({
  onSubmitted,
  className,
}: {
  onSubmitted?: () => void
  className?: string
}) {
  const id = useId()
  const navigate = useNavigate()
  const { pathname } = useLocation()
  const [params] = useSearchParams()
  const current = pathname === '/busca' ? (params.get('q') ?? '') : ''

  function onSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const q = String(new FormData(event.currentTarget).get('q') ?? '').trim()
    navigate(`/busca?${new URLSearchParams({ q })}`)
    onSubmitted?.()
  }

  return (
    <form role="search" action="/busca" method="get" onSubmit={onSubmit} className={className}>
      <label htmlFor={id} className="sr-only">
        Buscar no site
      </label>
      <input
        // A new URL term resets the uncontrolled field.
        key={current}
        id={id}
        type="search"
        name="q"
        defaultValue={current}
        placeholder="Buscar"
        className="type-ui block min-h-11 w-full border-0 border-b-2 border-foreground bg-card px-3 text-foreground placeholder:text-muted-foreground focus:border-primary focus:outline-none"
      />
    </form>
  )
}
