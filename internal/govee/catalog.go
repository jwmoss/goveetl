package govee

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
	"sync"
)

// skuCatalogJSON is the product table Govee Home ships in its bundle. It was
// extracted from the 7.7.20 iOS bundle. The official OpenAPI publishes none of
// these fields, so this is the only offline source for them.
//
//go:embed sku_catalog.json
var skuCatalogJSON []byte

// Sku is one product SKU as the Govee Home app classifies it.
//
// GoodsType and IC are the pair the app uses to choose a device driver. Checked
// live on 30 Nov 2026 against 18 household devices: every device sharing a
// (goodsType, ic) pair reported the same capability set, so the pair is a usable
// capability key. It is not a capability list by itself; it identifies which
// capabilities a device has without asking for them.
type Sku struct {
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	Category  string `json:"category"`
	Group     string `json:"group"`
	GoodsType int    `json:"goodsType"`
	IC        int    `json:"ic"`
}

type skuCatalogFile struct {
	Source string `json:"source"`
	SKUs   []Sku  `json:"skus"`
}

var catalogOnce struct {
	once   sync.Once
	file   skuCatalogFile
	bySku  map[string]Sku
	loaded error
}

func loadCatalog() (skuCatalogFile, map[string]Sku, error) {
	catalogOnce.once.Do(func() {
		var f skuCatalogFile
		if err := json.Unmarshal(skuCatalogJSON, &f); err != nil {
			catalogOnce.loaded = err
			return
		}
		index := make(map[string]Sku, len(f.SKUs))
		for _, s := range f.SKUs {
			index[strings.ToUpper(strings.TrimSpace(s.SKU))] = s
		}
		if len(index) == 0 {
			catalogOnce.loaded = errNoCatalogSKUs
			return
		}
		catalogOnce.file = f
		catalogOnce.bySku = index
	})
	return catalogOnce.file, catalogOnce.bySku, catalogOnce.loaded
}

// ErrNoCatalogSKUs means the embedded product table parsed but held no rows.
var errNoCatalogSKUs = &catalogError{"embedded SKU catalog contains no SKUs"}

type catalogError struct{ msg string }

func (e *catalogError) Error() string { return "govee: " + e.msg }

// CatalogSource names the app build the embedded product table came from.
func CatalogSource() string {
	f, _, err := loadCatalog()
	if err != nil {
		return ""
	}
	return f.Source
}

// LookupSku finds a SKU as the app classifies it. Lookup ignores case and
// surrounding space, because device references and app payloads disagree on both.
func LookupSku(sku string) (Sku, bool) {
	_, index, err := loadCatalog()
	if err != nil {
		return Sku{}, false
	}
	s, ok := index[strings.ToUpper(strings.TrimSpace(sku))]
	return s, ok
}

// CatalogSKUs returns every SKU sorted by SKU code.
func CatalogSKUs() []Sku {
	f, _, err := loadCatalog()
	if err != nil {
		return nil
	}
	out := append([]Sku(nil), f.SKUs...)
	sort.Slice(out, func(i, j int) bool { return out[i].SKU < out[j].SKU })
	return out
}

// CatalogCategories returns the product categories, in the order the app lists
// them, with their SKU counts.
func CatalogCategories() []CatalogCategory {
	f, _, err := loadCatalog()
	if err != nil {
		return nil
	}
	counts := map[string]int{}
	var order []string
	for _, s := range f.SKUs {
		if _, seen := counts[s.Category]; !seen {
			order = append(order, s.Category)
		}
		counts[s.Category]++
	}
	out := make([]CatalogCategory, 0, len(order))
	for _, name := range order {
		out = append(out, CatalogCategory{Name: name, SkuCount: counts[name]})
	}
	return out
}

// CatalogCategory is one product category and how many SKUs it holds.
type CatalogCategory struct {
	Name     string `json:"name"`
	SkuCount int    `json:"skuCount"`
}

// SearchCatalog matches a case-insensitive substring against SKU code, product
// name, category and group. Limit bounds the result; zero means no limit.
func SearchCatalog(term string, limit int) []Sku {
	term = strings.ToLower(strings.TrimSpace(term))
	all := CatalogSKUs()
	if term == "" {
		if limit > 0 && len(all) > limit {
			return all[:limit]
		}
		return all
	}
	var out []Sku
	for _, s := range all {
		if strings.Contains(strings.ToLower(s.SKU), term) ||
			strings.Contains(strings.ToLower(s.Name), term) ||
			strings.Contains(strings.ToLower(s.Category), term) ||
			strings.Contains(strings.ToLower(s.Group), term) {
			out = append(out, s)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out
}
