import { cleanup, fireEvent, screen, waitFor, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { ContentIssue, ContentItem, ContentItemSummary, ContentVersion } from '@/admin/adminApi'
import type { Lesson } from '@/lib/api'
import { learnerAccount, progressWith, renderApp } from '@/test/renderApp'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

const admin = { ...learnerAccount, id: 'a1', email: 'chefe@example.com', role: 'admin' as const }
const progress = progressWith([])

const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })

function version(id: number, patch: Partial<ContentVersion> = {}): ContentVersion {
  return {
    id,
    path: 'lessons/batismo.md',
    state: 'published',
    origin: 'api',
    authorId: 'abcdef1234567890',
    channel: 'session',
    createdAt: '2026-11-01T10:00:00Z',
    ...patch,
  }
}

function summary(path: string, type: ContentItemSummary['type'], patch: Partial<ContentItemSummary> = {}): ContentItemSummary {
  return { path, type, state: 'published', updatedAt: '2026-11-01T10:00:00Z', ...patch }
}

const lessonBody = '# Batismo\n\nAbertura da lição.\n\n## Definição\n\nTexto com **destaque**.\n\n## Para guardar\n\n- um\n- dois\n'

function lessonFile(body = lessonBody, extra = ''): string {
  return [
    '---',
    'id: batismo',
    'title: Batismo',
    'natureza: doutrinaria',
    'classificacaoTematica: sacramentos',
    'referencias:',
    '  - tipo: catecismo',
    '    citacao: CIC §1213',
    'dataPublicacao: 2026-11-19',
    'dataUltimaRevisao: 2026-11-19',
    extra,
    '---',
    '',
    body,
  ]
    .filter((line, index) => line !== '' || index > 9)
    .join('\n')
}

type Opts = {
  items?: ContentItemSummary[]
  item?: ContentItem
  history?: ContentVersion[]
  // respond: answers writes (PUT/POST) before the default handlers.
  respond?: (method: string, pathname: string, body: unknown) => Response | undefined
  compare?: { changed: boolean; lines: { op: 'same' | 'added' | 'removed'; text: string }[] }
}

// cmsApi simulates /api/v1/admin/content/* and records every call.
function cmsApi(opts: Opts = {}) {
  const calls: { method: string; url: string; body?: unknown }[] = []
  const state = { item: opts.item }
  const handle = (url: string, init?: RequestInit) => {
    if (!url.startsWith('/api/v1/admin/content')) {
      return undefined
    }
    const method = init?.method ?? 'GET'
    const body = init?.body ? JSON.parse(String(init.body)) : undefined
    calls.push({ method, url, body })
    const u = new URL(url, 'http://x')
    const custom = opts.respond?.(method, u.pathname, body)
    if (custom) {
      return custom
    }
    if (u.pathname === '/api/v1/admin/content/items') {
      const type = u.searchParams.get('type')
      const st = u.searchParams.get('state')
      const items = (opts.items ?? []).filter((i) => (!type || i.type === type) && (!st || i.state === st))
      return json({ items })
    }
    if (u.pathname === '/api/v1/admin/content/item' && method === 'GET') {
      return state.item ? json(state.item) : json({ error: 'content_not_found' }, 404)
    }
    if (u.pathname === '/api/v1/admin/content/item' && method === 'PUT') {
      return json({ version: version(99, { state: 'draft', body: body.body }), issues: [] })
    }
    if (u.pathname === '/api/v1/admin/content/item/history') {
      return json({ items: opts.history ?? [] })
    }
    if (u.pathname === '/api/v1/admin/content/item/compare') {
      return json({ from: version(1), to: version(2), ...(opts.compare ?? { changed: false, lines: [] }) })
    }
    return json({ error: 'unexpected' }, 500)
  }
  return { calls, handle }
}

const putBody = (calls: { method: string; body?: unknown }[]): string =>
  (calls.find((c) => c.method === 'PUT')?.body as { body: string } | undefined)?.body ?? ''

const open = (path: string, tail = '') => `/admin/conteudo/editar?path=${encodeURIComponent(path)}${tail}`

describe('content lists (6.1)', () => {
  const items = [
    summary('lessons/recente.md', 'lesson', { state: 'in_review', updatedAt: '2026-11-20T10:00:00Z', authorId: 'aaaaaaaa11', channel: 'session' }),
    summary('lessons/antiga.md', 'lesson', { state: 'in_review', updatedAt: '2026-11-10T10:00:00Z', authorId: 'bbbbbbbb22', channel: 'session' }),
    summary('quizzes/meio.yaml', 'quiz', { state: 'in_review', updatedAt: '2026-11-15T10:00:00Z' }),
    summary('lessons/publicada.md', 'lesson'),
  ]

  it('shows the review queue oldest first with state, author and channel', async () => {
    const api = cmsApi({ items })
    renderApp('/admin/conteudo', progress, [], { session: admin, handle: api.handle })

    const table = await screen.findByRole('table', { name: 'Itens em revisão' }, { timeout: 5000 })
    const headers = within(table).getAllByRole('columnheader').map((h) => h.textContent)
    expect(headers).toEqual(['Documento', 'Tipo', 'Estado', 'Autor', 'Canal', 'Enviado em'])

    const rows = within(table).getAllByRole('row').slice(1)
    expect(rows.map((r) => within(r).getAllByRole('link')[0].textContent)).toEqual([
      'lessons/antiga.md',
      'quizzes/meio.yaml',
      'lessons/recente.md',
    ])
    expect(within(rows[0]).getByText('Em revisão')).toBeTruthy()
    expect(within(rows[0]).getByText('bbbbbbbb')).toBeTruthy()
    expect(within(rows[0]).getByText('session')).toBeTruthy()
    expect(api.calls[0].url).toContain('state=in_review')
  })

  it('lists one type with its state', async () => {
    const api = cmsApi({ items })
    renderApp('/admin/conteudo?tipo=lesson', progress, [], { session: admin, handle: api.handle })

    const table = await screen.findByRole('table', { name: 'Lições' })
    expect(within(table).getByText('lessons/publicada.md')).toBeTruthy()
    expect(within(table).getByText('Publicado')).toBeTruthy()
    expect(api.calls[0].url).toContain('type=lesson')
  })

  it('says when the queue is empty', async () => {
    const api = cmsApi({ items: [] })
    renderApp('/admin/conteudo', progress, [], { session: admin, handle: api.handle })
    expect(await screen.findByText('Nada esperando revisão.')).toBeTruthy()
  })
})

