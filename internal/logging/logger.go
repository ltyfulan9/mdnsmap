package logging

import (
	"fmt"
	"io"
)

type Logger struct {
	Verbose bool
	Out     io.Writer
}

func (l Logger) Debugf(format string, args ...any) {
	if l.Verbose && l.Out != nil {
		fmt.Fprintf(l.Out, "[debug] "+format+"\n", args...)
	}
}
