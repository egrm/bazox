package bazos

import (
	"bytes"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

var (
	paginationRe   = regexp.MustCompile(`Zobrazeno\s+(\d+)-(\d+)\s+inzerátů\s+z\s+(\d+)`)
	ratingActionRe = regexp.MustCompile(`odeslatakci\('rating','([^']*)','([^']*)','([^']*)'\)`)
	countRe        = regexp.MustCompile(`\((\d+)\)`)
	maskedIPRe     = regexp.MustCompile(`IP:\s*([0-9.*]+)`)
	bracketDateRe  = regexp.MustCompile(`\[([^\]]+)\]`)
	listingIDRe    = regexp.MustCompile(`/inzerat/(\d+)/`)
	thumbnailRe    = regexp.MustCompile(`/img/\d+t/`)
)

func ParseSearchPage(baseURL string, body []byte) (*SearchPage, error) {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	page := &SearchPage{Title: clean(textContent(first(doc, tag("title"))))}
	page.Category = breadcrumbCategory(doc, baseURL)
	page.AppliedQuery = parseSearchQuery(doc)
	page.Pagination = parsePagination(doc, baseURL)
	page.Sidebar = parseSidebarCategories(doc, baseURL)
	page.Listings = parseListingCards(doc, baseURL)
	return page, nil
}

func ParseListingPage(baseURL string, body []byte) (*ListingPage, error) {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	page := &ListingPage{}
	page.Title = clean(firstText(doc, class("nadpisdetail")))
	page.Description = cleanWithNewlines(firstText(doc, class("popisdetail")))
	page.Breadcrumbs = parseBreadcrumbs(doc, baseURL)
	page.Sidebar = parseSidebarCategories(doc, baseURL)
	page.Images = parseListingImages(doc, baseURL)
	page.SimilarSearchURL = resolveURL(baseURL, attrOf(first(doc, hasText("Vyhledat podobné inzeráty")), "href"))
	page.Seller = parseSellerRef(doc)
	page.ID = listingIDFromURL(baseURL)

	for _, tr := range findAll(doc, tag("tr")) {
		label := clean(textContent(first(tr, tag("td"))))
		switch {
		case strings.HasPrefix(label, "Lokalita:"):
			page.Location = parseLocation(tr)
		case strings.Contains(label, "Vidělo"):
			page.Views = extractInt(textContent(tr))
		case strings.Contains(label, "Cena:"):
			page.PriceText = clean(textContent(lastTD(tr)))
			page.PriceCZK = extractInt(page.PriceText)
		case strings.HasPrefix(label, "Jméno:"):
			if page.Seller == nil {
				page.Seller = parseSellerRef(tr)
			}
		}
	}

	meta := clean(textContent(first(doc, class("velikost10"))))
	page.PublishedAt = extractBracketDate(meta)
	return page, nil
}

func ParseSellerPage(baseURL string, body []byte) (*SellerPage, error) {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	page := &SellerPage{}
	page.Name = parseSellerPageName(doc)
	page.IDMail = attrValue(doc, "idmail")
	page.IDPhone = attrValue(doc, "idphone")
	page.RatingsTotal = extractCount(firstText(doc, class("hodnocenitext")))
	page.ListingsTotal = extractCount(firstText(doc, class("inzeratynadpis")))
	page.Ratings = parseSellerRatings(doc, baseURL)
	page.Listings = parseListingCards(doc, baseURL)
	page.NextRatingsURL = resolveURL(baseURL, attrOf(first(doc, hasText("Další")), "href"))
	return page, nil
}

func ParseCategoryMap(baseURL string, body []byte) (*CategoryMap, error) {
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	var groups []CategoryGroup
	for _, cell := range findAll(doc, class("mapaflexcell")) {
		links := findAll(cell, tag("a"))
		if len(links) == 0 {
			continue
		}
		group := CategoryGroup{
			Name: clean(textContent(links[0])),
			URL:  normalizeURL(resolveURL(baseURL, attrOf(links[0], "href"))),
		}
		var currentSection *CategorySection
		for _, link := range links[1:] {
			name := clean(textContent(link))
			resolved := normalizeURL(resolveURL(baseURL, attrOf(link, "href")))
			if isCategorySectionLink(group.URL, resolved) {
				group.Sections = append(group.Sections, CategorySection{Name: name})
				currentSection = &group.Sections[len(group.Sections)-1]
				continue
			}
			ref := CategoryRef{Name: name, URL: resolved}
			if currentSection != nil {
				currentSection.Categories = append(currentSection.Categories, ref)
				continue
			}
			group.Categories = append(group.Categories, ref)
		}
		groups = append(groups, group)
	}
	return &CategoryMap{Categories: groups}, nil
}

func BuildSellerURL(idMail, idPhone, name string) string {
	v := url.Values{}
	v.Set("idmail", idMail)
	v.Set("idphone", idPhone)
	v.Set("jmeno", name)
	return "https://www.bazos.cz/hodnoceni.php?" + v.Encode()
}

func parseSearchQuery(doc *html.Node) SearchQuery {
	q := SearchQuery{}
	if n := first(doc, attrEq("name", "hledat")); n != nil {
		q.Text = attrOf(n, "value")
	}
	if n := first(doc, attrEq("name", "hlokalita")); n != nil {
		q.PostalCode = attrOf(n, "value")
	}
	if n := first(doc, attrEq("name", "humkreis")); n != nil {
		q.RadiusKM = extractInt(attrOf(n, "value"))
	}
	if n := first(doc, attrEq("name", "cenaod")); n != nil {
		q.PriceMinCZK = extractInt(attrOf(n, "value"))
	}
	if n := first(doc, attrEq("name", "cenado")); n != nil {
		q.PriceMaxCZK = extractInt(attrOf(n, "value"))
	}
	return q
}

func parsePagination(doc *html.Node, baseURL string) Pagination {
	p := Pagination{}
	text := clean(firstText(doc, class("inzeratynadpis")))
	p.Summary = text
	if m := paginationRe.FindStringSubmatch(text); len(m) == 4 {
		p.ShowingFrom, _ = strconv.Atoi(m[1])
		p.ShowingTo, _ = strconv.Atoi(m[2])
		p.TotalListings, _ = strconv.Atoi(m[3])
	}
	p.CurrentPage = 1
	if active := first(doc, class("cisla")); active != nil {
		p.CurrentPage = extractInt(textContent(active))
	}
	p.NextPageURL = resolveURL(baseURL, attrOf(first(doc, hasText("Další")), "href"))
	return p
}

func parseSidebarCategories(doc *html.Node, baseURL string) []CategoryRef {
	var out []CategoryRef
	for _, link := range findAll(doc, class("barvaleva")) {
		for _, a := range children(link, tag("a")) {
			name := clean(textContent(a))
			if name == "" {
				continue
			}
			out = append(out, CategoryRef{Name: name, URL: resolveURL(baseURL, attrOf(a, "href"))})
		}
		if len(out) > 0 {
			return out
		}
	}
	return out
}

func parseBreadcrumbs(doc *html.Node, baseURL string) []Breadcrumb {
	crumbs := first(doc, class("drobky"))
	if crumbs == nil {
		return nil
	}
	var out []Breadcrumb
	for c := crumbs.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (c.Data == "a" || c.Data == "b" || c.Data == "h1") {
			name := clean(textContent(c))
			if name == "" {
				continue
			}
			out = append(out, Breadcrumb{Name: name, URL: resolveURL(baseURL, attrOf(c, "href"))})
		}
	}
	return out
}

