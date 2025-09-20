package setupval

import (
	"errors"
	"strconv"
	"strings"

	"github.com/eragon-mdi/prime-numbers-cli/internal/config"
	"github.com/eragon-mdi/prime-numbers-cli/internal/setup"
)

var (
	ErrBadFormat           = errors.New("bad format")
	ErrSameRangeBoundaries = errors.New("same range boundaries")
	ErrNotNatural          = errors.New("is not natural")
	ErrNoValidRanges       = errors.New("no valid ranges")
	ErrBigRange            = errors.New("big range, maybe out of memmory")
)

type natural int

func (n natural) validate(def natural) error {
	if n <= 0 && n != def {
		return ErrNotNatural
	}
	return nil
}

func (n *natural) Set(i int) {
	if i <= 0 {
		return
	}
	*n = natural(i)
}

type ValidSetup struct {
	OutFilePath string
	CalcTimeout natural
	Ranges      []rangePair

	NumCPU     natural
	UnsafeMode bool
}

func (vs ValidSetup) CalcTimeoutInt() int {
	return int(vs.CalcTimeout)
}

func (vs ValidSetup) NumCPUInt() int {
	return int(vs.NumCPU)
}

type rangePair struct {
	Left  int
	Right int
}

func Validate(s setup.Setup, cfg *config.Config) (vs ValidSetup, err error) {
	vs = ValidSetup{
		OutFilePath: s.OutFilePath,
		CalcTimeout: natural(s.CalcTimeout),
		Ranges:      make([]rangePair, 0, len(s.Ranges)),

		NumCPU:     natural(s.NumCPU),
		UnsafeMode: s.UnsafeMode,
	}

	if err := vs.NumCPU.validate(natural(cfg.Flags.Defaults.NumCPU)); err != nil {
		return ValidSetup{}, err
	}

	if err := vs.CalcTimeout.validate(natural(cfg.Flags.Defaults.CalcTimeout)); err != nil {
		return ValidSetup{}, err
	}

	for _, r := range s.Ranges {

		strPair := strings.SplitN(r, ":", -1)
		if len(strPair) != 2 {
			err = errors.Join(err, ErrBadFormat)
			continue
		}

		var pair rangePair
		if err := pair.set(strPair[0], strPair[1]); err != nil {
			continue
		}

		vs.Ranges = append(vs.Ranges, pair)
	}

	if len(vs.Ranges) == 0 {
		err = errors.Join(err, ErrNoValidRanges)
	}

	return
}

func (r *rangePair) set(s1, s2 string) error {
	first, err := strconv.Atoi(s1)
	if err != nil {
		return err
	}

	second, err := strconv.Atoi(s2)
	if err != nil {
		return err
	}

	r.Left, r.Right = first, second

	return r.validate()
}

func (r *rangePair) validate() error {
	if r.Left < 0 || r.Right <= 0 {
		return ErrNotNatural
	}

	if r.Left == r.Right {
		return ErrSameRangeBoundaries
	}

	if r.Left > r.Right {
		r.Left, r.Right = r.Right, r.Left
	}

	return nil
}
