fun main() {
    val line = System.`in`.bufferedReader().readLine().orEmpty().trimEnd('\r')
    println(solve(line))
}

private fun solve(s: String): String {
    val buf = buildString {
        var i = 0
        while (i < s.length) {
            if (s[i] == ' ' || s[i] == '.' || s[i] == ',') {
                i++
                continue
            }
            val upper = if (isNotEmpty()) {
                val cap = last() == '.'
                append(' ')
                cap
            } else {
                true
            }
            if (upper) {
                append(s[i].asUpper())
                i++
            }
            while (i < s.length && s[i] != ' ' && s[i] != '.' && s[i] != ',') {
                append(s[i].asLower())
                i++
            }
            while (i < s.length && s[i] == ' ') i++
            if (i < s.length && (s[i] == '.' || s[i] == ',')) {
                append(s[i])
                i++
            }
        }
    }
    return buf.ifEmpty { s.trim() }
}

private fun Char.asUpper(): Char = if (this in 'a'..'z') this - ('a' - 'A') else this

private fun Char.asLower(): Char = if (this in 'A'..'Z') this + ('a' - 'A') else this
