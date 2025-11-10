package lang

import (
	"StockManagementServer/pkg/helper"
	"strings"
)

func TranslateEn(key string) string {
	if value, ok := en[key]; ok {
		return value
	}

	// Simple rule to translate key to a readable format when no mapping exists.
	key = strings.ReplaceAll(key, "@", " ")
	key = strings.ReplaceAll(key, "-", " ")
	key = strings.ReplaceAll(key, "_", " ")
	key = strings.TrimSpace(key)
	key = helper.Capitalize(key)
	return key
}