describe('lesson editor and preview (6.2)', () => {
  const item: ContentItem = {
    path: 'lessons/batismo.md',
    type: 'lesson',
    state: 'published',
    latestVersionId: 1,
    published: version(1, { body: lessonFile() }),
    issues: [],
  }

  it('renders the preview exactly like the public lesson page', async () => {
    const api = cmsApi({ item })
    renderApp(open('lessons/batismo.md'), progress, [], { session: admin, handle: api.handle })

    fireEvent.click(await screen.findByRole('button', { name: 'Pré-visualizar' }))
    const preview = await screen.findByRole('region', { name: 'Pré-visualização da lição' })
    const previewBody = preview.querySelector('.lesson-body')?.innerHTML
    const previewHeader = preview.querySelector('header')?.innerHTML
    expect(previewBody).toContain('lesson-section-number')
    cleanup()
    vi.unstubAllGlobals()

    const publicLesson: Lesson = {
      id: 'sem-quiz',
      title: 'Batismo',
      bodyMarkdown: lessonBody,
      quizId: null,
      readingMinutes: 1,
      related: [],
      editorial: {
        nature: 'doutrinaria',
        references: [{ kind: 'catecismo', citation: 'CIC §1213' }],
        theme: 'sacramentos',
        publishedOn: '2026-11-19',
        lastReviewedOn: '2026-11-19',
        status: 'published',
      },
    }
    renderApp('/trilhas/t1/cursos/c1/modulos/m1/licoes/sem-quiz', progress, [publicLesson], {
      session: admin,
    })
    const heading = await screen.findByRole('heading', { level: 1, name: 'Batismo' })
    const article = heading.closest('article')
    expect(article?.querySelector('.lesson-body')?.innerHTML).toBe(previewBody)
    expect(article?.querySelector('header')?.innerHTML).toBe(previewHeader)
  })

  it('edits the Markdown and saves the whole file as a draft', async () => {
    const api = cmsApi({ item })
    renderApp(open('lessons/batismo.md'), progress, [], { session: admin, handle: api.handle })

    const body = (await screen.findByLabelText('Texto em Markdown')) as HTMLTextAreaElement
    fireEvent.change(body, { target: { value: '# Batismo\n\nNovo texto.\n' } })
    fireEvent.click(screen.getByRole('button', { name: 'Salvar rascunho' }))

    await waitFor(() => expect(api.calls.some((c) => c.method === 'PUT')).toBe(true))
    const put = api.calls.find((c) => c.method === 'PUT')
    const sent = put?.body as { body: string; baseVersionId: number }
    expect(sent.baseVersionId).toBe(1)
    expect(sent.body.startsWith('---\nid: batismo\ntitle: Batismo\n')).toBe(true)
    expect(sent.body).toContain('CIC §1213')
    expect(sent.body.endsWith('Novo texto.\n')).toBe(true)
    expect(await screen.findByText('Rascunho salvo. Nada foi publicado.')).toBeTruthy()
    expect(screen.queryByText(/upload|imagem/i)).toBeNull()
  })
})