func breadcrumbCategory(doc *html.Node, baseURL string) *CategoryRef {
	crumbs := parseBreadcrumbs(doc, baseURL)
	if len(crumbs) < 2 {
		return nil
	}
	ref := crumbs[len(crumbs)-2]
	return &CategoryRef{Name: ref.Name, URL: ref.URL}
}

func parseListingImages(doc *html.Node, baseURL string) []string {
	var out []string
	for _, img := range findAll(doc, tag("img")) {
		src := attrOf(img, "data-flickity-lazyload")
		if src == "" {
			src = attrOf(img, "src")
		}
		if strings.Contains(src, "/img/") && !thumbnailRe.MatchString(src) {
			out = append(out, resolveURL(baseURL, src))
		}
	}
	return dedupe(out)
}

func parseLocation(node *html.Node) *Location {
	links := findAll(node, tag("a"))
	loc := &Location{}
	for _, link := range links {
		text := clean(textContent(link))
		if text == "" {
			continue
		}
		if extractInt(text) > 999 {
			loc.PostalCode = digitsOnly(text)
		} else if !strings.Contains(text, "google.com") {
			loc.Region = text
		}
	}
	if loc.Region == "" && loc.PostalCode == "" {
		raw := strings.Split(cleanWithNewlines(textContent(node)), "\n")
		if len(raw) >= 2 {
			loc.Region = clean(raw[0])
			loc.PostalCode = digitsOnly(raw[1])
		}
	}
	if loc.Region == "" && loc.PostalCode == "" {
		return nil
	}
	return loc
}

