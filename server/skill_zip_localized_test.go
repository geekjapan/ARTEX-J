package server

import (
	"fmt"
	"strings"
	"testing"
	"unicode"
)

func TestSkillZipErrorsLocalized(t *testing.T) {
	assertEnglishMessage(t, "errSkillZipParse",
		fmt.Errorf(errSkillZipParse, fmt.Errorf("boom")).Error())
	assertEnglishMessage(t, "errSkillZipEncrypted",
		fmt.Sprintf(errSkillZipEncrypted, "demo/SKILL.md"))
	assertEnglishMessage(t, "errSkillZipUnsupported",
		fmt.Sprintf(errSkillZipUnsupported, "LZMA", 14, "demo/SKILL.md"))

	if _, err := newSkillZipReader([]byte("this is not a zip archive")); err == nil {
		t.Fatal("non-ZIP input must return an error")
	} else {
		assertEnglishMessage(t, "newSkillZipReader", err.Error())
		if !strings.Contains(err.Error(), "archive") {
			t.Fatalf("parse error = %q, want 'archive' hint", err.Error())
		}
	}

	for m, name := range zipMethodNames {
		for _, r := range name {
			if unicode.Is(unicode.Han, r) {
				t.Fatalf("zipMethodNames[%d] = %q contains untranslated characters", m, name)
			}
		}
	}
	assertEnglishMessage(t, "zipMethodName(AES)", zipMethodName(zipMethodAES))
	assertEnglishMessage(t, "zipMethodName(unknown)", zipMethodName(0xffff))
}
