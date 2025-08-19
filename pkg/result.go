package pkg

// Holds the result of a verbose IP address request.
type Result struct {
	IP          string  `json:"ip"`
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	Region      string  `json:"region"`
	City        string  `json:"city"`
	Postal      string  `json:"postal"`
	Lat         float32 `json:"lat"`
	Long        float32 `json:"long"`
	Timezone    string  `json:"timezone"`
}
