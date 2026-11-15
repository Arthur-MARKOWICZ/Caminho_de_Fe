// Century of a start year. Negative years are before Christ and there is no
// year zero: 1..100 is century I, -1..-100 is century I a.C.
export type Century = { number: number; beforeChrist: boolean }

export function centuryOf(year: number): Century {
  return { number: Math.ceil(Math.abs(year) / 100), beforeChrist: year < 0 }
}

export function centuryKey(century: Century): string {
  return `${century.beforeChrist ? '-' : ''}${century.number}`
}

export function centuryLabel(century: Century): string {
  return `Século ${toRoman(century.number)}${century.beforeChrist ? ' a.C.' : ''}`
}

const romanDigits: [number, string][] = [
  [1000, 'M'],
  [900, 'CM'],
  [500, 'D'],
  [400, 'CD'],
  [100, 'C'],
  [90, 'XC'],
  [50, 'L'],
  [40, 'XL'],
  [10, 'X'],
  [9, 'IX'],
  [5, 'V'],
  [4, 'IV'],
  [1, 'I'],
]

export function toRoman(n: number): string {
  let rest = n
  let out = ''
  for (const [value, digits] of romanDigits) {
    while (rest >= value) {
      out += digits
      rest -= value
    }
  }
  return out
}
