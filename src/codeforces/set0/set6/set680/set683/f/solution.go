package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	fmt.Fprintln(writer, drive(reader))
}

func drive(reader *bufio.Reader) string {
	line, _ := reader.ReadString('\n')
	return solve(strings.TrimRight(line, "\r\n"))
}

func solve(s string) string {
	var buf []byte

	for i := 0; i < len(s); {
		if s[i] == ' ' || s[i] == '.' || s[i] == ',' {
			i++
			continue
		}

		// s[i] != ' '
		var upper bool
		if len(buf) > 0 {
			upper = buf[len(buf)-1] == '.'
			buf = append(buf, ' ')
		} else {
			upper = true
		}

		if upper {
			buf = append(buf, toUpper(s[i]))
			i++
		}
		for i < len(s) && (s[i] != ' ' && s[i] != '.' && s[i] != ',') {
			buf = append(buf, toLower(s[i]))
			i++
		}
		for i < len(s) && s[i] == ' ' {
			i++
		}

		if i < len(s) && (s[i] == '.' || s[i] == ',') {
			buf = append(buf, s[i])
			i++
		}
	}

	if len(buf) == 0 {
		return strings.TrimSpace(s)
	}

	return string(buf)
}

func toUpper(x byte) byte {
	if x >= 'a' && x <= 'z' {
		return byte(x - 'a' + 'A')
	}
	return x
}

func toLower(x byte) byte {
	if x >= 'A' && x <= 'Z' {
		return byte(x - 'A' + 'a')
	}
	return x
}
