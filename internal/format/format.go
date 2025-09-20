package format

import (
	"fmt"
	"strings"

	"github.com/eragon-mdi/prime-numbers-cli/internal/metrics"
	setupval "github.com/eragon-mdi/prime-numbers-cli/internal/setup/validate"
)

const (
	numWidth   = 12
	labelWidth = 25
)

func Fmt[Type *metrics.Metrics | *setupval.ValidSetup](t Type) string {
	switch v := any(t).(type) {
	case *metrics.Metrics:
		return fmt.Sprintf(
			"%s\n%-*s | %*d\n%-*s | %*d\n%-*s | %*d\n%-*s | %*d",
			fmtHeader(" METRICS "),
			labelWidth, "All range length", numWidth, v.RangeLen,
			labelWidth, "Started check count", numWidth, v.CountStarted,
			labelWidth, "Finished check count", numWidth, v.CountFinished,
			labelWidth, "Finded primaries count", numWidth, v.CoutFindedPrimaries,
		)
	case *setupval.ValidSetup:
		var sb strings.Builder
		sb.WriteString(fmtHeader("SETUP") + "\n")
		fmt.Fprintf(&sb, "Output file path : %s\n", v.OutFilePath)
		fmt.Fprintf(&sb, "Calc timeout     : %d sec\n", v.CalcTimeout)
		fmt.Fprintf(&sb, "Num CPU workers  : %d\n", v.NumCPU)

		if len(v.Ranges) > 0 {
			sb.WriteString("Ranges:\n")
			for i, r := range v.Ranges {
				fmt.Fprintf(&sb, "  %2d) %d : %d\n", i+1, r.Left, r.Right)
			}
		} else {
			sb.WriteString("Ranges           : (none)\n")
		}

		return sb.String()

	default:
		return "format.Fmt: bad type"
	}
}

func fmtHeader(title string) string {
	totalWidth := labelWidth + 3 + numWidth

	side := (totalWidth-len(title))/2 - 1
	return strings.Repeat("=", side) + title + strings.Repeat("=", totalWidth-len(title)-side)
}
