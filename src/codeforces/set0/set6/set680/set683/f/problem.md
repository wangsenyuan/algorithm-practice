Correct the spacing and capitalization of a string made of Latin letters, spaces, dots, and commas.

The result has no leading space. Consecutive words are separated by exactly one space. A dot or comma sits immediately after a letter. If a word follows that mark, exactly one space comes after it; otherwise the mark ends the string. Every letter is lowercase, except the first letter of each sentence. A sentence starts at the first word, and again at the first word after a dot.

There is at least one letter between punctuation marks, and at least one letter before the first mark. The string contains at least one non-space character.

## Input

One non-empty line of length at most 255.

## Output

The corrected line.

## Examples

### Example 1

**Input:**
```
  hello ,i AM veRy GooD.Boris
```

**Output:**
```
Hello, i am very good. Boris
```

### Example 2

**Input:**
```
       a. b,   C  .   
```

**Output:**
```
A. B, c.
```