func parseSellerRef(doc *html.Node) *SellerRef {
	for _, span := range findAll(doc, class("paction")) {
		onclick := attrOf(span, "onclick")
		if !strings.Contains(onclick, "odeslatakci('rating'") {
			continue
		}
		m := ratingActionRe.FindStringSubmatch(onclick)
		if len(m) != 4 {
			continue
		}
		name, _ := url.QueryUnescape(strings.ReplaceAll(m[3], "+", "%20"))
		name = normalizeSellerName(name)
		return &SellerRef{
			Name:    name,
			IDMail:  m[1],
			IDPhone: m[2],
			URL:     BuildSellerURL(m[1], m[2], name),
		}
	}
	return nil
}

func parseSellerRatings(doc *html.Node, baseURL string) []SellerRating {
	var out []SellerRating
	for _, row := range findAll(doc, class("inzeraty")) {
		textNode := first(row, class("hodnocenitext"))
		if textNode == nil {
			continue
		}
		rating := SellerRating{}
		rating.Text = clean(firstText(textNode, class("popis")))
		if author := first(textNode, tag("a")); author != nil {
			rating.Author = clean(textContent(author))
			rating.AuthorURL = resolveURL(baseURL, attrOf(author, "href"))
		}
		rating.Date = clean(firstText(row, class("hodnocenidatum")))
		rating.MaskedIP = extractMaskedIP(textContent(textNode))
		img := first(row, tag("img"))
		rating.Type = strings.ToLower(clean(attrOf(img, "alt")))
		if rating.Text != "" {
			out = append(out, rating)
		}
	}
	return out
}

func parseSellerPageName(doc *html.Node) string {
	for _, bold := range findAll(doc, tag("b")) {
		text := clean(textContent(bold))
		if strings.HasPrefix(text, "Uživatel ") {
			return normalizeSellerName(strings.TrimPrefix(text, "Uživatel "))
		}
	}
	return ""
}

func parseListingCards(doc *html.Node, baseURL string) []ListingCard {
	var out []ListingCard
	for _, row := range findAll(doc, class("inzeraty")) {
		titleNode := first(row, class("nadpis"))
		if titleNode == nil {
			continue
		}
		link := first(titleNode, tag("a"))
		if link == nil {
			continue
		}
		card := ListingCard{
			Title: clean(textContent(link)),
			URL:   resolveURL(baseURL, attrOf(link, "href")),
			ID:    listingIDFromURL(attrOf(link, "href")),
		}
		if popis := first(row, class("popis")); popis != nil {
			card.Description = cleanWithNewlines(textContent(popis))
		}
		card.PriceText = clean(firstText(row, class("inzeratycena")))
		card.PriceCZK = extractInt(card.PriceText)
		card.Location = parseLocation(first(row, class("inzeratylok")))
		card.Views = extractInt(firstText(row, class("inzeratyview")))
		meta := clean(textContent(first(row, class("velikost10"))))
		card.PublishedAt = extractBracketDate(meta)
		if img := first(row, tag("img")); img != nil {
			card.ImageURL = resolveURL(baseURL, attrOf(img, "src"))
		}
		card.Seller = parseSellerRef(row)
		out = append(out, card)
	}
	return out
}

func firstText(root *html.Node, match matcher) string {
	return textContent(first(root, match))
}

type matcher func(*html.Node) bool

