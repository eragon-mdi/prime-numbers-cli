package config

type Config struct {
	Flags  *FlagsParams `env:"FLAG"`
	Limits *Limits      `env:"LIMITS"`
}

type Limits struct {
	MaxRangeSize int `env:"MAX_RANGE_SIZE" envDefault:"134217728"`
}

type FlagsParams struct {
	Names        *FlagsNames        `env:"NAME"`
	Defaults     *FlagsDefaults     `env:"DEFAULT"`
	Descriptions *FlagsDescriptions `env:"DESCRIPTION"`
}

type FlagsDefaults struct {
	OutputFilePath string `env:"OUTPUT_FILE_PATH" envDefault:"stdout"`
	CalcTimeout    int    `env:"CALC_TIMEOUT" envDefault:"-1"`
	NumCPU         int    `env:"NUM_CPU" envDefault:"-1"`
	UnsafeMode     bool   `env:"UNSAFE_MODE" envDefault:"false"`
}

type FlagsDescriptions struct {
	OutputFilePath string `env:"OUTPUT_FILE_PATH" envDefault:"Output file. Default is stdout"`
	CalcTimeout    string `env:"CALC_TIMEOUT" envDefault:"Calculate timeout. By default no timeout"`
	Range          string `env:"RANGE" envDefault:"Range of natural numbers to find all primaries"`
	NumCPU         string `env:"NUM_CPU" envDefault:"Max go-processors to calculate. By default use runtime.NumCPU()"`
	UnsafeMode     string `env:"UNSAFE_MODE" envDefault:"Unsafe mode: disables memory and range checks. Use at your own risk"`
}

type FlagsNames struct {
	OutputFilePath string `env:"OUTPUT_FILE_PATH" envDefault:"file"`
	CalcTimeout    string `env:"CALC_TIMEOUT" envDefault:"timeout"`
	Range          string `env:"RANGE" envDefault:"range"`
	NumCPU         string `env:"NUM_CPU" envDefault:"proc"`
	UnsafeMode     string `env:"UNSAFE_MODE" envDefault:"unsafe"`
}

/*
# === Flags names ===
OUTPUT_FILE_PATH__FLAG_NAME=file
CALC_TIMEOUT__FLAG_NAME=timeout
RANGE__FLAG_NAME=range
NUM_CPU__FLAG_NAME=proc
UNSAFE_MODE__FLAG_NAME=unsafe

# === Defaults ===
OUTPUT_FILE_PATH__DEFAULT=stdout
CALC_TIMEOUT__DEFAULT=-1
NUM_CPU__DEFAULT=-1
UNSAFE_MODE__DEFAULT=false

# === Flags description ===
OUTPUT_FILE_PATH__INFO="Output file. Default is stdout"
CALC_TIMEOUT__INFO="Calculate timeout. By default no timeout"
RANGE__INFO="Range of natural numbers to find all primaries"
NUM_CPU__INFO="Max go-processors to calculate. By default use runtime.NumCPU()"
UNSAFE_MODE__INFO="Unsafe mode: disables memory and range checks. Use at your own risk"

# === Limits ===
MAX_RANGE_SIZE=134217728   # 1 << 27, ~134 MB
*/
