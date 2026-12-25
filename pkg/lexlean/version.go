package lexlean

// Version information for the lexlean package
const (
	// PackageVersion is the version of this Go package
	PackageVersion = "0.1.0"

	// MinLexLeanVersion is the minimum supported lexlean binary version
	MinLexLeanVersion = "0.4.0"

	// MaxLexLeanVersion is the maximum tested lexlean binary version
	MaxLexLeanVersion = "0.4.4"

	// SupportedLanguages lists the LexLean language versions supported
	SupportedLanguages = "1.0, 1.1, 1.2"

	// DefaultLanguage is the default language version
	DefaultLanguage = "1.2"
)

// PackageVersionInfo returns version information for this package
func PackageVersionInfo() map[string]string {
	return map[string]string{
		"package_version":   PackageVersion,
		"min_lexlean":       MinLexLeanVersion,
		"max_lexlean":       MaxLexLeanVersion,
		"supported_langs":   SupportedLanguages,
		"default_language":  DefaultLanguage,
	}
}