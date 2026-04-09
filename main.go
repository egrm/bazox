package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"bazox/internal/bazos"
)

const userAgent = "Mozilla/5.0 (compatible; bazox/0.1; +https://github.com/egrm/bazox)"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printMainHelp(os.Stdout)
		return nil
	}

	switch args[0] {
	case "-h", "--help":
		printMainHelp(os.Stdout)
		return nil
	case "help":
		return runHelp(args[1:])
	case "search":
		if wantsHelp(args[1:]) {
			printSearchHelp(os.Stdout)
			return nil
		}
		return runSearch(args[1:])
	case "listing":
		if wantsHelp(args[1:]) {
			printListingHelp(os.Stdout)
			return nil
		}
		return runListing(args[1:])
	case "seller":
		if wantsHelp(args[1:]) {
			printSellerHelp(os.Stdout)
			return nil
		}
		return runSeller(args[1:])
	case "categories":
		if wantsHelp(args[1:]) {
			printCategoriesHelp(os.Stdout)
			return nil
		}
		return runCategories(args[1:])
	default:
		printMainHelp(os.Stderr)
		return usageError(args[0])
	}
}

func usageError(command string) error {
	if command == "" {
		return errors.New("usage: bazox <search|listing|seller|categories> [flags]")
	}
	return fmt.Errorf("unknown command %q", command)
}

func runHelp(args []string) error {
	if len(args) == 0 {
		printMainHelp(os.Stdout)
		return nil
	}

	switch args[0] {
	case "search":
		printSearchHelp(os.Stdout)
	case "listing":
		printListingHelp(os.Stdout)
	case "seller":
		printSellerHelp(os.Stdout)
	case "categories":
		printCategoriesHelp(os.Stdout)
	default:
		printMainHelp(os.Stderr)
		return fmt.Errorf("unknown help topic %q", args[0])
	}

	return nil
}

func runSearch(args []string) error {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	query := fs.String("query", "", "search query")
	category := fs.String("category", "www", "top-level category slug")
	postal := fs.String("postal", "", "postal code")
	radius := fs.Int("radius", 25, "radius in km")
	priceMin := fs.Int("min-price", 0, "minimum price in CZK")
	priceMax := fs.Int("max-price", 0, "maximum price in CZK")
	page := fs.Int("page", 0, "result page offset")
	order := fs.Int("order", 0, "Bazos sort order")
	input := fs.String("input", "", "read HTML from file instead of fetching")
	pretty := fs.Bool("pretty", false, "pretty JSON")
	if err := parseFlags(fs, args, printSearchHelp); err != nil {
		return err
	}

	var (
		html    []byte
		source  string
		pageURL string
		err     error
	)

	if *input != "" {
		html, err = os.ReadFile(*input)
		if err != nil {
			return err
		}
		source = "file"
		pageURL = *input
	} else {
		pageURL = buildSearchURL(*category, *query, *postal, *radius, *priceMin, *priceMax, *page, *order)
		html, err = fetch(context.Background(), http.MethodGet, pageURL, nil)
		if err != nil {
			return err
		}
		source = "live"
	}

	result, err := bazos.ParseSearchPage(pageURL, html)
	if err != nil {
		return err
	}

	out := map[string]any{
		"source": source,
		"url":    pageURL,
		"data":   result,
	}
	return writeJSON(out, *pretty)
}

func runListing(args []string) error {
	fs := flag.NewFlagSet("listing", flag.ContinueOnError)
	pageURL := fs.String("url", "", "listing URL")
	input := fs.String("input", "", "read HTML from file instead of fetching")
	pretty := fs.Bool("pretty", false, "pretty JSON")
	if err := parseFlags(fs, args, printListingHelp); err != nil {
		return err
	}
	if *pageURL == "" && *input == "" {
		printListingHelp(os.Stderr)
		return errors.New("listing requires --url or --input")
	}

	html, source, resolvedURL, err := loadDocument(*pageURL, *input)
	if err != nil {
		return err
	}
	result, err := bazos.ParseListingPage(resolvedURL, html)
	if err != nil {
		return err
	}
	out := map[string]any{"source": source, "url": resolvedURL, "data": result}
	return writeJSON(out, *pretty)
}

