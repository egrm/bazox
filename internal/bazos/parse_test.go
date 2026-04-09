package bazos

import (
	"os"
	"testing"
)

func TestParseListingPage(t *testing.T) {
	body := mustRead(t, "../../testdata/bazos/listing-macbook-air.html")
	page, err := ParseListingPage("https://pc.bazos.cz/inzerat/217044823/novy-apple-macbook-air-13-m3512gb8gbzaruka-apple-2027.php", body)
	if err != nil {
		t.Fatal(err)
	}
	if page.ID != "217044823" || page.PriceCZK != 18499 {
		t.Fatalf("unexpected listing identity: %+v", page)
	}
	if page.Seller == nil || page.Seller.IDMail != "7982146" || page.Seller.IDPhone != "7322975" {
		t.Fatalf("missing seller ref: %+v", page.Seller)
	}
	if page.Seller.Name != "CELÁ NABÍDKA ZDE" {
		t.Fatalf("unexpected seller name: %+v", page.Seller)
	}
	if len(page.Images) < 3 {
		t.Fatalf("expected images, got %d", len(page.Images))
	}
	if page.Images[0] != "https://www.bazos.cz/img/1/823/217044823.jpg?t=1775487831" {
		t.Fatalf("unexpected first image: %q", page.Images[0])
	}
}

func TestParseSearchPage(t *testing.T) {
	body := mustRead(t, "../../testdata/bazos/search-macbook-pc-prague.html")
	page, err := ParseSearchPage("https://pc.bazos.cz/?hledat=macbook&hlokalita=12800&humkreis=25&cenaod=&cenado=&kitx=ano", body)
	if err != nil {
		t.Fatal(err)
	}
	if page.AppliedQuery.Text != "macbook" || page.AppliedQuery.PostalCode != "12800" {
		t.Fatalf("unexpected query: %+v", page.AppliedQuery)
	}
	if page.Pagination.TotalListings != 644 {
		t.Fatalf("unexpected total listings: %+v", page.Pagination)
	}
	if len(page.Listings) < 10 {
		t.Fatalf("expected listings, got %d", len(page.Listings))
	}
	if page.Listings[0].Seller == nil {
		t.Fatalf("expected seller metadata on first result")
	}
}

func TestParseSellerPage(t *testing.T) {
	body := mustRead(t, "../../testdata/bazos/seller-profile-macbook-air.html")
	page, err := ParseSellerPage("https://www.bazos.cz/hodnoceni.php?idmail=7982146&idphone=7322975&jmeno=CELA", body)
	if err != nil {
		t.Fatal(err)
	}
	if page.IDMail != "7982146" || page.IDPhone != "7322975" {
		t.Fatalf("unexpected seller ids: %+v", page)
	}
	if page.RatingsTotal != 6 || page.ListingsTotal != 9 {
		t.Fatalf("unexpected seller totals: %+v", page)
	}
	if len(page.Ratings) == 0 || len(page.Listings) == 0 {
		t.Fatalf("expected ratings and listings: %+v", page)
	}
	if page.Name != "CELÁ NABÍDKA ZDE" {
		t.Fatalf("unexpected seller page name: %q", page.Name)
	}
}

func TestParseCategoryMap(t *testing.T) {
	body := mustRead(t, "../../testdata/bazos/category-map.html")
	page, err := ParseCategoryMap("https://www.bazos.cz/mapa-kategorie.php", body)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Categories) == 0 {
		t.Fatal("expected category groups")
	}
	if page.Categories[0].Name == "" || len(page.Categories[0].Categories) == 0 && len(page.Categories[0].Sections) == 0 {
		t.Fatalf("unexpected first category group: %+v", page.Categories[0])
	}
	pc := findCategoryGroup(page.Categories, "PC")
	if pc == nil {
		t.Fatal("missing PC category group")
	}
	if len(pc.Sections) != 0 {
		t.Fatalf("PC should not have synthetic sections: %+v", pc.Sections)
	}
	if len(pc.Categories) == 0 {
		t.Fatalf("PC should keep direct categories: %+v", pc)
	}
	if containsCategoryURL(pc.Categories, "https://pc.bazos.cz/") {
		t.Fatalf("PC categories should not include top-level section link: %+v", pc.Categories)
	}
	elektro := findCategoryGroup(page.Categories, "Elektro")
	if elektro == nil {
		t.Fatal("missing Elektro category group")
	}
	if len(elektro.Sections) < 3 {
		t.Fatalf("expected Elektro sections, got %+v", elektro.Sections)
	}
	if len(elektro.Categories) != 0 {
		t.Fatalf("Elektro should not duplicate section leaves at top level: %+v", elektro.Categories)
	}
	if elektro.Sections[0].Name != "Bílá technika" {
		t.Fatalf("unexpected first Elektro section: %+v", elektro.Sections[0])
	}
	if elektro.Sections[0].URL != "" {
		t.Fatalf("synthetic section URL should be omitted: %+v", elektro.Sections[0])
	}
	if len(elektro.Sections[0].Categories) == 0 {
		t.Fatalf("expected Elektro section categories: %+v", elektro.Sections[0])
	}
}

func TestNormalizeSellerName(t *testing.T) {
	if got := normalizeSellerName(" CELÁ NABÍDKA ZDE: "); got != "CELÁ NABÍDKA ZDE" {
		t.Fatalf("unexpected normalized seller name: %q", got)
	}
}

func findCategoryGroup(groups []CategoryGroup, name string) *CategoryGroup {
	for i := range groups {
		if groups[i].Name == name {
			return &groups[i]
		}
	}
	return nil
}

func containsCategoryURL(categories []CategoryRef, want string) bool {
	for _, category := range categories {
		if category.URL == want {
			return true
		}
	}
	return false
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
