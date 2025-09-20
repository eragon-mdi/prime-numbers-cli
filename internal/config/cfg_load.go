package config

const EnvPath = "./cfg/defaults.env"

const (
	ErrLoadCfgFile           = "failed to load dot-env file"
	ErrUnmarshalCfgsFromFile = "failed to load configurations"
)

// dump
func MustLoad(path string) *Config {
	return &Config{
		Flags: &FlagsParams{
			Names: &FlagsNames{
				OutputFilePath: _OUTPUT_FILE_PATH__FLAG_NAME,
				CalcTimeout:    _CALC_TIMEOUT__FLAG_NAME,
				Range:          _RANGE__FLAG_NAME,
				NumCPU:         _NUM_CPU__FLAG_NAME,
				UnsafeMode:     _UNSAFE_MODE__FLAG_NAME,
			},
			Defaults: &FlagsDefaults{
				OutputFilePath: _OUTPUT_FILE_PATH__DEFAULT,
				CalcTimeout:    _CALC_TIMEOUT__DEFAULT,
				NumCPU:         _NUM_CPU__DEFAULT,
				UnsafeMode:     _UNSAFE_MODE__DEFAULT,
			},
			Descriptions: &FlagsDescriptions{
				OutputFilePath: _OUTPUT_FILE_PATH__INFO,
				CalcTimeout:    _CALC_TIMEOUT__INFO,
				Range:          _RANGE__INFO,
				NumCPU:         _NUM_CPU__INFO,
				UnsafeMode:     _UNSAFE_MODE__INFO,
			},
		},
		Limits: &Limits{
			MaxRangeSize: _MAX_RANGE_SIZE,
		},
	}
}
