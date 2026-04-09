package bazos

type SearchPage struct {
	Title        string        `json:"title"`
	Category     *CategoryRef  `json:"category,omitempty"`
	AppliedQuery SearchQuery   `json:"applied_query"`
	Pagination   Pagination    `json:"pagination"`
	Sidebar      []CategoryRef `json:"sidebar_categories,omitempty"`
	Listings     []ListingCard `json:"listings"`
}

type SearchQuery struct {
	Text        string `json:"text,omitempty"`
	PostalCode  string `json:"postal_code,omitempty"`
	RadiusKM    int    `json:"radius_km,omitempty"`
	PriceMinCZK int    `json:"price_min_czk,omitempty"`
	PriceMaxCZK int    `json:"price_max_czk,omitempty"`
}

type Pagination struct {
	Summary       string `json:"summary,omitempty"`
	ShowingFrom   int    `json:"showing_from,omitempty"`
	ShowingTo     int    `json:"showing_to,omitempty"`
	TotalListings int    `json:"total_listings,omitempty"`
	CurrentPage   int    `json:"current_page,omitempty"`
	NextPageURL   string `json:"next_page_url,omitempty"`
}

type ListingPage struct {
	ID               string        `json:"id,omitempty"`
	Title            string        `json:"title"`
	PriceCZK         int           `json:"price_czk,omitempty"`
	PriceText        string        `json:"price_text,omitempty"`
	Location         *Location     `json:"location,omitempty"`
	Description      string        `json:"description,omitempty"`
	Breadcrumbs      []Breadcrumb  `json:"breadcrumbs,omitempty"`
	Sidebar          []CategoryRef `json:"sidebar_categories,omitempty"`
	PublishedAt      string        `json:"published_at,omitempty"`
	Views            int           `json:"views,omitempty"`
	Images           []string      `json:"images,omitempty"`
	SimilarSearchURL string        `json:"similar_search_url,omitempty"`
	Seller           *SellerRef    `json:"seller,omitempty"`
}

type SellerPage struct {
	Name           string         `json:"name,omitempty"`
	IDMail         string         `json:"idmail,omitempty"`
	IDPhone        string         `json:"idphone,omitempty"`
	RatingsTotal   int            `json:"ratings_total,omitempty"`
	ListingsTotal  int            `json:"listings_total,omitempty"`
	Ratings        []SellerRating `json:"ratings,omitempty"`
	Listings       []ListingCard  `json:"listings,omitempty"`
	NextRatingsURL string         `json:"next_ratings_url,omitempty"`
}

type SellerRef struct {
	Name    string `json:"name,omitempty"`
	IDMail  string `json:"idmail,omitempty"`
	IDPhone string `json:"idphone,omitempty"`
	URL     string `json:"url,omitempty"`
}

type SellerRating struct {
	Author    string `json:"author,omitempty"`
	AuthorURL string `json:"author_url,omitempty"`
	Text      string `json:"text,omitempty"`
	Type      string `json:"type,omitempty"`
	Date      string `json:"date,omitempty"`
	MaskedIP  string `json:"masked_ip,omitempty"`
}

type ListingCard struct {
	ID          string     `json:"id,omitempty"`
	Title       string     `json:"title"`
	URL         string     `json:"url"`
	PriceCZK    int        `json:"price_czk,omitempty"`
	PriceText   string     `json:"price_text,omitempty"`
	Location    *Location  `json:"location,omitempty"`
	Description string     `json:"description,omitempty"`
	PublishedAt string     `json:"published_at,omitempty"`
	Views       int        `json:"views,omitempty"`
	ImageURL    string     `json:"image_url,omitempty"`
	Seller      *SellerRef `json:"seller,omitempty"`
}

type CategoryMap struct {
	Categories []CategoryGroup `json:"categories"`
}

type CategoryGroup struct {
	Name       string            `json:"name"`
	URL        string            `json:"url"`
	Sections   []CategorySection `json:"sections,omitempty"`
	Categories []CategoryRef     `json:"categories,omitempty"`
}

type CategorySection struct {
	Name       string        `json:"name"`
	URL        string        `json:"url,omitempty"`
	Categories []CategoryRef `json:"categories"`
}

type CategoryRef struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Breadcrumb struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

type Location struct {
	Region     string `json:"region,omitempty"`
	PostalCode string `json:"postal_code,omitempty"`
}
