import type { Devotion, DevotionStep } from '@/lib/api'

const prayer = (id: string, title: string, times = 1): DevotionStep => ({
  prayer: { id, title, bodyMarkdown: `Texto de ${title}.` },
  times,
})

// The same example is used by DevotionGuideTest.kt on Android.
export const example: Devotion = {
  id: 'exemplo',
  title: 'Exemplo',
  summary: 'Resumo.',
  bodyMarkdown: 'Explicação.',
  opening: [prayer('pai-nosso', 'Pai-Nosso'), prayer('ave-maria', 'Ave-Maria', 3)],
  decade: [
    { instruction: 'Anuncie o mistério.', times: 1 },
    prayer('ave-maria', 'Ave-Maria', 2),
    prayer('gloria', 'Glória'),
  ],
  closing: [prayer('salve-rainha', 'Salve Rainha')],
  groups: [
    {
      id: 'g1',
      name: 'Grupo 1',
      weekdays: [1, 6],
      mysteries: [
        { title: 'M1', reference: 'Lc 1,26-38' },
        { title: 'M2', reference: 'Lc 1,39-56' },
      ],
    },
    { id: 'g2', name: 'Grupo 2', weekdays: [4], mysteries: [] },
  ],
  editorial: { nature: 'interpretativa', references: [], status: 'draft' },
}
