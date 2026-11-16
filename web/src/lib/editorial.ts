import type { Editorial, Reference } from '@/lib/api'

type Nature = Editorial['nature']
type ReferenceKind = Reference['kind']

export const natureLabels: Record<Nature, string> = {
  doutrinaria: 'Doutrinária',
  historica: 'Histórica',
  interpretativa: 'Interpretativa',
}

// Source hierarchy of the editorial policy: Catecismo first.
export const referenceKindOrder: ReferenceKind[] = [
  'catecismo',
  'biblia',
  'concilio',
  'magisterio',
  'outra',
]

export const referenceKindLabels: Record<ReferenceKind, string> = {
  catecismo: 'Catecismo',
  biblia: 'Bíblia',
  concilio: 'Concílio',
  magisterio: 'Magistério',
  outra: 'Outras',
}

export type ReferenceGroup = {
  kind: ReferenceKind
  label: string
  references: Reference[]
}

// groupReferences groups references by kind in hierarchy order, keeping the
// package order inside each group and leaving out empty groups.
export function groupReferences(references: Reference[]): ReferenceGroup[] {
  return referenceKindOrder
    .map((kind) => ({
      kind,
      label: referenceKindLabels[kind],
      references: references.filter((ref) => ref.kind === kind),
    }))
    .filter((group) => group.references.length > 0)
}

// formatEditorialDate renders AAAA-MM-DD as DD/MM/AAAA without time zone shifts.
export function formatEditorialDate(date: string): string {
  const [year, month, day] = date.split('-')
  return `${day}/${month}/${year}`
}
