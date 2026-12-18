package generator

import (
	"strings"

	"github.com/sagernet/sing-box/common/geosite"
)

// applyCNSupplement 把所有 "@cn" 属性条目并入 `cn`。
func applyCNSupplement(domainMap map[string][]geosite.Item) {
	var supplement []geosite.Item
	for _, key := range sortedKeys(domainMap) {
		if !strings.HasSuffix(key, "@cn") {
			continue
		}
		supplement = append(supplement, domainMap[key]...)
	}

	if len(supplement) == 0 {
		return
	}

	merged := make([]geosite.Item, 0, len(domainMap["cn"])+len(supplement))
	merged = append(merged, domainMap["cn"]...)
	merged = append(merged, supplement...)
	domainMap["cn"] = dedupeGeositeItems(merged)
}