describe('forms and publish pending items (6.3)', () => {
  const noReference: ContentIssue = {
    path: 'lessons/batismo.md',
    field: 'referencias',
    code: 'reference_required',
    message: 'Inclua ao menos uma referência de fonte aprovada.',
  }

  it('shows the missing reference as a pending item for publishing', async () => {
    const text = lessonFile().replace(/referencias:\n {2}- tipo: catecismo\n {4}citacao: CIC §1213\n/, 'referencias: []\n')
    const api = cmsApi({
      item: {
        path: 'lessons/batismo.md',
        type: 'lesson',
        state: 'draft',
        latestVersionId: 3,
        open: version(3, { state: 'draft', body: text }),
        issues: [noReference],
      },
    })
    renderApp(open('lessons/batismo.md'), progress, [], { session: admin, handle: api.handle })

    const group = await screen.findByRole('group', { name: /Referências \(0\)/ })
    expect(within(group.parentElement as HTMLElement).getAllByText(/Inclua ao menos uma referência/).length).toBeGreaterThan(0)
    expect(screen.getByRole('region', { name: 'Pendências para publicar' })).toBeTruthy()
  })

  it('edits quiz questions and writes the same YAML back', async () => {
    const quiz = [
      'id: batismo',
      'natureza: doutrinaria',
      'classificacaoTematica: sacramentos',
      'referencias:',
      '  - tipo: catecismo',
      '    citacao: CIC §1213',
      'dataPublicacao: 2026-11-19',
      'dataUltimaRevisao: 2026-11-19',
      'pass: 1',
      'questions:',
      '  - id: q1',
      '    type: multiple_choice',
      '    prompt: Quem batiza?',
      '    options:',
      '      - id: a',
      '        text: O ministro.',
      '      - id: b',
      '        text: Ninguém.',
      '    answer: a',
      '    explanation: Explicação.',
      '',
    ].join('\n')
    const api = cmsApi({
      item: {
        path: 'quizzes/batismo.yaml',
        type: 'quiz',
        state: 'published',
        latestVersionId: 5,
        published: version(5, { path: 'quizzes/batismo.yaml', body: quiz }),
        issues: [],
      },
    })
    renderApp(open('quizzes/batismo.yaml'), progress, [], { session: admin, handle: api.handle })

    fireEvent.change(await screen.findByLabelText('Texto da alternativa 2 (pergunta 1)'), {
      target: { value: 'O padrinho.' },
    })
    fireEvent.change(screen.getByLabelText('Resposta correta 1'), { target: { value: 'b' } })
    fireEvent.click(screen.getByRole('button', { name: 'Adicionar pergunta' }))
    expect(screen.getByLabelText('Enunciado 2')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Remover pergunta 2' }))
    fireEvent.click(screen.getByRole('button', { name: 'Salvar rascunho' }))

    await waitFor(() => expect(api.calls.some((c) => c.method === 'PUT')).toBe(true))
    const sent = putBody(api.calls)
    expect(sent).toBe(quiz.replace('text: Ninguém.', 'text: O padrinho.').replace('answer: a', 'answer: b'))
  })

  it.each([
    ['glossary/bispo.md', 'glossary', ['termo: Bispo'], 'Termo'],
    ['library/simbolos/alfa.md', 'library', ['title: Alfa', 'categoria: simbolos', 'resumo: Resumo'], 'Categoria (id)'],
    ['timeline/pentecostes.md', 'timeline', ['title: Pentecostes', 'ano: 30', 'aproximado: true', 'resumo: R'], 'Ano (negativo para a.C.)'],
  ] as const)('opens the %s form with its own fields', async (path, type, lines, fieldLabel) => {
    const text = `---\nid: x\n${lines.join('\n')}\nnatureza: historica\nclassificacaoTematica: t\nreferencias: []\ndataPublicacao: 2026-11-19\ndataUltimaRevisao: 2026-11-19\n---\n\nCorpo.\n`
    const api = cmsApi({
      item: { path, type, state: 'published', latestVersionId: 1, published: version(1, { path, body: text }), issues: [] },
    })
    renderApp(open(path), progress, [], { session: admin, handle: api.handle })
    expect(await screen.findByLabelText(fieldLabel)).toBeTruthy()
    expect(screen.getByLabelText('Texto em Markdown')).toBeTruthy()
    expect(screen.getByLabelText('Natureza')).toBeTruthy()
  })

  it('edits the catalog tree and the library categories', async () => {
    const catalog = 'trails:\n  - id: t1\n    title: Trilha\n    courses:\n      - id: c1\n        title: Curso\n        modules:\n          - id: m1\n            title: Módulo\n            lessons:\n              - batismo\n'
    const api = cmsApi({
      item: { path: 'catalog.yaml', type: 'catalog', state: 'published', latestVersionId: 1, published: version(1, { path: 'catalog.yaml', body: catalog }), issues: [] },
    })
    renderApp(open('catalog.yaml'), progress, [], { session: admin, handle: api.handle })

    fireEvent.change(await screen.findByLabelText('Lição 1 (Módulo 1.1.1)'), { target: { value: 'eucaristia' } })
    fireEvent.click(screen.getByRole('button', { name: 'Salvar rascunho' }))
    await waitFor(() => expect(api.calls.some((c) => c.method === 'PUT')).toBe(true))
    expect(putBody(api.calls)).toBe(catalog.replace('batismo', 'eucaristia'))
  })

  it('shows the field-level problems when sending for review fails validation', async () => {
    const api = cmsApi({
      item: {
        path: 'lessons/batismo.md',
        type: 'lesson',
        state: 'draft',
        latestVersionId: 3,
        open: version(3, { state: 'draft', body: lessonFile() }),
        issues: [],
      },
      respond: (method, pathname) =>
        method === 'POST' && pathname.endsWith('/submit')
          ? json({ error: 'validation_failed', issues: [{ field: 'quiz', code: 'broken_reference', message: 'O quiz "x" não existe.' }] }, 422)
          : undefined,
    })
    renderApp(open('lessons/batismo.md'), progress, [], { session: admin, handle: api.handle })

    fireEvent.click(await screen.findByRole('button', { name: 'Enviar para revisão' }))
    expect(await screen.findByText('O conteúdo não passou na validação')).toBeTruthy()
    expect(screen.getByText('O quiz "x" não existe.')).toBeTruthy()
  })

  it('validates the id of a new document before opening the editor', async () => {
    const api = cmsApi()
    renderApp('/admin/conteudo/novo', progress, [], { session: admin, handle: api.handle })

    fireEvent.change(await screen.findByLabelText('Identificador (id)'), { target: { value: 'Nome Inválido' } })
    fireEvent.click(screen.getByRole('button', { name: 'Criar e abrir o editor' }))
    expect((await screen.findByRole('alert')).textContent).toContain('letras minúsculas')
    expect(api.calls).toHaveLength(0)

    fireEvent.change(screen.getByLabelText('Identificador (id)'), { target: { value: 'nova-licao' } })
    fireEvent.click(screen.getByRole('button', { name: 'Criar e abrir o editor' }))
    expect(await screen.findByRole('heading', { name: 'lessons/nova-licao.md' })).toBeTruthy()
    expect(screen.getByText('Documento novo, ainda não salvo.')).toBeTruthy()
  })
})

describe('prayers in the content admin', () => {
  it('creates ave-maria with the prayer form, saves a draft and lists it', async () => {
    const items = [summary('prayers/ave-maria.md', 'prayer', { state: 'draft' })]
    const api = cmsApi({ items })
    renderApp('/admin/conteudo/novo', progress, [], { session: admin, handle: api.handle })

    fireEvent.change(await screen.findByLabelText('Tipo'), { target: { value: 'prayer' } })
    fireEvent.change(screen.getByLabelText('Identificador (id)'), { target: { value: 'ave-maria' } })
    fireEvent.click(screen.getByRole('button', { name: 'Criar e abrir o editor' }))

    expect(await screen.findByRole('heading', { name: 'prayers/ave-maria.md' })).toBeTruthy()
    expect(screen.getByLabelText('Resumo')).toBeTruthy()
    expect(screen.getByLabelText('Origem (Markdown)')).toBeTruthy()
    expect(screen.getByLabelText('Texto em latim')).toBeTruthy()
    fireEvent.change(screen.getByLabelText('Título'), { target: { value: 'Ave-Maria' } })
    fireEvent.change(screen.getByLabelText('Resumo'), { target: { value: 'Oração de teste.' } })
    fireEvent.change(screen.getByLabelText('Texto em Markdown'), { target: { value: 'Verso um,\nverso dois.\n' } })
    fireEvent.click(screen.getByRole('button', { name: 'Salvar rascunho' }))

    await waitFor(() => expect(api.calls.some((c) => c.method === 'PUT')).toBe(true))
    const sent = putBody(api.calls)
    expect(sent.startsWith('---\nid: ave-maria\ntitle: Ave-Maria\nresumo: Oração de teste.\n')).toBe(true)
    expect(sent).not.toContain('origem')
    expect(sent).not.toContain('latim')
    expect(sent.endsWith('Verso um,\nverso dois.\n')).toBe(true)

    cleanup()
    renderApp('/admin/conteudo?tipo=prayer', progress, [], { session: admin, handle: api.handle })
    const table = await screen.findByRole('table', { name: 'Orações' })
    const row = within(table).getByText('prayers/ave-maria.md').closest('tr')!
    expect(within(row).getByText('Oração')).toBeTruthy()
    expect(within(row).getByText('Rascunho')).toBeTruthy()
    expect(api.calls.at(-1)?.url).toContain('type=prayer')
  })

  it('shows the missing references as a publish pendency and previews the verses', async () => {
    const text = [
      '---',
      'id: ave-maria',
      'title: Ave-Maria',
      'resumo: Oração de teste.',
      'latim: "Ave, Maria,\\ngratia plena."',
      'natureza: doutrinaria',
      'classificacaoTematica: oracao',
      'referencias: []',
      'dataPublicacao: 2026-11-19',
      'dataUltimaRevisao: 2026-11-19',
      '---',
      '',
      'Verso um,\nverso dois.',
      '',
    ].join('\n')
    const api = cmsApi({
      item: {
        path: 'prayers/ave-maria.md',
        type: 'prayer',
        state: 'draft',
        latestVersionId: 3,
        open: version(3, { path: 'prayers/ave-maria.md', state: 'draft', body: text }),
        issues: [{ path: 'prayers/ave-maria.md', field: 'referencias', code: 'reference_required', message: 'Inclua ao menos uma referência de fonte aprovada.' }],
      },
    })
    renderApp(open('prayers/ave-maria.md'), progress, [], { session: admin, handle: api.handle })

    expect(await screen.findByRole('region', { name: 'Pendências para publicar' })).toBeTruthy()
    expect((screen.getByLabelText('Texto em latim') as HTMLTextAreaElement).value).toBe('Ave, Maria,\ngratia plena.')

    fireEvent.click(screen.getByRole('button', { name: 'Pré-visualizar' }))
    const preview = await screen.findByRole('region', { name: 'Pré-visualização da oração' })
    expect(preview.querySelector('.lesson-body')?.className).toContain('whitespace-pre-line')
    expect(preview.querySelector('[lang="la"]')?.textContent).toBe('Ave, Maria,\ngratia plena.')
  })
})

describe('saints in the content admin', () => {
  it('creates santa-clara, adds a work with its "about", saves a draft and lists it', async () => {
    const items = [summary('saints/santa-clara.md', 'saint', { state: 'draft' })]
    const api = cmsApi({ items })
    renderApp('/admin/conteudo/novo', progress, [], { session: admin, handle: api.handle })

    fireEvent.change(await screen.findByLabelText('Tipo'), { target: { value: 'saint' } })
    fireEvent.change(screen.getByLabelText('Identificador (id)'), { target: { value: 'santa-clara' } })
    fireEvent.click(screen.getByRole('button', { name: 'Criar e abrir o editor' }))

    expect(await screen.findByRole('heading', { name: 'saints/santa-clara.md' })).toBeTruthy()
    fireEvent.change(screen.getByLabelText('Título'), { target: { value: 'Santa Clara' } })
    fireEvent.change(screen.getByLabelText('Resumo'), { target: { value: 'Fundadora de teste.' } })
    fireEvent.change(screen.getByLabelText('Conhecido por'), { target: { value: 'Fundar uma ordem.' } })
    fireEvent.change(screen.getByLabelText('Patronato'), { target: { value: 'Televisão\nBordadeiras' } })
    fireEvent.click(screen.getByRole('button', { name: 'Adicionar obra' }))
    fireEvent.change(screen.getByLabelText('Título da obra 1'), { target: { value: 'Regra' } })
    fireEvent.change(screen.getByLabelText('Sobre a obra 1'), { target: { value: 'Orienta a vida da comunidade.' } })
    fireEvent.change(screen.getByLabelText('Oração associada: nome'), { target: { value: 'Oração de teste' } })
    fireEvent.change(screen.getByLabelText('Oração associada: o que é'), { target: { value: 'Pede algo.' } })
    fireEvent.change(screen.getByLabelText('Texto em Markdown'), { target: { value: 'Vida de teste.\n' } })
    fireEvent.click(screen.getByRole('button', { name: 'Salvar rascunho' }))

    await waitFor(() => expect(api.calls.some((c) => c.method === 'PUT')).toBe(true))
    const sent = putBody(api.calls)
    expect(sent.startsWith('---\nid: santa-clara\ntitle: Santa Clara\nresumo: Fundadora de teste.\nconhecidoPor: Fundar uma ordem.\n')).toBe(true)
    expect(sent).toContain('patronato:\n  - Televisão\n  - Bordadeiras\n')
    expect(sent).toContain('obras:\n  - titulo: Regra\n    sobre: Orienta a vida da comunidade.\n')
    expect(sent).toContain('oracao:\n  nome: Oração de teste\n  sobre: Pede algo.\n')
    expect(sent).not.toContain('epoca')
    expect(sent).not.toContain('tradicao')
    expect(sent.endsWith('Vida de teste.\n')).toBe(true)

    cleanup()
    renderApp('/admin/conteudo?tipo=saint', progress, [], { session: admin, handle: api.handle })
    const table = await screen.findByRole('table', { name: 'Santos' })
    const row = within(table).getByText('saints/santa-clara.md').closest('tr')!
    expect(within(row).getByText('Santo')).toBeTruthy()
    expect(within(row).getByText('Rascunho')).toBeTruthy()
    expect(api.calls.at(-1)?.url).toContain('type=saint')
  })

  it('shows the missing references as a publish pendency and removes a work row', async () => {
    const text = [
      '---',
      'id: santa-clara',
      'title: Santa Clara',
      'resumo: Fundadora de teste.',
      'conhecidoPor: Fundar uma ordem.',
      'obras:',
      '  - titulo: Regra',
      '    sobre: Orienta.',
      '  - titulo: Carta',
      '    sobre: Escreve.',
      'natureza: historica',
      'classificacaoTematica: santos',
      'referencias: []',
      'dataPublicacao: 2026-11-19',
      'dataUltimaRevisao: 2026-11-19',
      '---',
      '',
      'Vida.',
      '',
    ].join('\n')
    const api = cmsApi({
      item: {
        path: 'saints/santa-clara.md',
        type: 'saint',
        state: 'draft',
        latestVersionId: 3,
        open: version(3, { path: 'saints/santa-clara.md', state: 'draft', body: text }),
        issues: [{ path: 'saints/santa-clara.md', field: 'referencias', code: 'reference_required', message: 'Inclua ao menos uma referência de fonte aprovada.' }],
      },
    })
    renderApp(open('saints/santa-clara.md'), progress, [], { session: admin, handle: api.handle })

    expect(await screen.findByRole('region', { name: 'Pendências para publicar' })).toBeTruthy()
    expect((screen.getByLabelText('Título da obra 2') as HTMLInputElement).value).toBe('Carta')
    fireEvent.click(screen.getByRole('button', { name: 'Remover obra 1' }))
    expect(screen.queryByLabelText('Título da obra 2')).toBeNull()
    expect((screen.getByLabelText('Título da obra 1') as HTMLInputElement).value).toBe('Carta')
    fireEvent.click(screen.getByRole('button', { name: 'Remover obra 1' }))
    expect(screen.queryByLabelText('Título da obra 1')).toBeNull()
    expect(screen.getByRole('button', { name: 'Adicionar obra' })).toBeTruthy()
  })
})

describe('capital sins in the content admin', () => {
  it('creates inveja with every field, saves a draft and lists it', async () => {
    const items = [summary('sins/inveja.md', 'sin', { state: 'draft' })]
    const api = cmsApi({ items })
    renderApp('/admin/conteudo/novo', progress, [], { session: admin, handle: api.handle })

    fireEvent.change(await screen.findByLabelText('Tipo'), { target: { value: 'sin' } })
    fireEvent.change(screen.getByLabelText('Identificador (id)'), { target: { value: 'inveja' } })
    fireEvent.click(screen.getByRole('button', { name: 'Criar e abrir o editor' }))

    expect(await screen.findByRole('heading', { name: 'sins/inveja.md' })).toBeTruthy()
    const fill = (label: string, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } })
    fill('Título', 'Inveja')
    fill('Ordem', '3')
    fill('Resumo', 'Resumo de teste.')
    fill('Nota sobre a tentação', 'Sentir não é pecar.')
    fill('Virtude oposta: nome', 'Caridade')
    fill('Virtude oposta: o que é', 'Amar o bem do outro.')
    fill('No dia a dia', 'Exemplo um\nExemplo dois')
    fill('Como combater', 'Passo um')
    fill('Exame de consciência', 'Alegrei-me com o mal de alguém?')
    fill('Relacionados', 'prayer:ato-de-contricao')
    fill('Texto em Markdown', 'Explicação.\n')
    fireEvent.click(screen.getByRole('button', { name: 'Salvar rascunho' }))

    await waitFor(() => expect(api.calls.some((c) => c.method === 'PUT')).toBe(true))
    const sent = putBody(api.calls)
    expect(sent).toContain('ordem: 3\n')
    expect(sent).toContain('tentacao: Sentir não é pecar.\n')
    expect(sent).toContain('virtude:\n  nome: Caridade\n  sobre: Amar o bem do outro.\n')
    expect(sent).toContain('cotidiano:\n  - Exemplo um\n  - Exemplo dois\n')
    expect(sent).toContain('passos:\n  - Passo um\n')
    expect(sent).toContain('relacionados:\n  - prayer:ato-de-contricao\n')
    expect(sent).toMatch(/exame:\n  - .*Alegrei-me com o mal de alguém\?/)
    expect(sent).toContain('natureza: doutrinaria\n')

    cleanup()
    renderApp('/admin/conteudo?tipo=sin', progress, [], { session: admin, handle: api.handle })
    const table = await screen.findByRole('table', { name: 'Pecados capitais' })
    const row = within(table).getByText('sins/inveja.md').closest('tr')!
    expect(within(row).getByText('Pecado capital')).toBeTruthy()
    expect(within(row).getByText('Rascunho')).toBeTruthy()
  })

  it('shows a missing examination question as a publish pendency', async () => {
    const text = '---\nid: inveja\ntitle: Inveja\nordem: 3\nnatureza: doutrinaria\n---\n\nTexto.\n'
    const api = cmsApi({
      item: {
        path: 'sins/inveja.md',
        type: 'sin',
        state: 'draft',
        latestVersionId: 3,
        open: version(3, { path: 'sins/inveja.md', state: 'draft', body: text }),
        issues: [{ path: 'sins/inveja.md', field: 'exame', code: 'required', message: 'Inclua ao menos uma pergunta de exame.' }],
      },
    })
    renderApp(open('sins/inveja.md'), progress, [], { session: admin, handle: api.handle })

    const pendencies = await screen.findByRole('region', { name: 'Pendências para publicar' })
    expect(pendencies.textContent).toContain('Inclua ao menos uma pergunta de exame.')
  })
})