func runSeller(args []string) error {
	fs := flag.NewFlagSet("seller", flag.ContinueOnError)
	listingURL := fs.String("listing-url", "", "listing URL to derive seller from")
	idMail := fs.String("idmail", "", "seller mail ID")
	idPhone := fs.String("idphone", "", "seller phone ID")
	name := fs.String("name", "", "seller display name")
	input := fs.String("input", "", "read HTML from file instead of fetching")
	pretty := fs.Bool("pretty", false, "pretty JSON")
	if err := parseFlags(fs, args, printSellerHelp); err != nil {
		return err
	}

	if *input != "" {
		html, err := os.ReadFile(*input)
		if err != nil {
			return err
		}
		result, err := bazos.ParseSellerPage(*input, html)
		if err != nil {
			return err
		}
		return writeJSON(map[string]any{"source": "file", "url": *input, "data": result}, *pretty)
	}

	if *listingURL != "" {
		listingHTML, err := fetch(context.Background(), http.MethodGet, *listingURL, nil)
		if err != nil {
			return err
		}
		listing, err := bazos.ParseListingPage(*listingURL, listingHTML)
		if err != nil {
			return err
		}
		if listing.Seller == nil || listing.Seller.IDMail == "" || listing.Seller.IDPhone == "" {
			return errors.New("seller action not found on listing page")
		}
		*idMail = listing.Seller.IDMail
		*idPhone = listing.Seller.IDPhone
		if *name == "" {
			*name = listing.Seller.Name
		}
	}
	if *name == "" {
		*name = "seller"
	}

	if *idMail == "" || *idPhone == "" {
		printSellerHelp(os.Stderr)
		return errors.New("seller requires --listing-url or both --idmail and --idphone")
	}

	targetURL := bazos.BuildSellerURL(*idMail, *idPhone, *name)
	html, err := fetch(context.Background(), http.MethodGet, targetURL, nil)
	if err != nil {
		return err
	}
	result, err := bazos.ParseSellerPage(targetURL, html)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{"source": "live", "url": targetURL, "data": result}, *pretty)
}

func runCategories(args []string) error {
	fs := flag.NewFlagSet("categories", flag.ContinueOnError)
	input := fs.String("input", "", "read HTML from file instead of fetching")
	pretty := fs.Bool("pretty", false, "pretty JSON")
	if err := parseFlags(fs, args, printCategoriesHelp); err != nil {
		return err
	}

	pageURL := "https://www.bazos.cz/mapa-kategorie.php"
	html, source, resolvedURL, err := loadDocument(pageURL, *input)
	if err != nil {
		return err
	}
	result, err := bazos.ParseCategoryMap(resolvedURL, html)
	if err != nil {
		return err
	}
	return writeJSON(map[string]any{"source": source, "url": resolvedURL, "data": result}, *pretty)
}

func loadDocument(pageURL, input string) ([]byte, string, string, error) {
	if input != "" {
		html, err := os.ReadFile(input)
		return html, "file", input, err
	}
	html, err := fetch(context.Background(), http.MethodGet, pageURL, nil)
	return html, "live", pageURL, err
}

func buildSearchURL(category, query, postal string, radius, priceMin, priceMax, page, order int) string {
	base := "https://www.bazos.cz/search.php"
	if category != "" && category != "www" {
		base = fmt.Sprintf("https://%s.bazos.cz/", category)
	}
	params := url.Values{}
	params.Set("hledat", query)
	if category == "" || category == "www" {
		params.Set("rubriky", "www")
	}
	params.Set("hlokalita", postal)
	if radius > 0 {
		params.Set("humkreis", fmt.Sprintf("%d", radius))
	}
	if priceMin > 0 {
		params.Set("cenaod", fmt.Sprintf("%d", priceMin))
	} else {
		params.Set("cenaod", "")
	}
	if priceMax > 0 {
		params.Set("cenado", fmt.Sprintf("%d", priceMax))
	} else {
		params.Set("cenado", "")
	}
	if order > 0 {
		params.Set("order", fmt.Sprintf("%d", order))
	} else {
		params.Set("order", "")
	}
	if page > 0 {
		params.Set("crp", fmt.Sprintf("%d", page))
	}
	params.Set("kitx", "ano")
	return base + "?" + params.Encode()
}

func fetch(ctx context.Context, method, targetURL string, body io.Reader) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, targetURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	client := &http.Client{
		Timeout: 20 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			if len(via) > 0 {
				req.Header.Set("User-Agent", userAgent)
			}
			return nil
		},
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("request failed: %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func writeJSON(v any, pretty bool) error {
	enc := json.NewEncoder(os.Stdout)
	if pretty {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(v)
}

func parseFlags(fs *flag.FlagSet, args []string, help func(io.Writer)) error {
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		help(os.Stderr)
		return err
	}
	return nil
}

