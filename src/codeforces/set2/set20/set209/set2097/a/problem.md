# A. Sports Betting

[Problem link](https://codeforces.com/problemset/problem/2097/A)

**Contest:** [Codeforces Round 1018 (Div. 1)](https://codeforces.com/contest/2097)

time limit per test: 2 seconds

memory limit per test: 256 megabytes

## Problem

Every day, a flight from St. Petersburg to Minsk boards either by bus or by
telescopic jet bridge. Vadim made a bet with each of `n` students on day `a_i`.
For each student, he predicts how boarding will happen on both days `a_i+1`
and `a_i+2`.

Vadim does not know the actual boarding methods in advance, but wants to choose
predictions that guarantee he wins at least one student's bet. Determine
whether such a strategy exists.

It is Vadim who chooses each student's prediction. The students do not choose
their own predictions, and the actual boarding methods are not under Vadim's
control. He must assign predictions in advance so that whatever the actual
boarding methods are, at least one student's two-day prediction is correct.

## Constraints

- `1 <= t <= 10^4`
- `1 <= n <= 10^5`
- `1 <= a_i <= 10^9`
- The sum of `n` over all test cases does not exceed `10^5`

## Input

The first line contains `t`, the number of test cases.

Each test case consists of:
- An integer `n`, the number of students.
- `n` integers `a_1, ..., a_n`, the days on which the bets were made.

## Output

For each test case, print `Yes` if Vadim can guarantee winning at least one
bet, or `No` otherwise. The answer is case-insensitive.

## Sample

```text
Input
5
4
1 1 1 1
3
2 2 2
5
2 4 3 2 4
8
6 3 1 1 5 1 2 6
1
1000000000

Output
Yes
No
Yes
No
No
```

## Solution

Encode bus boarding as `0` and jet-bridge boarding as `1`. The actual boarding
methods form a binary sequence. A bet made on day `a` concerns the adjacent
pair of days `(a+1, a+2)`, so Vadim chooses one of four patterns for that bet:
`00`, `01`, `10`, or `11`.

The question is whether Vadim can choose one pattern for every student so
that **every possible actual boarding sequence matches at least one chosen
pattern**. Predictions are choices made by Vadim; the guarantee must hold
against all possible real outcomes.

### When a guarantee is possible

There are two sufficient configurations.

1. **At least four students bet on the same day.** Assign the four patterns
   `00`, `01`, `10`, and `11` to four of them. Whatever happens on those two
   days, one student has predicted that exact pair.

2. **Two distinct bet days `p < q` each have at least two students, and every
   date from `p` through `q` has at least one student.** Choose any two
   students at each endpoint and one student on every intermediate date.
   Assign predictions as follows:

   - At day `p`, predict `00` and `10`. Both patterns end in `0`, so one of
     these students wins if day `p+2` has outcome `0`.
   - At day `q`, predict `10` and `11`. Both patterns start with `1`, so one
     of these students wins if day `q+1` has outcome `1`.
   - At each intermediate bet day, predict `10`.

   If neither endpoint group wins, day `p+2` must be `1` and day `q+1` must
   be `0`. Any binary sequence that starts with `1` and ends with `0` has an
   adjacent `10` somewhere along the way. That adjacent pair corresponds to
   one of the intermediate bet days, whose student predicted `10`. Thus
   someone wins in this case too. If `q = p+1`, the two endpoint conditions
   cannot both fail because they refer to the same day.

For example, the third sample has two bets on day `2`, one on day `3`, and
two on day `4`. The endpoint predictions cover the cases where day `4` is
`0` or day `5` is `1`; if neither applies, days `4` and `5` are `10`, matching
the prediction made on day `3`.

### Why these are the only possibilities

Sort the distinct bet days and split them into maximal runs of consecutive
dates. Predictions from separate runs concern disjoint pairs of days, so an
actual outcome can be chosen independently to avoid the predictions in each
run.

Suppose no day has four or more bets, and each consecutive run has at most
one day with multiple bets. On every singly-bet day, at most one of the four
possible pairs is predicted. Therefore:

- For either outcome on the first day of such a pair, there is at least one
  next-day outcome that avoids the prediction.
- For either outcome on its second day, there is at least one previous-day
  outcome that avoids the prediction.

At the one multiply-bet day in a run, there are at most three students, so at
least one of the four pairs is not predicted. The singly-bet days before it
can be chosen to reach the first bit of that unpredicted pair; after choosing
that pair, the singly-bet days after it can be extended while avoiding each
prediction. If the run has no multiply-bet day, choose an avoiding outcome
successively through all its singly-bet days.

Thus, if neither sufficient configuration exists, there is an actual
boarding sequence in which every student loses. Vadim cannot guarantee a
win.

### Implementation

Sort the bet days and group equal values to get the frequency of each day.
Return `Yes` if any frequency is at least four. Otherwise scan each run of
consecutive distinct days and count how many dates in that run have frequency
at least two. Return `Yes` as soon as this count reaches two; if no run does,
return `No`.

Sorting takes `O(n log n)` time, and grouping and scanning take `O(n)` time.
The additional space is `O(n)`.

