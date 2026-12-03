/**
 * AdminArea — a área administrativa (`/admin/*`), carregada sob demanda.
 *
 * Sem props. Guarda pelo `role` de GET /auth/me: visitante vai ao login,
 * aprendiz vê "Acesso negado", admin vê o layout com navegação lateral e as
 * rotas filhas. A proteção real continua no servidor (`/api/v1/admin/*`).
 */
import { Link, NavLink, Navigate, Route, Routes } from 'react-router'

import { NotFound } from '@/components/NotFound'
import { Skeleton } from '@/components/Skeleton'
import { useDocumentTitle } from '@/hooks/useDocumentTitle'
import { useSession } from '@/lib/session'

import AccountsPage from './AccountsPage'
import AuditPage from './AuditPage'
import ContentEditPage from './content/ContentEditPage'
import ContentListPage from './content/ContentListPage'
import NewContentPage from './content/NewContentPage'
import IndicatorsPage from './IndicatorsPage'
import ReportsPage from './ReportsPage'
import TokensPage from './TokensPage'

const adminNav = [
  { to: '/admin', label: 'Início', end: true },
  { to: '/admin/conteudo', label: 'Conteúdo', end: false },
  { to: '/admin/reportes', label: 'Reportes', end: false },
  { to: '/admin/indicadores', label: 'Indicadores', end: false },
  { to: '/admin/contas', label: 'Contas', end: false },
  { to: '/admin/tokens', label: 'Tokens', end: false },
  { to: '/admin/auditoria', label: 'Auditoria', end: false },
]

function AdminHome() {
  useDocumentTitle('Administração')
  return (
    <section className="space-y-4">
      <h1 className="type-title text-foreground">Administração</h1>
      <p className="type-lead text-muted-foreground">
        Gerencie conteúdo, reportes, indicadores, contas, tokens e auditoria do Caminhos da Fé.
      </p>
      <p>
        <Link
          to="/admin/conteudo"
          className="type-ui inline-flex min-h-11 items-center font-bold text-primary hover:underline"
        >
          Abrir a fila de revisão →
        </Link>
      </p>
    </section>
  )
}

function AccessDenied() {
  useDocumentTitle('Acesso negado')
  return (
    <section className="space-y-6 border-t-2 border-rule pt-6">
      <h1 className="type-title text-foreground">Acesso negado</h1>
      <p>Esta área é só para administradores.</p>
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

function AdminLayout() {
  return (
    <div className="grid gap-8 md:grid-cols-[12rem_1fr]">
      <nav aria-label="Área administrativa" className="border-t-2 border-rule md:border-t-0 md:border-r md:pr-6">
        <ul>
          {adminNav.map((item) => (
            <li key={item.to}>
              <NavLink
                to={item.to}
                end={item.end}
                className="type-ui inline-flex min-h-11 items-center border-b-[3px] border-transparent text-muted-foreground hover:text-foreground aria-[current=page]:border-primary aria-[current=page]:text-foreground"
              >
                {item.label}
              </NavLink>
            </li>
          ))}
        </ul>
      </nav>
      <div className="min-w-0">
        <Routes>
          <Route index element={<AdminHome />} />
          <Route path="conteudo" element={<ContentListPage />} />
          <Route path="conteudo/novo" element={<NewContentPage />} />
          <Route path="conteudo/editar" element={<ContentEditPage />} />
          <Route path="reportes" element={<ReportsPage />} />
          <Route path="indicadores" element={<IndicatorsPage />} />
          <Route path="contas" element={<AccountsPage />} />
          <Route path="tokens" element={<TokensPage />} />
          <Route path="auditoria" element={<AuditPage />} />
          <Route path="*" element={<NotFound />} />
        </Routes>
      </div>
    </div>
  )
}

export default function AdminArea() {
  const session = useSession()
  if (session.status === 'loading') {
    return <Skeleton label="Carregando…" />
  }
  if (session.status === 'anonymous') {
    return <Navigate to="/entrar" replace />
  }
  if (session.account.role !== 'admin') {
    return <AccessDenied />
  }
  return <AdminLayout />
}
