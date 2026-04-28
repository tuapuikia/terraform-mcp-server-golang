package utils

import (
	"regexp"
	"strings"
)

func ContainsSlug(sourceName, slug string) bool {
	pattern := "(?i).*" + regexp.QuoteMeta(slug) + ".*"
	re := regexp.MustCompile(pattern)
	return re.MatchString(sourceName)
}

func IsValidProviderVersionFormat(version string) bool {
	semverRegex := `^v?(\d+\.\d+\.\d+(-[a-zA-Z0-9]+)?)$`
	re := regexp.MustCompile(semverRegex)
	return re.MatchString(version)
}

func IsV2ProviderDocumentType(docType string) bool {
	v2Categories := map[string]bool{
		"guides":         true,
		"functions":      true,
		"overview":       true,
		"actions":        true,
		"list-resources": true,
	}
	return v2Categories[docType]
}

func ExtractReadme(readme string) string {
	if readme == "" {
		return ""
	}

	lines := strings.Split(readme, "\n")
	headerFound := false
	var result []string
	headerRegex := regexp.MustCompile(`^#+\s?`)

	for _, line := range lines {
		if headerRegex.MatchString(line) {
			if headerFound {
				break
			}
			headerFound = true
		}
		result = append(result, line)
	}

	return strings.TrimSpace(strings.Join(result, "\n"))
}
