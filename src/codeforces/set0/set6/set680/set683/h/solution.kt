fun main() {
    val lines = System.`in`.bufferedReader().readLines()
    val days = lines[0].substringAfter(' ').toLong()
    val next = lines[1].split(' ').map { it.toInt() - 1 }.toIntArray()
    println(solve(days, next).joinToString(" "))
}

private fun solve(days: Long, next: IntArray): IntArray {
    val seen = BooleanArray(next.size)
    val holder = IntArray(next.size)
    next.indices.asSequence()
        .filter { !seen[it] }
        .forEach { start -> place(cycle(start, next, seen), days, holder) }
    return holder
}

private fun cycle(start: Int, next: IntArray, seen: BooleanArray): List<Int> =
    generateSequence(start) { next[it] }
        .takeWhile { !seen[it] }
        .onEach { seen[it] = true }
        .toList()

private fun place(ring: List<Int>, days: Long, holder: IntArray) {
    val shift = ring.size - (days % ring.size).toInt()
    ring.forEachIndexed { index, pupil ->
        holder[pupil] = ring[(index + shift) % ring.size] + 1
    }
}