describe('devotions in the content admin', () => {
  const prayers = {
    prayers: [
      { id: 'ave-maria', title: 'Ave-Maria', summary: 'R.', nature: 'doutrinaria' as const },
      { id: 'pai-nosso', title: 'Pai-Nosso', summary: 'R.', nature: 'doutrinaria' as const },
    ],
  }

  it('creates a devotion, adds an opening step with pai-nosso, saves a draft and lists it', async () => {
    const items = [summary('devotions/terco.md', 'devotion', { state: 'draft' })]
    const api = cmsApi({ items })
    renderApp('/admin/conteudo/novo', progress, [], { session: admin, handle: api.handle, prayers })

    fireEvent.change(await screen.findByLabelText('Tipo'), { target: { value: 'devotion' } })
    fireEvent.change(screen.getByLabelText('Identificador (id)'), { target: { value: 'terco' } })
    fireEvent.click(screen.getByRole('button', { name: 'Criar e abrir o editor' }))

    expect(await screen.findByRole('heading', { name: 'devotions/terco.md' })).toBeTruthy()
    fireEvent.change(screen.getByLabelText('Título'), { target: { value: 'Como rezar o Terço' } })
    fireEvent.change(screen.getByLabelText('Resumo'), { target: { value: 'Guia de teste.' } })
    await screen.findByRole('option', { name: 'Pai-Nosso' })
    fireEvent.change(screen.getByLabelText('Oração (Abertura 1)'), { target: { value: 'pai-nosso' } })
    fireEvent.change(screen.getByLabelText('Vezes (Abertura 1)'), { target: { value: '3' } })
    fireEvent.click(screen.getByRole('button', { name: 'Adicionar passo a abertura' }))
    fireEvent.change(screen.getByLabelText('Tipo do passo (Abertura 2)'), { target: { value: 'instrucao' } })
    fireEvent.change(screen.getByLabelText('Instrução (Abertura 2)'), { target: { value: 'Faça silêncio.' } })
    fireEvent.click(screen.getByRole('button', { name: 'Adicionar grupo' }))
    fireEvent.change(screen.getByLabelText('Id do grupo 1'), { target: { value: 'gozosos' } })
    fireEvent.change(screen.getByLabelText('Nome do grupo 1'), { target: { value: 'Mistérios Gozosos' } })
    fireEvent.change(screen.getByLabelText('Dias do grupo 1'), { target: { value: '1, 6' } })
    fireEvent.click(screen.getByRole('button', { name: 'Adicionar mistério ao grupo 1' }))
    fireEvent.change(screen.getByLabelText('Título do mistério 1 (grupo 1)'), { target: { value: 'A Anunciação' } })
    fireEvent.change(screen.getByLabelText('Referência do mistério 1 (grupo 1)'), { target: { value: 'Lc 1,26-38' } })
    fireEvent.change(screen.getByLabelText('Texto em Markdown'), { target: { value: 'Explicação.\n' } })
    fireEvent.click(screen.getByRole('button', { name: 'Salvar rascunho' }))

    await waitFor(() => expect(api.calls.some((c) => c.method === 'PUT')).toBe(true))
    const sent = putBody(api.calls)
    expect(sent.startsWith('---\nid: terco\ntitle: Como rezar o Terço\nresumo: Guia de teste.\n')).toBe(true)
    expect(sent).toContain('abertura:\n  - oracao: pai-nosso\n    vezes: 3\n  - instrucao: Faça silêncio.\n')
    expect(sent).toContain('grupos:\n  - id: gozosos\n    nome: Mistérios Gozosos\n    dias:\n      - 1\n      - 6\n')
    expect(sent).toContain('referencia: Lc 1,26-38')
    expect(sent.endsWith('Explicação.\n')).toBe(true)

    cleanup()
    renderApp('/admin/conteudo?tipo=devotion', progress, [], { session: admin, handle: api.handle })
    const table = await screen.findByRole('table', { name: 'Devoções' })
    const row = within(table).getByText('devotions/terco.md').closest('tr')!
    expect(within(row).getByText('Devoção')).toBeTruthy()
    expect(within(row).getByText('Rascunho')).toBeTruthy()
    expect(api.calls.at(-1)?.url).toContain('type=devotion')
  })

  it('keeps what is typed in the weekdays field key by key and saves [1, 6]', async () => {
    const api = cmsApi({ items: [summary('devotions/terco.md', 'devotion', { state: 'draft' })] })
    renderApp('/admin/conteudo/novo', progress, [], { session: admin, handle: api.handle, prayers })
    fireEvent.change(await screen.findByLabelText('Tipo'), { target: { value: 'devotion' } })
    fireEvent.change(screen.getByLabelText('Identificador (id)'), { target: { value: 'terco' } })
    fireEvent.click(screen.getByRole('button', { name: 'Criar e abrir o editor' }))
    await screen.findByRole('heading', { name: 'devotions/terco.md' })
    fireEvent.click(screen.getByRole('button', { name: 'Adicionar grupo' }))

    const days = () => screen.getByLabelText('Dias do grupo 1') as HTMLInputElement
    // One change event per keystroke, as typing "1", ",", " ", "6" does.
    for (const typed of ['1', '1,', '1, ', '1, 6']) {
      fireEvent.change(days(), { target: { value: typed } })
      expect(days().value).toBe(typed)
    }
    fireEvent.change(screen.getByLabelText('Título'), { target: { value: 'T' } })
    fireEvent.click(screen.getByRole('button', { name: 'Salvar rascunho' }))
    await waitFor(() => expect(api.calls.some((c) => c.method === 'PUT')).toBe(true))
    expect(putBody(api.calls)).toContain('dias:\n      - 1\n      - 6\n')
  })

  it('shows an unknown prayer as a pendency on the steps and keeps the step editable', async () => {
    const text = [
      '---',
      'id: terco',
      'title: Terço',
      'resumo: Guia.',
      'abertura:',
      '  - oracao: inexistente',
      'natureza: interpretativa',
      'classificacaoTematica: oracoes',
      'referencias: []',
      'dataPublicacao: 2026-11-19',
      'dataUltimaRevisao: 2026-11-19',
      '---',
      '',
      'Explicação.',
      '',
    ].join('\n')
    const api = cmsApi({
      item: {
        path: 'devotions/terco.md',
        type: 'devotion',
        state: 'draft',
        latestVersionId: 3,
        open: version(3, { path: 'devotions/terco.md', state: 'draft', body: text }),
        issues: [{ path: 'devotions/terco.md', field: 'abertura', code: 'broken_reference', message: 'A referência aponta para algo que não está publicado. Detalhe: frontmatter abertura[0]: prayer "inexistente" not in package' }],
      },
    })
    renderApp(open('devotions/terco.md'), progress, [], { session: admin, handle: api.handle, prayers })

    const region = await screen.findByRole('region', { name: 'Pendências para publicar' })
    expect(region.textContent).toContain('abertura[0]')
    expect(region.textContent).toContain('"inexistente"')
    expect((await screen.findByLabelText('Oração (Abertura 1)') as HTMLSelectElement).value).toBe('inexistente')
    expect(screen.getByRole('option', { name: 'inexistente (não encontrada)' })).toBeTruthy()
  })
})

