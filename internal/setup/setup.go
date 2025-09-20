package setup

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/eragon-mdi/prime-numbers-cli/internal/config"
)

// ------------------------------------------------------------
// mv to internal pkg "setup"
type Setup struct {
	OutFilePath string
	CalcTimeout int
	Ranges      []string

	NumCPU     int
	UnsafeMode bool
}

func GetSetupFromArgs(cfg *config.Config) Setup {
	for i, arg := range os.Args {
		if strings.HasPrefix(arg, "--") && len(arg) > 2 {
			os.Args[i] = "-" + strings.TrimPrefix(arg, "--")
		}
	}

	oFilePath := flag.String(
		cfg.Flags.Names.OutputFilePath,
		cfg.Flags.Defaults.OutputFilePath,
		cfg.Flags.Descriptions.OutputFilePath,
	)
	calcTimeout := flag.Int(
		cfg.Flags.Names.CalcTimeout,
		cfg.Flags.Defaults.CalcTimeout,
		cfg.Flags.Descriptions.CalcTimeout,
	)
	ranges := new(sliceOfStringFlags)
	flag.Var(
		ranges,
		cfg.Flags.Names.Range,
		cfg.Flags.Descriptions.Range,
	)

	numCPU := flag.Int(
		cfg.Flags.Names.NumCPU,
		cfg.Flags.Defaults.NumCPU,
		cfg.Flags.Descriptions.NumCPU,
	)
	unsafe := flag.Bool(
		cfg.Flags.Names.UnsafeMode,
		cfg.Flags.Defaults.UnsafeMode,
		cfg.Flags.Descriptions.UnsafeMode,
	)

	flag.Parse()

	return Setup{
		OutFilePath: *oFilePath,
		CalcTimeout: *calcTimeout,
		Ranges:      *ranges,
		NumCPU:      *numCPU,
		UnsafeMode:  *unsafe,
	}
}

// custom type for many flags with same name
// for more info check flag.Value Interface
/*
type Value interface {
	String() string
	Set(string) error
}
*/
type sliceOfStringFlags []string

func (s *sliceOfStringFlags) String() string {
	return fmt.Sprintf("%v", *s)
}

func (s *sliceOfStringFlags) Set(v string) error {
	*s = append(*s, v)
	return nil
}
