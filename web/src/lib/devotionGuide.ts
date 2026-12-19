import type { Devotion, DevotionStep, Mystery, MysteryGroup } from '@/lib/api'

// One position of the guide: a single prayer repetition or an instruction.
// Android has the same function (DevotionGuide.kt) tested on the same example.
export type GuidePosition = {
  section: 'opening' | 'decade' | 'closing'
  step: DevotionStep
  // 1-based repetition of the prayer inside the step, and how many there are.
  repetition: number
  repetitions: number
  // The mystery of a decade position; undefined in the opening and closing.
  mystery?: Mystery
  label: string
}

function stepLabel(step: DevotionStep, repetition: number): string {
  if (!step.prayer) return 'Instrução'
  return step.times > 1 ? `${step.prayer.title} ${repetition} de ${step.times}` : step.prayer.title
}

function positionsOf(
  steps: DevotionStep[],
  section: GuidePosition['section'],
  prefix: string,
  mystery?: Mystery,
): GuidePosition[] {
  return steps.flatMap((step) =>
    Array.from({ length: step.prayer ? step.times : 1 }, (_, i) => ({
      section,
      step,
      repetition: i + 1,
      repetitions: step.prayer ? step.times : 1,
      mystery,
      label: `${prefix}, ${stepLabel(step, i + 1)}`,
    })),
  )
}

// flattenDevotion turns a devotion and a group into the ordered positions of
// the guide: the opening, the decade once per mystery of the group (a missing
// group has no decades), then the closing. A repeated prayer is one position
// per repetition.
export function flattenDevotion(devotion: Devotion, group?: MysteryGroup): GuidePosition[] {
  const mysteries = group?.mysteries ?? []
  return [
    ...positionsOf(devotion.opening, 'opening', 'Abertura'),
    ...mysteries.flatMap((mystery, i) =>
      positionsOf(devotion.decade, 'decade', `Dezena ${i + 1} de ${mysteries.length}`, mystery),
    ),
    ...positionsOf(devotion.closing, 'closing', 'Encerramento'),
  ]
}

// groupOfWeekday returns the group whose weekdays include day (0 Sunday to 6
// Saturday), or undefined when none does.
export function groupOfWeekday(groups: MysteryGroup[], day: number): MysteryGroup | undefined {
  return groups.find((group) => group.weekdays.includes(day))
}
