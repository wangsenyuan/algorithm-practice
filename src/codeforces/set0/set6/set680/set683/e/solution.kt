fun main() {
    val input = System.`in`.bufferedReader()
    input.readLine()
    val ahead = input.readLine().split(' ').map { it.toInt() }.toIntArray()
    println(solve(ahead).joinToString(" "))
}

private fun solve(ahead: IntArray): IntArray =
    IntArray(ahead.size) {
        val pos = ahead.indexOf(0)
        (0..pos).forEach { index -> ahead[index]-- }
        pos + 1
    }
