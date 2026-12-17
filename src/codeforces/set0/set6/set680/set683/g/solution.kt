fun main() {
    println(solve(System.`in`.bufferedReader().readLine()))
}

private fun solve(raw: String): String {
    val body = raw.drop(2)
    val fixed = body.takeWhile { it != '(' }
    val period = body.drop(fixed.length + 1).takeWhile { it != ')' }
    val a = fixed.toDecimal()
    val b = period.toDecimal()
    val w = pow10(fixed.length)
    if (b == 0L) {
        val g = gcd(a, w)
        return "${a / g}/${w / g}"
    }
    val scale = pow10(period.length) - 1
    val numerator = a * scale + b
    val denominator = w * scale
    val g = gcd(numerator, denominator)
    return "${numerator / g}/${denominator / g}"
}

private fun String.toDecimal(): Long = if (isEmpty()) 0L else toLong()

private tailrec fun pow10(exp: Int, acc: Long = 1L): Long =
    if (exp == 0) acc else pow10(exp - 1, acc * 10)

private tailrec fun gcd(a: Long, b: Long): Long = if (b == 0L) a else gcd(b, a % b)
