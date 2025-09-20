package config

// flags names
const (
	_OUTPUT_FILE_PATH__FLAG_NAME = "file"
	_CALC_TIMEOUT__FLAG_NAME     = "timeout"
	_RANGE__FLAG_NAME            = "range"

	_NUM_CPU__FLAG_NAME     = "proc"
	_UNSAFE_MODE__FLAG_NAME = "unsafe"
)

// defaults
const (
	_OUTPUT_FILE_PATH__DEFAULT = "stdout"
	_CALC_TIMEOUT__DEFAULT     = -1

	_NUM_CPU__DEFAULT     = -1
	_UNSAFE_MODE__DEFAULT = false
)

// flags description
const (
	_OUTPUT_FILE_PATH__INFO = "Output file. Default is stdout"
	_CALC_TIMEOUT__INFO     = "Calculate timeout. By default no timeout"
	_RANGE__INFO            = "Range of natural numbers to find all primeries"

	_NUM_CPU__INFO     = "Max go-processors to calculates. By default use runtime.NumCPU()"
	_UNSAFE_MODE__INFO = "Unsafe mode: disables memory and range checks. Use at your own risk"
)

const (
	// Need to control allocations
	// For example [7:18412784127] = 18412784120 > = 1 << 27, so without --unsafe flag this range will be skipped
	_MAX_RANGE_SIZE = 1 << 27 // slice of bool with this len = 134MB
)
