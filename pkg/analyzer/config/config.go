package config

type Config struct {
	EnableLowercase      bool
	EnableEnglishOnly    bool
	EnableSpecialSymbols bool
	EnableSensitive      bool

	SensitiveKeywords  []string
	AllowedPunctuation string
}

func NewConfig() Config {
	return Config{
		EnableLowercase:      true,
		EnableEnglishOnly:    true,
		EnableSpecialSymbols: true,
		EnableSensitive:      true,
		SensitiveKeywords:    []string{"password", "token", "api_key", "secret"},
		AllowedPunctuation:   "",
	}
}

func (c Config) GetConfig() Config {
	d := NewConfig()

	out := c
	if len(out.SensitiveKeywords) == 0 {
		out.SensitiveKeywords = d.SensitiveKeywords
	}

	return out
}
