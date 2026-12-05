package setting

import (
	"encoding/json"
	"testing"

	"pjj/internal/platform/fault"
)

func TestCatalogDefaultsAreValid(t *testing.T) {
	for _, def := range Catalog() {
		if def.Kind == KindSecret {
			continue
		}
		raw, err := json.Marshal(def.Default)
		if err != nil {
			t.Fatalf("%s: %v", def.Key, err)
		}
		if _, err := def.normalize(raw); err != nil {
			t.Errorf("%s default rejected: %v", def.Key, err)
		}
	}
}

func TestNormalizeRules(t *testing.T) {
	cases := []struct {
		key   string
		raw   string
		valid bool
	}{
		{KeyViolationLimit, `5`, true},
		{KeyViolationLimit, `0`, false},
		{KeyViolationLimit, `2.5`, false},
		{KeyAcademicLevel, `"sma"`, true},
		{KeyAcademicLevel, `"kuliah"`, false},
		{KeyDefaultWeights, `{"assignment":50,"quiz":30,"attendance":20}`, true},
		{KeyDefaultWeights, `{"assignment":50,"quiz":30,"attendance":30}`, false},
		{KeyAllowedTypes, `["pdf","docx"]`, true},
		{KeyAllowedTypes, `["exe"]`, false},
		{KeyPrimaryColor, `"#00ff00"`, true},
		{KeyPrimaryColor, `"green"`, false},
		{KeyBackupTime, `"23:59"`, true},
		{KeyBackupTime, `"24:00"`, false},
		{KeyCanonicalOrigin, `"https://pjj.sekolah.sch.id"`, true},
		{KeyCanonicalOrigin, `"http://pjj.sekolah.sch.id"`, false},
		{KeyLogo, `"0193a2b4-5c6d-7e8f-9a0b-1c2d3e4f5a6b"`, true},
		{KeyLogo, `"../etc/passwd"`, false},
		{KeyStorageEndpoint, `"https://s3.example.com"`, true},
		{KeyStorageEndpoint, `"http://s3.example.com"`, false},
	}
	for _, tc := range cases {
		def, _ := Lookup(tc.key)
		_, err := def.normalize(json.RawMessage(tc.raw))
		if (err == nil) != tc.valid {
			t.Errorf("%s %s: valid=%v err=%v", tc.key, tc.raw, tc.valid, err)
		}
		if err != nil && !fault.HasCode(err, fault.CodeValidation) {
			t.Errorf("%s: expected validation error, got %v", tc.key, err)
		}
	}
}

func TestRetiredUploadTypesAreDropped(t *testing.T) {
	def, _ := Lookup(KeyAllowedTypes)
	value, err := def.normalize(json.RawMessage(`["pdf","doc","xls","ppt","png"]`))
	if err != nil {
		t.Fatal(err)
	}
	got := value.([]string)
	if len(got) != 2 || got[0] != "pdf" || got[1] != "png" {
		t.Fatalf("retired types kept: %v", got)
	}
}
