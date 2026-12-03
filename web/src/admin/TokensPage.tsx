/**
 * TokensPage — tokens de agente (`/admin/tokens`): criar (o texto puro aparece
 * uma única vez, só em estado de componente: nunca em localStorage, URL nem
 * cache de consulta), listar, renomear e revogar. O token só escreve rascunhos
 * em /admin/content; ver docs/agentes.md.
 */
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'

import { ErrorState } from '@/components/ErrorState'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'

import {
  AdminError,
  createAgentToken,
  fetchAgentTokens,
  renameAgentToken,
  revokeAgentToken,
  type AgentToken,
} from './adminApi'

const dateTimeFormat = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short' })
const statusLabels: Record<AgentToken['status'], string> = { active: 'Ativo', expired: 'Vencido', revoked: 'Revogado' }

const field = 'type-ui block min-h-12 border-[1.5px] border-foreground bg-background px-3 py-3 text-foreground'
const button =
  'type-ui inline-flex min-h-11 items-center border-[1.5px] border-foreground px-3 font-bold text-foreground hover:bg-foreground hover:text-background disabled:opacity-40'
const quiet =
  'type-ui inline-flex min-h-11 items-center border-b-[3px] border-transparent px-1 font-bold text-foreground hover:border-foreground'

function TokenRow({ token, onError }: { token: AgentToken; onError: (message: string) => void }) {
  const queryClient = useQueryClient()
  const [editing, setEditing] = useState(false)
  const [name, setName] = useState(token.name)
  const [confirming, setConfirming] = useState(false)
  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ['admin', 'tokens'] })
    void queryClient.invalidateQueries({ queryKey: ['admin', 'audit'] })
  }
  const rename = useMutation({
    mutationFn: () => renameAgentToken(token.id, name.trim()),
    onSuccess: () => setEditing(false),
    onError: () => onError('Não foi possível renomear o token. Use de 1 a 80 caracteres.'),
    onSettled: refresh,
  })
  const revoke = useMutation({
    mutationFn: () => revokeAgentToken(token.id),
    onError: () => onError('Não foi possível revogar o token. Tente de novo.'),
    onSettled: () => {
      setConfirming(false)
      refresh()
    },
  })
  const active = token.status === 'active'
  return (
    <tr className="type-ui border-t border-border align-top">
      <th scope="row" className="py-3 pr-4 font-bold text-foreground">
        {editing ? (
          <form
            className="flex flex-wrap items-center gap-2"
            onSubmit={(event) => {
              event.preventDefault()
              rename.mutate()
            }}
          >
            <label htmlFor={`rename-${token.id}`} className="sr-only">
              Novo nome do token {token.name}
            </label>
            <input id={`rename-${token.id}`} value={name} maxLength={80} onChange={(e) => setName(e.target.value)} className={`${field} w-56`} />
            <button type="submit" className={button} disabled={rename.isPending}>
              Salvar nome
            </button>
            <button type="button" className={quiet} onClick={() => { setEditing(false); setName(token.name) }}>
              Cancelar
            </button>
          </form>
        ) : (
          token.name
        )}
        <span className="block font-mono font-normal text-muted-foreground">{token.prefix}…</span>
      </th>
      <td className="py-3 pr-4">{statusLabels[token.status]}</td>
      <td className="py-3 pr-4">{dateTimeFormat.format(new Date(token.createdAt))}</td>
      <td className="py-3 pr-4">{dateTimeFormat.format(new Date(token.expiresAt))}</td>
      <td className="py-3 pr-4">{token.lastUsedAt ? dateTimeFormat.format(new Date(token.lastUsedAt)) : 'nunca'}</td>
      <td className="py-1">
        <div className="flex flex-wrap items-center gap-x-4">
          {!editing ? (
            <button type="button" className={quiet} aria-label={`Renomear ${token.name}`} onClick={() => setEditing(true)}>
              Renomear
            </button>
          ) : null}
          {active && !confirming ? (
            <button type="button" className={quiet} aria-label={`Revogar ${token.name}`} onClick={() => setConfirming(true)}>
              Revogar
            </button>
          ) : null}
          {confirming ? (
            <>
              <button type="button" className={button} disabled={revoke.isPending} aria-label={`Confirmar revogação de ${token.name}`} onClick={() => revoke.mutate()}>
                Confirmar revogação
              </button>
              <button type="button" className={quiet} onClick={() => setConfirming(false)}>
                Cancelar
              </button>
            </>
          ) : null}
        </div>
      </td>
    </tr>
  )
}

