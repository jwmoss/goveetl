package govee

import "testing"

func TestEmbeddedCatalogLoads(t *testing.T) {
	skus := CatalogSKUs()
	if len(skus) != 640 {
		t.Fatalf("catalog holds %d SKUs, want 640", len(skus))
	}
	if CatalogSource() == "" {
		t.Fatal("CatalogSource returned no provenance")
	}
	for _, s := range skus {
		if s.SKU == "" || s.Category == "" {
			t.Fatalf("catalog row missing required fields: %+v", s)
		}
	}
}

func TestLookupSkuIsCaseInsensitive(t *testing.T) {
	for _, in := range []string{"H619A", "h619a", " H619a "} {
		s, ok := LookupSku(in)
		if !ok {
			t.Fatalf("LookupSku(%q) not found", in)
		}
		// Verified against the live device list on 30 Nov 2026: an H619A
		// reported this exact (goodsType, ic) pair alongside its capabilities.
		if s.GoodsType != 75 || s.IC != 20 {
			t.Fatalf("LookupSku(%q) = goodsType %d ic %d, want 75/20", in, s.GoodsType, s.IC)
		}
	}
	if _, ok := LookupSku("ZZZZZ"); ok {
		t.Fatal("LookupSku found a SKU that is not in the catalog")
	}
}

func TestCatalogCategoriesCoverEverySku(t *testing.T) {
	cats := CatalogCategories()
	total := 0
	for _, c := range cats {
		if c.SkuCount <= 0 {
			t.Fatalf("category %q has count %d", c.Name, c.SkuCount)
		}
		total += c.SkuCount
	}
	if total != len(CatalogSKUs()) {
		t.Fatalf("categories cover %d SKUs, catalog holds %d", total, len(CatalogSKUs()))
	}
}

func TestSearchCatalogHonoursLimitAndTerm(t *testing.T) {
	all := SearchCatalog("", 0)
	if len(all) != len(CatalogSKUs()) {
		t.Fatalf("empty term returned %d rows, want every SKU", len(all))
	}
	if got := SearchCatalog("", 3); len(got) != 3 {
		t.Fatalf("limit 3 returned %d rows", len(got))
	}
	hits := SearchCatalog("string lights", 0)
	if len(hits) == 0 {
		t.Fatal("search for 'string lights' found nothing")
	}
	for _, s := range hits {
		if s.Name == "" && s.SKU == "" {
			t.Fatalf("unexpected empty hit: %+v", s)
		}
	}
}
