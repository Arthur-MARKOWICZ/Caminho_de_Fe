import { cleanup, fireEvent, screen, within } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { DevotionGuide } from '@/components/DevotionGuide'
import type { DevotionList } from '@/lib/api'
import { example } from '@/test/devotionExample'
import { progressWith, renderApp } from '@/test/renderApp'
import { render } from '@testing-library/react'
import { MemoryRouter } from 'react-router'

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.useRealTimers()
  document.title = ''
})

const empty = progressWith([])

const list: DevotionList = {
  devotions: [
    { id: 'angelus', title: 'Ângelus', summary: 'Resumo do Ângelus.', nature: 'doutrinaria' },
    { id: 'exemplo', title: 'Exemplo', summary: 'Resumo.', nature: 'interpretativa' },
  ],
}

function renderDevotions(path = '/devocoes', data: DevotionList = list) {
  return renderApp(path, empty, [], { devotions: data, devotionDetails: [example] })
}

function renderGuide(day: number) {
  // 2026-12-13 is a Sunday.
  return render(
    <MemoryRouter>
      <DevotionGuide devotion={example} today={new Date(2026, 11, 13 + day)} />
    </MemoryRouter>,
  )
}

const position = () => document.querySelector('[aria-live] p')!.textContent

describe('devotions page', () => {
  it('lists devotions in the API order with summary and link', async () => {
    renderDevotions()
    const link = await screen.findByRole('link', { name: 'Exemplo' })
    expect(link.getAttribute('href')).toBe('/devocoes/exemplo')
    const rows = within(screen.getByRole('list', { name: 'Devoções' })).getAllByRole('listitem')
    expect(rows.map((r) => within(r).getAllByRole('link')[0].textContent)).toEqual(['Ângelus', 'Exemplo'])
    expect(rows[0].textContent).toContain('Resumo do Ângelus.')
    expect(document.title).toBe('Devoções · Caminhos da Fé')
  })

  it('says when there are no devotions', async () => {
    renderDevotions('/devocoes', { devotions: [] })
    expect(await screen.findByText('Nenhuma devoção ainda.')).toBeTruthy()
  })

  it('is reachable from the header', async () => {
    renderDevotions('/santos')
    const link = await screen.findByRole('link', { name: 'Devoções' })
    expect(link.getAttribute('href')).toBe('/devocoes')
    fireEvent.click(link)
    expect(await screen.findByRole('heading', { level: 1, name: 'Devoções' })).toBeTruthy()
  })
})

describe('devotion page', () => {
  it('shows title, explanation, guide and the editorial block, without favorite, report or XP', async () => {
    renderDevotions()
    fireEvent.click(await screen.findByRole('link', { name: 'Exemplo' }))
    expect(await screen.findByRole('heading', { level: 1, name: 'Exemplo' })).toBeTruthy()
    expect(screen.getByText('Explicação.')).toBeTruthy()
    expect(screen.getByRole('heading', { name: 'Rezar passo a passo' })).toBeTruthy()
    expect(screen.getByRole('link', { name: /Voltar às devoções/ }).getAttribute('href')).toBe('/devocoes')
    expect(document.title).toBe('Exemplo · Devoções · Caminhos da Fé')
    expect(screen.queryByRole('button', { name: /Favoritar|favorito/i })).toBeNull()
    expect(screen.queryByText(/Reportar um problema/)).toBeNull()
    expect(screen.queryByText(/XP/)).toBeNull()
  })

  it('shows not-found with a link back for an unknown devotion', async () => {
    renderDevotions('/devocoes/inexistente')
    expect(await screen.findByText('Devoção não encontrada.')).toBeTruthy()
    expect(screen.getByRole('link', { name: /Voltar às devoções/ }).getAttribute('href')).toBe('/devocoes')
  })

  it('writes nothing to storage', async () => {
    const setItem = vi.spyOn(Storage.prototype, 'setItem')
    renderDevotions('/devocoes/exemplo')
    fireEvent.click(await screen.findByRole('button', { name: 'Avançar' }))
    expect(setItem).not.toHaveBeenCalled()
    setItem.mockRestore()
  })
})

