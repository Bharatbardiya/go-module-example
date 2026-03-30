package color

import (
	"fmt"
	"strconv"
	"strings"
)

type Color struct {
	Value int
}

var (
	// Black is for black color
	Black   = Color{Value: 30}
	Red     = Color{Value: 31}
	Green   = Color{Value: 32}
	Yellow  = Color{Value: 33}
	Blue    = Color{Value: 34}
	Magenta = Color{Value: 35}
	Cyna    = Color{Value: 36}
	White   = Color{Value: 37}

	Bold      = Color{Value: 1}
	UnderLine = Color{Value: 4}
)

func Text(text string, colors ...Color) string {
	strNums := make([]string, len(colors))
	for i, c := range colors {
		strNums[i] = strconv.Itoa(c.Value)
	}
	return fmt.Sprintf("\033[%sm%s\033[0m", strings.Join(strNums, ";"), text)
}
