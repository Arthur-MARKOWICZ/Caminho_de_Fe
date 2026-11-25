import type { Quiz } from '@/lib/api'

// optionLetter is the letter shown beside an option: V/F for true/false
// questions, A, B, C… otherwise (by position).
export function optionLetter(
  question: Quiz['questions'][number],
  optionId: string,
  index: number,
): string {
  if (question.type === 'true_false') {
    if (optionId === 'true') return 'V'
    if (optionId === 'false') return 'F'
  }
  return String.fromCharCode(65 + index)
}
