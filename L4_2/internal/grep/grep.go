package grep

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const EncodedSep = "\x1f"

type Flags struct {
	IgnoreCase  bool
	Invert      bool
	LineNumbers bool
}

type Line struct {
	Num  int
	Text string
}

func Compile(pattern string, ignoreCase bool) (*regexp.Regexp, error) {
	if pattern == "" {
		return nil, errors.New("pattern is required")
	}
	if ignoreCase {
		pattern = "(?i)" + pattern
	}
	return regexp.Compile(pattern)
}

func Match(re *regexp.Regexp, line string, invert bool) bool {
	matched := re.MatchString(line)
	if invert {
		return !matched
	}
	return matched
}

func Format(line string, lineNum int, withNum bool) string {
	if withNum {
		return fmt.Sprintf("%d:%s", lineNum, line)
	}
	return line
}

func EncodeLine(num int, text string) string {
	return strconv.Itoa(num) + EncodedSep + text
}

func DecodeLine(raw string) (int, string) {
	parts := strings.SplitN(raw, EncodedSep, 2)
	if len(parts) != 2 {
		return 0, raw
	}
	num, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, raw
	}
	return num, parts[1]
}

func FilterLines(lines []Line, re *regexp.Regexp, flags Flags) string {
	if len(lines) == 0 {
		return ""
	}
	var b strings.Builder
	for _, line := range lines {
		if Match(re, line.Text, flags.Invert) {
			b.WriteString(Format(line.Text, line.Num, flags.LineNumbers))
			b.WriteByte('\n')
		}
	}
	return b.String()
}
