import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'

import { EditorialBlock } from '@/components/EditorialBlock'
import type { Editorial } from '@/lib/api'

afterEach(cleanup)

const complete: Editorial = {
  nature: 'historica',
  references: [
    { kind: 'biblia', citation: 'Mt 28,19' },
    { kind: 'catecismo', citation: '§1213', url: 'https://www.vatican.va/cic' },
  ],
  editor: 'Equipe editorial',
  theme: 'Sacramentos',
  publishedOn: '2026-05-01',
  lastReviewedOn: '2026-06-10',
  status: 'published',
}

describe('EditorialBlock', () => {
  it('shows nature, dates, editor and grouped references', () => {
    render(<EditorialBlock editorial={complete} />)
    expect(screen.getByText('Histórica')).toBeTruthy()
    expect(screen.getByText('01/05/2026')).toBeTruthy()
    expect(screen.getByText('10/06/2026')).toBeTruthy()
    expect(screen.getByText('Equipe editorial')).toBeTruthy()

    const groups = screen.getAllByText(/^(Catecismo|Bíblia)$/).map((el) => el.textContent)
    expect(groups).toEqual(['Catecismo', 'Bíblia'])
  })

  it('renders a reference with URL as an external link', () => {
    render(<EditorialBlock editorial={complete} />)
    const link = screen.getByRole('link', { name: '§1213' })
    expect(link.getAttribute('href')).toBe('https://www.vatican.va/cic')
    expect(link.getAttribute('target')).toBe('_blank')
    expect(link.getAttribute('rel')).toBe('noopener noreferrer')
    expect(screen.queryByRole('link', { name: 'Mt 28,19' })).toBeNull()
  })

  it('omits absent fields and never shows the status', () => {
    render(
      <EditorialBlock editorial={{ nature: 'interpretativa', references: [], status: 'draft' }} />,
    )
    expect(screen.getByText('Interpretativa')).toBeTruthy()
    expect(screen.queryByText(/Publicado em|Revisado em|Responsável|Referências/)).toBeNull()
    expect(screen.queryByText(/rascunho|draft|publicado$/i)).toBeNull()
  })

  it('details variant leaves the nature out and titles the sources "Fontes"', () => {
    render(<EditorialBlock editorial={complete} variant="details" sourcesId="fontes" />)
    expect(screen.queryByText('Histórica')).toBeNull()
    expect(screen.getByRole('heading', { name: 'Fontes' }).id).toBe('fontes')
    expect(screen.getByText('10/06/2026')).toBeTruthy()
    expect(screen.getByRole('link', { name: '§1213' }).textContent).toContain('↗')
  })

  it('details variant renders nothing without sources or dates', () => {
    const { container } = render(
      <EditorialBlock
        editorial={{ nature: 'historica', references: [], status: 'draft' }}
        variant="details"
      />,
    )
    expect(container.innerHTML).toBe('')
  })
})
