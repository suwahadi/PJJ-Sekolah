package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

//go:embed messages.id.json
var files embed.FS

const fallbackCode = "common.internal"

var (
	loadOnce sync.Once
	catalog  map[string]string
)

func load() {
	raw, err := files.ReadFile("messages.id.json")
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(raw, &catalog); err != nil {
		panic(err)
	}
}

func Has(code string) bool {
	loadOnce.Do(load)
	_, ok := catalog[code]
	return ok
}

func Codes() []string {
	loadOnce.Do(load)
	codes := make([]string, 0, len(catalog))
	for code := range catalog {
		codes = append(codes, code)
	}
	return codes
}

func T(code string, params map[string]any) string {
	loadOnce.Do(load)
	template, ok := catalog[code]
	if !ok {
		template = catalog[fallbackCode]
	}
	if len(params) == 0 {
		return template
	}
	pairs := make([]string, 0, len(params)*2)
	for name, value := range params {
		pairs = append(pairs, "{"+name+"}", fmt.Sprint(value))
	}
	return strings.NewReplacer(pairs...).Replace(template)
}
