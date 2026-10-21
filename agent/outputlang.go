package agent

// OutputLanguage returns the configured user-facing language. The server wires
// this hook alongside PromptOverride. Missing or unsupported values use English.
var OutputLanguage func() string

const defaultOutputLang = "en"

// SupportedOutputLangs lists the user-selectable output languages.
var SupportedOutputLangs = []string{"en", "ja"}

func normalizeLang(code string) string {
	for _, c := range SupportedOutputLangs {
		if c == code {
			return code
		}
	}
	return defaultOutputLang
}

func resolveOutputLang() string {
	if OutputLanguage != nil {
		return normalizeLang(OutputLanguage())
	}
	return defaultOutputLang
}

var langPhrase = map[string]string{
	"en": "English",
	"ja": "Japanese (日本語)",
}

var langBare = map[string]string{
	"en": "English",
	"ja": "Japanese",
}
