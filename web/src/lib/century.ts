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
  return `Século ${centuryNumeral(century)}`
}

// centuryNumeral is the short label of a century: "IV", "I a.C.".
export function centuryNumeral(century: Century): string {
  return `${toRoman(century.number)}${century.beforeChrist ? ' a.C.' : ''}`
}

// centuryAnchor is the fragment id of a century's group: "seculo-iv",
// "seculo-i-ac".
export function centuryAnchor(century: Century): string {
  return `seculo-${toRoman(century.number).toLowerCase()}${century.beforeChrist ? '-ac' : ''}`
}

export type CenturyGroup<T> = { key: string; century: Century; events: T[] }

// groupByCentury groups consecutive events by the century of their start
// year. It keeps the given (chronological) order and never reorders.
export function groupByCentury<T extends { year: number }>(events: T[]): CenturyGroup<T>[] {
  const groups: CenturyGroup<T>[] = []
  for (const event of events) {
    const century = centuryOf(event.year)
    const key = centuryKey(century)
    const last = groups.at(-1)
    if (last && last.key === key) {
      last.events.push(event)
    } else {
      groups.push({ key, century, events: [event] })
    }
  }
  return groups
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