describe('virtues in the content admin', () => {
  it('creates prudencia with every field, saves a draft and lists it', async () => {
    const items = [summary('virtues/prudencia.md', 'virtue', { state: 'draft' })]
    const api = cmsApi({ items })
    renderApp('/admin/conteudo/novo', progress, [], { session: admin, handle: api.handle })

    fireEvent.change(await screen.findByLabelText('Tipo'), { target: { value: 'virtue' } })
    fireEvent.change(screen.getByLabelText('Identificador (id)'), { target: { value: 'prudencia' } })
    fireEvent.click(screen.getByRole('button', { name: 'Criar e abrir o editor' }))

    expect(await screen.findByRole('heading', { name: 'virtues/prudencia.md' })).toBeTruthy()
    const fill = (label: string, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } })
    fill('Título', 'Prudência')
    fill('Resumo', 'Resumo de teste.')
    fill('Grupo', 'cardeal')
    fill('Ordem', '1')
    fireEvent.click(screen.getByRole('button', { name: 'Adicionar prática' }))
    fill('Área da prática 1', 'Família')
    fill('Exemplo da prática 1', 'Ouvir antes de decidir.')
    fill('Oposto por falta', 'Precipitação.')
    fill('Oposto por excesso', 'Indecisão.')
    fill('Propósito da semana', 'Parar antes de responder.')
    fill('Exame de consciência', 'Decidi com pressa?\nPedi conselho?')
    fill('Relacionados', 'saint:sao-jose')
    fill('Texto em Markdown', 'Ensino.\n')
    fireEvent.click(screen.getByRole('button', { name: 'Salvar rascunho' }))

    await waitFor(() => expect(api.calls.some((c) => c.method === 'PUT')).toBe(true))
    const sent = putBody(api.calls)
    for (const part of [
      'id: prudencia\n',
      'title: Prudência\n',
      'resumo: Resumo de teste.\n',
      'grupo: cardeal\n',
      'ordem: 1\n',
      'praticas:\n  - area: Família\n    exemplo: Ouvir antes de decidir.\n',
      'opostos:\n  falta: Precipitação.\n  excesso: Indecisão.\n',
      'proposito: Parar antes de responder.\n',
      'exame:\n  - Decidi com pressa?\n  - Pedi conselho?\n',
    ]) {
      expect(sent).toContain(part)
    }
    expect(sent).toMatch(/relacionados:\n  - ['"]?saint:sao-jose/)
    expect(sent.endsWith('Ensino.\n')).toBe(true)

    cleanup()
    renderApp('/admin/conteudo?tipo=virtue', progress, [], { session: admin, handle: api.handle })
    const table = await screen.findByRole('table', { name: 'Virtudes' })
    const row = within(table).getByText('virtues/prudencia.md').closest('tr')!
    expect(within(row).getByText('Virtude')).toBeTruthy()
    expect(within(row).getByText('Rascunho')).toBeTruthy()
    expect(api.calls.at(-1)?.url).toContain('type=virtue')
  })
})

