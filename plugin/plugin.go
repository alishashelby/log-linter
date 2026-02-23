package loglint

import (
	"github.com/alishashelby/log-linter/pkg/analyzer"
	"github.com/alishashelby/log-linter/pkg/analyzer/config"
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

const pluginName = "loglint"

func init() {
	register.Plugin(pluginName, New)
}

type Settings struct {
	EnableLowercase      *bool    `json:"enable_lowercase"`
	EnableEnglishOnly    *bool    `json:"enable_english_only"`
	EnableSpecialSymbols *bool    `json:"enable_special_symbols"`
	EnableSensitive      *bool    `json:"enable_sensitive"`
	SensitiveKeywords    []string `json:"sensitive_keywords"`
	AllowedPunctuation   string   `json:"allowed_punctuation"`
}

type Plugin struct {
	settings Settings
}

func New(conf any) (register.LinterPlugin, error) {
	s, err := register.DecodeSettings[Settings](conf)
	if err != nil {
		return nil, err
	}
	return &Plugin{settings: s}, nil
}

func (p *Plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	cfg := config.NewConfig()

	if p.settings.EnableLowercase != nil {
		cfg.EnableLowercase = *p.settings.EnableLowercase
	}
	if p.settings.EnableEnglishOnly != nil {
		cfg.EnableEnglishOnly = *p.settings.EnableEnglishOnly
	}
	if p.settings.EnableSpecialSymbols != nil {
		cfg.EnableSpecialSymbols = *p.settings.EnableSpecialSymbols
	}
	if p.settings.EnableSensitive != nil {
		cfg.EnableSensitive = *p.settings.EnableSensitive
	}
	if len(p.settings.SensitiveKeywords) != 0 {
		cfg.SensitiveKeywords = p.settings.SensitiveKeywords
	}
	if p.settings.AllowedPunctuation != "" {
		cfg.AllowedPunctuation = p.settings.AllowedPunctuation
	}

	return []*analysis.Analyzer{analyzer.NewAnalyzer(cfg)}, nil
}

func (p *Plugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