describe('devotion guide', () => {
  it('preselects the group of the weekday for each day', () => {
    const expected = ['Grupo 1', 'Grupo 1', 'Grupo 1', 'Grupo 1', 'Grupo 2', 'Grupo 1', 'Grupo 1']
    // Days without a group (0, 2, 3, 5) fall back to the first group.
    ;[0, 1, 2, 3, 4, 5, 6].forEach((day, i) => {
      renderGuide(day)
      const checked = screen.getAllByRole('radio').find((r) => (r as HTMLInputElement).checked)!
      expect(checked.closest('label')!.textContent).toContain(expected[i])
      cleanup()
    })
  })

  it('marks the group of today', () => {
    renderGuide(4)
    expect(screen.getByText('(de hoje)').closest('label')!.textContent).toContain('Grupo 2')
  })

  it('advances, shows the mystery title and reference and goes back', () => {
    renderGuide(1)
    expect(position()).toContain('Abertura, Pai-Nosso')
    expect((screen.getByRole('button', { name: 'Voltar' }) as HTMLButtonElement).disabled).toBe(true)
    fireEvent.click(screen.getByRole('button', { name: 'Avançar' }))
    expect(position()).toContain('Abertura, Ave-Maria 1 de 3')
    for (let i = 0; i < 3; i++) fireEvent.click(screen.getByRole('button', { name: 'Avançar' }))
    expect(position()).toContain('Dezena 1 de 2, Instrução')
    expect(screen.getByText('M1')).toBeTruthy()
    expect(screen.getByText('Lc 1,26-38')).toBeTruthy()
    expect(screen.queryByText('Medita 1.')).toBeNull()
    expect(screen.getByText('Anuncie o mistério.')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Voltar' }))
    expect(position()).toContain('Abertura, Ave-Maria 3 de 3')
    expect((screen.getByRole('button', { name: 'Voltar' }) as HTMLButtonElement).disabled).toBe(false)
  })

  it('advances through a decade: ten Ave-Marias, then the Glória, then the next mystery', () => {
    const ave = { prayer: { id: 'ave-maria', title: 'Ave-Maria', bodyMarkdown: 'Ave.' }, times: 10 }
    const gloria = { prayer: { id: 'gloria', title: 'Glória', bodyMarkdown: 'Glória.' }, times: 1 }
    const tenAves = { ...example, decade: [ave, gloria] }
    render(
      <MemoryRouter>
        <DevotionGuide devotion={tenAves} today={new Date(2026, 11, 14)} />
      </MemoryRouter>,
    )
    const next = () => fireEvent.click(screen.getByRole('button', { name: 'Avançar' }))
    for (let i = 0; i < 4; i++) next() // opening: Pai-Nosso and three Ave-Marias
    expect(position()).toContain('Dezena 1 de 2, Ave-Maria 1 de 10')
    expect(screen.getByText('M1')).toBeTruthy()
    for (let i = 0; i < 10; i++) next() // past the ten Ave-Marias
    expect(position()).toContain('Dezena 1 de 2, Glória')
    next()
    expect(position()).toContain('Dezena 2 de 2, Ave-Maria 1 de 10')
    expect(screen.getByText('M2')).toBeTruthy()
    expect(screen.getByText('Lc 1,39-56')).toBeTruthy()
  })

  it('announces position and step in a polite live region, and links the prayer page', () => {
    renderGuide(1)
    const live = document.querySelector('[aria-live]')!
    expect(live.getAttribute('aria-live')).toBe('polite')
    expect(live.textContent).toContain('Passo 1 de 13')
    expect(within(live as HTMLElement).getByText('Texto de Pai-Nosso.')).toBeTruthy()
    expect(within(live as HTMLElement).getByRole('link', { name: 'Abrir a página da oração' }).getAttribute('href')).toBe('/oracoes/pai-nosso')
  })

  it('disables Avançar on the last step and offers Recomeçar', () => {
    renderGuide(1)
    for (let i = 0; i < 12; i++) fireEvent.click(screen.getByRole('button', { name: 'Avançar' }))
    expect(position()).toContain('Encerramento, Salve Rainha')
    expect((screen.getByRole('button', { name: 'Avançar' }) as HTMLButtonElement).disabled).toBe(true)
    fireEvent.click(screen.getByRole('button', { name: 'Recomeçar' }))
    expect(position()).toContain('Abertura, Pai-Nosso')
    expect(screen.queryByRole('button', { name: 'Recomeçar' })).toBeNull()
  })

  it('restarts at the opening when the group changes', () => {
    renderGuide(1)
    for (let i = 0; i < 6; i++) fireEvent.click(screen.getByRole('button', { name: 'Avançar' }))
    fireEvent.click(screen.getByRole('radio', { name: /Grupo 2/ }))
    expect(position()).toContain('Abertura, Pai-Nosso')
    for (let i = 0; i < 4; i++) fireEvent.click(screen.getByRole('button', { name: 'Avançar' }))
    // Grupo 2 has no mysteries: the opening is followed by the closing.
    expect(position()).toContain('Encerramento, Salve Rainha')
  })
})