describe('review, publish and return (6.4)', () => {
  const reviewItem: ContentItem = {
    path: 'lessons/batismo.md',
    type: 'lesson',
    state: 'in_review',
    latestVersionId: 2,
    published: version(1, { body: lessonFile() }),
    open: version(2, { state: 'in_review', body: lessonFile('Novo.'), createdAt: '2026-11-20T10:00:00Z' }),
    issues: [],
  }
  const compare = {
    changed: true,
    lines: [
      { op: 'same' as const, text: 'igual' },
      { op: 'removed' as const, text: 'texto antigo' },
      { op: 'added' as const, text: 'texto novo' },
    ],
  }

  it('shows the diff and publishes', async () => {
    const api = cmsApi({
      item: reviewItem,
      compare,
      respond: (method, pathname) =>
        method === 'POST' && pathname.endsWith('/publish') ? json({ version: version(2), warnings: [] }) : undefined,
    })
    renderApp(open('lessons/batismo.md', '&aba=revisao'), progress, [], { session: admin, handle: api.handle })

    const diff = await screen.findByRole('region', { name: 'Diferenças do rascunho' })
    expect(within(diff).getByText('texto antigo').closest('del')).toBeTruthy()
    expect(within(diff).getByText('texto novo').closest('ins')).toBeTruthy()
    expect(api.calls.some((c) => c.url.includes('from=1') && c.url.includes('to=2'))).toBe(true)

    fireEvent.click(screen.getByRole('button', { name: 'Publicar' }))
    expect(await screen.findByText(/Publicado\. O conteúdo já está no ar/)).toBeTruthy()
    expect(api.calls.some((c) => c.method === 'POST' && c.url.includes('/publish'))).toBe(true)
  })

  it('requires a note to return and sends it', async () => {
    const api = cmsApi({
      item: reviewItem,
      compare,
      respond: (method, pathname) =>
        method === 'POST' && pathname.endsWith('/return') ? json(version(2, { state: 'draft' })) : undefined,
    })
    renderApp(open('lessons/batismo.md', '&aba=revisao'), progress, [], { session: admin, handle: api.handle })

    fireEvent.click(await screen.findByRole('button', { name: 'Devolver com nota' }))
    fireEvent.click(screen.getByRole('button', { name: 'Devolver' }))
    expect((await screen.findByRole('alert')).textContent).toContain('Escreva uma nota')
    expect(api.calls.some((c) => c.url.includes('/return'))).toBe(false)

    fireEvent.change(screen.getByLabelText('Nota para quem vai editar'), { target: { value: 'Faltou a fonte.' } })
    fireEvent.click(screen.getByRole('button', { name: 'Devolver' }))
    await waitFor(() => expect(api.calls.some((c) => c.url.includes('/return'))).toBe(true))
    expect(api.calls.find((c) => c.url.includes('/return'))?.body).toEqual({ note: 'Faltou a fonte.' })
  })

  it('shows the return note to the next editor', async () => {
    const api = cmsApi({
      item: {
        path: 'lessons/batismo.md',
        type: 'lesson',
        state: 'draft',
        latestVersionId: 2,
        open: version(2, { state: 'draft', body: lessonFile(), note: 'Faltou a fonte.' }),
        issues: [],
      },
    })
    renderApp(open('lessons/batismo.md'), progress, [], { session: admin, handle: api.handle })
    const note = await screen.findByRole('region', { name: 'Nota da devolução' })
    expect(within(note).getByText('Faltou a fonte.')).toBeTruthy()
  })

  it('locks the editor while in review', async () => {
    const api = cmsApi({ item: reviewItem, compare })
    renderApp(open('lessons/batismo.md'), progress, [], { session: admin, handle: api.handle })
    expect(await screen.findByText(/Este documento está em revisão e não pode ser editado/)).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Salvar rascunho' })).toBeNull()
  })
})