func wantsHelp(args []string) bool {
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			return true
		}
	}
	return false
}

func printMainHelp(w io.Writer) {
	fmt.Fprint(w, `bazox scrapes bazos.cz into compact JSON for humans and agents.

Usage:
  bazox <command> [flags]
  bazox help [command]

Commands:
  search      Search listings by query, category, location, and price
  listing     Fetch one listing with full details and seller reference
  seller      Fetch seller ratings and the seller's other listings
  categories  Fetch the full Bazos category map

Output:
  Compact JSON by default
  Use --pretty for indented JSON
  Many commands accept --input to parse saved HTML instead of fetching live pages

Examples:
  bazox search --query macbook --category pc --postal 12800 --radius 25
  bazox search --query iphone --category mobil --min-price 5000 --max-price 15000
  bazox listing --url https://pc.bazos.cz/inzerat/217044823/novy-apple-macbook-air-13-m3512gb8gbzaruka-apple-2027.php
  bazox seller --listing-url https://pc.bazos.cz/inzerat/217044823/novy-apple-macbook-air-13-m3512gb8gbzaruka-apple-2027.php
  bazox categories --pretty

Run 'bazox help <command>' for command-specific help.
`)
}

func printSearchHelp(w io.Writer) {
	fmt.Fprint(w, `Usage:
  bazox search [flags]

Search live Bazos listings or parse a saved search-result page.

Flags:
  --query string       Search query text
  --category string    Top-level category slug, for example www, pc, mobil, auto (default: www)
  --postal string      Postal code used for proximity filtering
  --radius int         Radius in km around --postal (default: 25)
  --min-price int      Minimum price in CZK
  --max-price int      Maximum price in CZK
  --page int           Raw Bazos page offset (crp)
  --order int          Raw Bazos sort order value
  --input string       Read HTML from a saved file instead of fetching live data
  --pretty             Pretty-print JSON output

Examples:
  bazox search --query macbook --category pc --postal 12800 --radius 25
  bazox search --query iphone --category mobil --min-price 7000 --max-price 18000
  bazox search --input testdata/bazos/search-macbook-pc-prague.html --pretty
`)
}

func printListingHelp(w io.Writer) {
	fmt.Fprint(w, `Usage:
  bazox listing [flags]

Fetch one listing with title, description, price, location, images, and seller reference.

Flags:
  --url string         Listing URL to fetch live
  --input string       Read listing HTML from a saved file instead of fetching live data
  --pretty             Pretty-print JSON output

Examples:
  bazox listing --url https://pc.bazos.cz/inzerat/217044823/novy-apple-macbook-air-13-m3512gb8gbzaruka-apple-2027.php
  bazox listing --input testdata/bazos/listing-macbook-air.html --pretty
`)
}

func printSellerHelp(w io.Writer) {
	fmt.Fprint(w, `Usage:
  bazox seller [flags]

Fetch seller ratings and the seller's other listings.
You can derive seller IDs from a listing URL, or pass them directly.

Flags:
  --listing-url string Derive seller information from a listing URL
  --idmail string      Seller mail ID
  --idphone string     Seller phone ID
  --name string        Seller display name, optional when using --listing-url
  --input string       Read seller HTML from a saved file instead of fetching live data
  --pretty             Pretty-print JSON output

Notes:
  Phone reveal is not included. Bazos gates that behind a verified-user flow.

Examples:
  bazox seller --listing-url https://pc.bazos.cz/inzerat/217044823/novy-apple-macbook-air-13-m3512gb8gbzaruka-apple-2027.php
  bazox seller --idmail 7982146 --idphone 7322975 --name "CELÁ NABÍDKA ZDE"
  bazox seller --input testdata/bazos/seller-profile-macbook-air.html --pretty
`)
}

func printCategoriesHelp(w io.Writer) {
	fmt.Fprint(w, `Usage:
  bazox categories [flags]

Fetch the full Bazos category map, including top-level groups, optional section headers,
and leaf categories.

Flags:
  --input string       Read category-map HTML from a saved file instead of fetching live data
  --pretty             Pretty-print JSON output

Examples:
  bazox categories
  bazox categories --pretty
  bazox categories --input testdata/bazos/category-map.html
`)
}