export default function TokensPage() {
  useDocumentTitle('Tokens', 'Administração')
  const queryClient = useQueryClient()
  const [name, setName] = useState('')
  const [days, setDays] = useState('90')
  const [error, setError] = useState<string | null>(null)
  // O texto puro vive só aqui: some ao fechar o aviso ou sair da tela.
  const [created, setCreated] = useState<{ name: string; token: string } | null>(null)
  const [copied, setCopied] = useState(false)

  const tokens = useQuery({ queryKey: ['admin', 'tokens'], queryFn: fetchAgentTokens })

  const create = useMutation({
    mutationFn: () => createAgentToken(name.trim(), Number(days)),
    onMutate: () => setError(null),
    onSuccess: (result) => {
      setCreated({ name: result.item.name, token: result.token })
      setCopied(false)
      setName('')
    },
    onError: (e) =>
      setError(
        e instanceof AdminError && e.code === 'invalid_token'
          ? 'Informe um nome de 1 a 80 caracteres e uma validade de 1 a 365 dias.'
          : 'Não foi possível criar o token. Tente de novo.',
      ),
    onSettled: () => {
      void queryClient.invalidateQueries({ queryKey: ['admin', 'tokens'] })
      void queryClient.invalidateQueries({ queryKey: ['admin', 'audit'] })
    },
  })

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    create.mutate()
  }

  async function copy(text: string) {
    try {
      await navigator.clipboard.writeText(text)
      setCopied(true)
    } catch {
      setCopied(false)
    }
  }

  const data = tokens.data

  return (
    <section className="space-y-8">
      <h1 className="type-headline text-foreground">Tokens</h1>
      <p className="type-ui max-w-[640px] text-muted-foreground">
        Um token deixa um agente de IA ler o conteúdo e escrever rascunhos em seu nome. Ele não publica, não despublica
        e não acessa contas, reportes, indicadores nem tokens. Cada escrita fica na auditoria com o canal do token.
      </p>

      {created ? (
        <div role="status" className="space-y-3 border-l-4 border-primary pl-4">
          <p className="type-ui font-bold text-foreground">Token “{created.name}” criado.</p>
          <p className="type-ui text-foreground">Copie agora: ele não será mostrado de novo.</p>
          <p>
            <code className="type-ui block break-all bg-muted px-3 py-3 font-mono" data-testid="new-token">
              {created.token}
            </code>
          </p>
          <div className="flex flex-wrap items-center gap-4">
            <button type="button" className={button} onClick={() => void copy(created.token)}>
              Copiar token
            </button>
            {copied ? <span className="type-ui text-muted-foreground">Copiado.</span> : null}
            <button type="button" className={quiet} onClick={() => { setCreated(null); create.reset() }}>
              Fechar aviso
            </button>
          </div>
        </div>
      ) : null}

      <form onSubmit={onSubmit} className="flex flex-wrap items-end gap-4" aria-label="Criar token">
        <div className="space-y-2">
          <label htmlFor="token-name" className="type-label block text-foreground">
            Nome do token
          </label>
          <input
            id="token-name"
            value={name}
            maxLength={80}
            autoComplete="off"
            placeholder="Claude no notebook"
            onChange={(e) => setName(e.target.value)}
            className={`${field} w-72 max-w-full`}
          />
        </div>
        <div className="space-y-2">
          <label htmlFor="token-days" className="type-label block text-foreground">
            Validade (dias, até 365)
          </label>
          <input
            id="token-days"
            type="number"
            min={1}
            max={365}
            value={days}
            onChange={(e) => setDays(e.target.value)}
            className={`${field} w-32`}
          />
        </div>
        <button type="submit" className={button} disabled={create.isPending}>
          Criar token
        </button>
      </form>

      {error ? (
        <p role="alert" className="type-ui border-l-4 border-rule pl-4 text-foreground">
          {error}
        </p>
      ) : null}

      {tokens.isPending ? (
        <Skeleton label="Carregando tokens…" variant="list" />
      ) : tokens.isError || !data ? (
        <ErrorState error={tokens.error} onRetry={() => void tokens.refetch()} />
      ) : data.length === 0 ? (
        <p className="type-body text-body">Você ainda não criou tokens.</p>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full border-t-2 border-rule text-left">
            <caption className="sr-only">Seus tokens de agente</caption>
            <thead>
              <tr className="type-label text-foreground">
                <th scope="col" className="py-3 pr-4">Nome</th>
                <th scope="col" className="py-3 pr-4">Estado</th>
                <th scope="col" className="py-3 pr-4">Criado em</th>
                <th scope="col" className="py-3 pr-4">Vence em</th>
                <th scope="col" className="py-3 pr-4">Último uso (aproximado)</th>
                <th scope="col" className="py-3">Ações</th>
              </tr>
            </thead>
            <tbody>
              {data.map((token) => (
                <TokenRow key={token.id} token={token} onError={setError} />
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