describe('history, restore and edit conflict (6.5)', () => {
  const history = [
    version(3, { state: 'draft', note: 'Restaurada da versão 1', createdAt: '2026-11-05T10:00:00Z' }),
    version(2, { state: 'superseded', createdAt: '2026-11-03T10:00:00Z' }),
    version(1, { state: 'published', origin: 'seed', authorId: undefined, channel: undefined }),
  ]
  const item: ContentItem = {
    path: 'lessons/batismo.md',
    type: 'lesson',
    state: 'draft',
    latestVersionId: 3,
    open: version(3, { state: 'draft', body: lessonFile() }),
    published: version(1, { body: lessonFile() }),
    issues: [],
  }

  it('lists versions, compares two and restores one as a draft', async () => {
    const api = cmsApi({
      item,
      history,
      compare: { changed: true, lines: [{ op: 'added', text: 'linha nova' }] },
      respond: (method, pathname) =>
        method === 'POST' && pathname.endsWith('/restore')
          ? json({ version: version(4, { state: 'draft', body: lessonFile('Restaurado.') }), issues: [] })
          : undefined,
    })
    renderApp(open('lessons/batismo.md', '&aba=historico'), progress, [], { session: admin, handle: api.handle })

    expect(await screen.findByText('Nota: Restaurada da versão 1')).toBeTruthy()
    expect(screen.getByText('mais recente')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'Comparar' }))
    const diff = await screen.findByRole('region', { name: 'Diferenças da versão 2 para a 3' })
    expect(within(diff).getByText('linha nova')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'Restaurar a versão 1 como rascunho' }))
    await waitFor(() => expect(api.calls.some((c) => c.url.includes('/restore'))).toBe(true))
    expect(api.calls.find((c) => c.url.includes('/restore'))?.body).toEqual({ versionId: 1, baseVersionId: 3 })
    expect(await screen.findByText('Versão restaurada como rascunho. Nada foi publicado.')).toBeTruthy()
    expect(((await screen.findByLabelText('Texto em Markdown')) as HTMLTextAreaElement).value).toContain('Restaurado.')
  })

  it('explains an edit conflict and reloads the newest version', async () => {
    let current: ContentItem = item
    const api = cmsApi({
      item,
      respond: (method, pathname) => {
        if (method === 'GET' && pathname === '/api/v1/admin/content/item') {
          return json(current)
        }
        if (method === 'PUT') {
          current = {
            ...item,
            latestVersionId: 7,
            open: version(7, { state: 'draft', body: lessonFile('Texto da outra pessoa.') }),
          }
          return json({ error: 'conflict', message: 'x', baseVersionId: 3, currentVersionId: 7 }, 409)
        }
        return undefined
      },
    })
    renderApp(open('lessons/batismo.md'), progress, [], { session: admin, handle: api.handle })

    const body = (await screen.findByLabelText('Texto em Markdown')) as HTMLTextAreaElement
    fireEvent.change(body, { target: { value: 'Meu texto.' } })
    fireEvent.click(screen.getByRole('button', { name: 'Salvar rascunho' }))

    const alert = await screen.findByRole('alert')
    expect(alert.textContent).toContain('Outra edição foi salva antes da sua')
    expect(alert.textContent).toContain('versão 3')
    expect(alert.textContent).toContain('a 7')
    expect((within(alert).getByLabelText('Seu texto não salvo') as HTMLTextAreaElement).value).toContain('Meu texto.')

    fireEvent.click(within(alert).getByRole('button', { name: 'Recarregar a versão mais nova' }))
    await waitFor(() =>
      expect(((screen.getByLabelText('Texto em Markdown') as HTMLTextAreaElement)).value).toContain('Texto da outra pessoa.'),
    )
    expect(screen.queryByText('Outra edição foi salva antes da sua')).toBeNull()
  })
})
