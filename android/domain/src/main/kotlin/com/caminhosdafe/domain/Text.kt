package com.caminhosdafe.domain

import java.text.Normalizer

// Port de web/src/lib/search.ts e web/src/lib/century.ts.

/** Minúsculas sem acentos: "espirito" casa "Espírito". */
fun normalizeText(text: String): String = Normalizer.normalize(text, Normalizer.Form.NFD).replace(Regex("\\p{M}"), "").lowercase()

/** Toda palavra da busca aparece em algum campo; busca vazia casa tudo. */
fun matchesQuery(query: String, vararg fields: String): Boolean {
    val words = normalizeText(query).split(Regex("\\s+")).filter { it.isNotEmpty() }
    if (words.isEmpty()) return true
    val haystack = fields.joinToString("\n") { normalizeText(it) }
    return words.all { haystack.contains(it) }
}

/** Tira a sintaxe Markdown para a busca não casar alvos de link nem marcas. */
fun markdownText(markdown: String): String = markdown
    .replace(Regex("!\\[([^\\]]*)\\]\\([^)]*\\)"), "$1")
    .replace(Regex("\\[([^\\]]*)\\]\\([^)]*\\)"), "$1")
    .replace(Regex("<[^>]+>"), " ")
    .replace(Regex("[*_`#>~]"), "")

/** Primeira frase do primeiro parágrafo; "c. 4 a.C." e "§1322." não cortam o texto. */
fun firstSentence(markdown: String): String {
    val paragraph = markdownText(markdown).trim().split(Regex("\\n\\s*\\n")).first()
    val flat = paragraph.replace(Regex("\\s+"), " ").trim()
    val end = Regex("[.!?…](?=\\s+[\"“(«]?\\p{Lu})").find(flat)?.range?.first ?: return flat
    return flat.substring(0, end + 1)
}

/** Letra do índice: primeira letra sem acento em maiúscula; o resto vai em "#". */
fun initialLetter(word: String): Char {
    val c = normalizeText(word.trim()).firstOrNull()?.uppercaseChar() ?: return '#'
    return if (c in 'A'..'Z') c else '#'
}

fun <T> groupByLetter(items: List<T>, word: (T) -> String): List<Pair<Char, List<T>>> {
    val out = linkedMapOf<Char, MutableList<T>>()
    for (item in items) out.getOrPut(initialLetter(word(item))) { mutableListOf() } += item
    return out.map { it.key to it.value }
}

fun toRoman(n: Int): String {
    var rest = n
    val sb = StringBuilder()
    for ((value, digits) in listOf(1000 to "M", 900 to "CM", 500 to "D", 400 to "CD", 100 to "C", 90 to "XC", 50 to "L", 40 to "XL", 10 to "X", 9 to "IX", 5 to "V", 4 to "IV", 1 to "I")) {
        while (rest >= value) { sb.append(digits); rest -= value }
    }
    return sb.toString()
}

/** Século do ano inicial: não há ano zero (1..100 é o século I; -1..-100 é o I a.C.). */
data class Century(val number: Int, val beforeChrist: Boolean) {
    val label get() = "Século ${toRoman(number)}${if (beforeChrist) " a.C." else ""}"
}

fun centuryOf(year: Int) = Century((kotlin.math.abs(year) + 99) / 100, year < 0)

/** Agrupa eventos consecutivos pelo século, sem reordenar. */
fun groupByCentury(events: List<TimelineItem>): List<Pair<Century, List<TimelineItem>>> {
    val groups = mutableListOf<Pair<Century, MutableList<TimelineItem>>>()
    for (e in events) {
        val c = centuryOf(e.year)
        if (groups.lastOrNull()?.first == c) groups.last().second += e else groups += c to mutableListOf(e)
    }
    return groups
}
