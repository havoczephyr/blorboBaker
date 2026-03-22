const TEMP_RE = /\{(\d+(?:\.\d+)?)(C|F)\}/g

export function expandTemps(text) {
  return text.replace(TEMP_RE, (_, num, unit) => {
    const n = parseFloat(num)
    if (unit === 'C') {
      return `${n}°C (${Math.round(n * 9 / 5 + 32)}°F)`
    } else {
      return `${n}°F (${Math.round((n - 32) * 5 / 9)}°C)`
    }
  })
}

const FRACTION_MAP = {
  '1/2': '½', '1/3': '⅓', '2/3': '⅔',
  '1/4': '¼', '3/4': '¾',
  '1/8': '⅛', '3/8': '⅜', '5/8': '⅝', '7/8': '⅞',
}
// Lookbehind/ahead prevent matching digits like 21/2 or 1/200
const FRACTION_RE = /(?<!\d)(1\/2|2\/3|1\/3|3\/4|1\/4|1\/8|3\/8|5\/8|7\/8)(?!\d)/g

export function expandFractions(text) {
  return text.replace(FRACTION_RE, (_, f) => FRACTION_MAP[f] ?? f)
}
