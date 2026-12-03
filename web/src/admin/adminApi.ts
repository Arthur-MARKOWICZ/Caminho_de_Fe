// Chamadas da área administrativa (`/api/v1/admin/*`). Moram no chunk admin:
// nada daqui entra no bundle do aprendiz.
import type { components } from '@/api/schema'
import {
  apiFetch,
  HttpError,
  type AdminAccount,
  type AdminAccountPage,
  type AuditPage,
} from '@/lib/api'

export type ContentError = components['schemas']['ContentError']
export type ContentIssue = components['schemas']['ContentIssue']
export type ContentItem = components['schemas']['ContentItem']
export type ContentItemSummary = components['schemas']['ContentItemSummary']
export type ContentItemType = components['schemas']['ContentItemType']
export type ContentState = components['schemas']['ContentState']
export type ContentVersion = components['schemas']['ContentVersion']
export type ContentComparison = components['schemas']['ContentComparison']
export type ContentWarning = components['schemas']['ContentWarning']
export type PublishResult = components['schemas']['PublishResult']
export type SaveContentResult = components['schemas']['SaveContentResult']
export type AdminReport = components['schemas']['AdminReport']
export type AdminReportPage = components['schemas']['AdminReportPage']
export type ReportState = components['schemas']['ReportState']
export type MetricsActiveDay = components['schemas']['MetricsActiveDay']
export type MetricsTrail = components['schemas']['MetricsTrail']
export type MetricsQuestion = components['schemas']['MetricsQuestion']
export type MaskedCount = components['schemas']['MaskedCount']
export type AgentToken = components['schemas']['AgentToken']
export type AgentTokenCreated = components['schemas']['AgentTokenCreated']

// AdminError carrega o código estável da API (`last_admin`, `self_action`, …)
// e, nas rotas de conteúdo, o corpo do erro (`details`: issues, versões do 409).
export class AdminError extends HttpError {
  readonly code: string
  readonly details: ContentError | null

  constructor(status: number, code: string, details: ContentError | null = null) {
    super(status, `admin request failed: ${status} ${code}`)
    this.name = 'AdminError'
    this.code = code
    this.details = details
  }
}

async function adminRequest(path: string, init?: RequestInit): Promise<Response> {
  const response = await apiFetch(`/api/v1/admin${path}`, init)
  if (!response.ok) {
    let details: ContentError | null = null
    try {
      details = (await response.clone().json()) as ContentError
    } catch {
      details = null
    }
    throw new AdminError(response.status, typeof details?.error === 'string' ? details.error : '', details)
  }
  return response
}

function query(params: Record<string, string | number | undefined>): string {
  const search = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') {
      search.set(key, String(value))
    }
  }
  const text = search.toString()
  return text ? `?${text}` : ''
}

export async function fetchAdminAccounts(params: {
  q?: string
  page?: number
  pageSize?: number
}): Promise<AdminAccountPage> {
  return (await (await adminRequest(`/accounts${query(params)}`)).json()) as AdminAccountPage
}

export type AccountAction = 'promote' | 'demote' | 'revoke-sessions' | 'delete'

export async function runAccountAction(id: string, action: AccountAction): Promise<AdminAccount | null> {
  const path = `/accounts/${encodeURIComponent(id)}`
  if (action === 'delete') {
    await adminRequest(path, { method: 'DELETE' })
    return null
  }
  const response = await adminRequest(`${path}/${action}`, { method: 'POST' })
  return action === 'revoke-sessions' ? null : ((await response.json()) as AdminAccount)
}

export async function fetchAdminAudit(params: {
  action?: string
  accountId?: string
  page?: number
  pageSize?: number
}): Promise<AuditPage> {
  return (await (await adminRequest(`/audit${query(params)}`)).json()) as AuditPage
}

// --- Conteúdo (CMS) -------------------------------------------------------

const itemQuery = (path: string) => `?path=${encodeURIComponent(path)}`

const jsonInit = (method: string, body: unknown): RequestInit => ({
  method,
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(body),
})

async function adminJson<T>(path: string, init?: RequestInit): Promise<T> {
  return (await (await adminRequest(path, init)).json()) as T
}

export async function fetchContentItems(params: {
  state?: ContentState
  type?: ContentItemType
}): Promise<ContentItemSummary[]> {
  return (await adminJson<{ items: ContentItemSummary[] }>(`/content/items${query(params)}`)).items
}

export function fetchContentItem(path: string): Promise<ContentItem> {
  return adminJson(`/content/item${itemQuery(path)}`)
}

export function saveContentItem(path: string, body: string, baseVersionId?: number): Promise<SaveContentResult> {
  return adminJson(`/content/item${itemQuery(path)}`, jsonInit('PUT', { body, baseVersionId }))
}

export function submitContentItem(path: string): Promise<ContentVersion> {
  return adminJson(`/content/item/submit${itemQuery(path)}`, { method: 'POST' })
}

export function returnContentItem(path: string, note: string): Promise<ContentVersion> {
  return adminJson(`/content/item/return${itemQuery(path)}`, jsonInit('POST', { note }))
}

export function publishContentItem(path: string): Promise<PublishResult> {
  return adminJson(`/content/item/publish${itemQuery(path)}`, { method: 'POST' })
}

export function unpublishContentItem(path: string): Promise<{ path: string; state: ContentState; warnings: ContentWarning[] }> {
  return adminJson(`/content/item/unpublish${itemQuery(path)}`, { method: 'POST' })
}

export async function fetchContentHistory(path: string): Promise<ContentVersion[]> {
  return (await adminJson<{ items: ContentVersion[] }>(`/content/item/history${itemQuery(path)}`)).items
}

export function compareContent(path: string, from: number, to: number): Promise<ContentComparison> {
  return adminJson(`/content/item/compare${itemQuery(path)}&from=${from}&to=${to}`)
}

export function restoreContent(path: string, versionId: number, baseVersionId: number): Promise<SaveContentResult> {
  return adminJson(`/content/item/restore${itemQuery(path)}`, jsonInit('POST', { versionId, baseVersionId }))
}

// --- Reportes, indicadores e tokens ----------------------------------------

export function fetchAdminReports(params: {
  state?: ReportState
  kind?: AdminReport['kind']
  page?: number
  pageSize?: number
}): Promise<AdminReportPage> {
  return adminJson(`/reports${query(params)}`)
}

export function setReportState(id: number, state: ReportState, note: string): Promise<AdminReport> {
  return adminJson(`/reports/${id}/state`, jsonInit('POST', { state, note }))
}

export function fetchActiveMetrics(days: number): Promise<MetricsActiveDay[]> {
  return adminJson(`/metrics/active${query({ days })}`)
}

export function fetchCompletionMetrics(): Promise<MetricsTrail[]> {
  return adminJson('/metrics/completion')
}

export function fetchQuizMetrics(limit: number): Promise<MetricsQuestion[]> {
  return adminJson(`/metrics/quiz${query({ limit })}`)
}

export async function fetchAgentTokens(): Promise<AgentToken[]> {
  return (await adminJson<{ items: AgentToken[] }>('/tokens')).items
}

export function createAgentToken(name: string, expiresInDays: number): Promise<AgentTokenCreated> {
  return adminJson('/tokens', jsonInit('POST', { name, expiresInDays }))
}

export function renameAgentToken(id: string, name: string): Promise<AgentToken> {
  return adminJson(`/tokens/${encodeURIComponent(id)}`, jsonInit('PATCH', { name }))
}

export async function revokeAgentToken(id: string): Promise<void> {
  await adminRequest(`/tokens/${encodeURIComponent(id)}`, { method: 'DELETE' })
}