func first(root *html.Node, match matcher) *html.Node {
	if root == nil {
		return nil
	}
	if match(root) {
		return root
	}
	for c := root.FirstChild; c != nil; c = c.NextSibling {
		if n := first(c, match); n != nil {
			return n
		}
	}
	return nil
}

func findAll(root *html.Node, match matcher) []*html.Node {
	var out []*html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n == nil {
			return
		}
		if match(n) {
			out = append(out, n)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	return out
}

func children(root *html.Node, match matcher) []*html.Node {
	var out []*html.Node
	for c := root.FirstChild; c != nil; c = c.NextSibling {
		if match(c) {
			out = append(out, c)
		}
	}
	return out
}

func tag(name string) matcher {
	return func(n *html.Node) bool { return n != nil && n.Type == html.ElementNode && n.Data == name }
}

func class(name string) matcher {
	return func(n *html.Node) bool {
		return n != nil && n.Type == html.ElementNode && hasClass(attrOf(n, "class"), name)
	}
}

func attrEq(key, value string) matcher {
	return func(n *html.Node) bool { return attrOf(n, key) == value }
}

func hasText(sub string) matcher {
	return func(n *html.Node) bool { return strings.Contains(textContent(n), sub) }
}

func attrOf(n *html.Node, key string) string {
	if n == nil {
		return ""
	}
	for _, attr := range n.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

func attrValue(doc *html.Node, name string) string {
	if n := first(doc, attrEq("name", name)); n != nil {
		return attrOf(n, "value")
	}
	return ""
}

func textContent(n *html.Node) string {
	if n == nil {
		return ""
	}
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (c.Data == "br" || c.Data == "p" || c.Data == "div" || c.Data == "tr") {
			b.WriteByte('\n')
		}
		b.WriteString(textContent(c))
	}
	return b.String()
}

func clean(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(strings.TrimSpace(html.UnescapeString(s)), "\u00a0", " ")), " ")
}

func cleanWithNewlines(s string) string {
	s = html.UnescapeString(strings.ReplaceAll(s, "\u00a0", " "))
	parts := strings.Split(s, "\n")
	var out []string
	for _, part := range parts {
		part = clean(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return strings.Join(out, "\n")
}

func hasClass(all, want string) bool {
	for _, part := range strings.Fields(all) {
		if part == want {
			return true
		}
	}
	return false
}

func resolveURL(baseURL, href string) string {
	if href == "" {
		return ""
	}
	u, err := url.Parse(href)
	if err != nil {
		return href
	}
	if u.IsAbs() {
		return u.String()
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return href
	}
	return normalizeURL(base.ResolveReference(u).String())
}

func normalizeURL(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if u.Path == "//" {
		u.Path = "/"
	}
	return u.String()
}

func isCategorySectionLink(groupURL, targetURL string) bool {
	if targetURL == "" {
		return true
	}
	groupURL = strings.TrimRight(groupURL, "/")
	targetURL = strings.TrimRight(targetURL, "/")
	return targetURL == groupURL
}

func extractInt(s string) int {
	cleaned := digitsOnly(s)
	if cleaned == "" {
		return 0
	}
	v, _ := strconv.Atoi(cleaned)
	return v
}

func extractCount(s string) int {
	m := countRe.FindStringSubmatch(s)
	if len(m) != 2 {
		return 0
	}
	v, _ := strconv.Atoi(m[1])
	return v
}

func extractMaskedIP(s string) string {
	m := maskedIPRe.FindStringSubmatch(s)
	if len(m) == 2 {
		return m[1]
	}
	return ""
}

func extractBracketDate(s string) string {
	m := bracketDateRe.FindStringSubmatch(s)
	if len(m) == 2 {
		return m[1]
	}
	return ""
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func listingIDFromURL(raw string) string {
	m := listingIDRe.FindStringSubmatch(raw)
	if len(m) == 2 {
		return m[1]
	}
	return ""
}

func normalizeSellerName(name string) string {
	return strings.TrimRight(strings.TrimSpace(name), ":")
}

func dedupe(values []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, v := range values {
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func lastTD(tr *html.Node) *html.Node {
	var last *html.Node
	for _, td := range findAll(tr, tag("td")) {
		last = td
	}
	return last
}
