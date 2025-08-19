package pkg

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

var (
	ep        = "https://icanhazip.com"
	epVerbose = "https://whatsmyip.com/"

	ErrHttp = errors.New("HTTP error")
)

// Gets the current user's IP address.
func ICanHazIP(verbose bool, pretty bool) (string, error) {
	//If not verbose, then `icanhazip.com` is used
	if !verbose {
		ip, err := HttpGet(ep)
		if err != nil {
			return "", err
		}
		return string(ip), nil
	}

	//Verbose call; webscrape and get the results
	res, err := scrapeIPVerbose()
	if err != nil {
		return "", err
	}

	//Format the verbose IP info
	if pretty {
		out := fmt.Sprintf(`
IP: %s
Country: %s
Country Code: %s
Region: %s
City: %s
Postal: %s
Latitude: %f
Longitude: %f
Timezone: %s
`,
			res.IP, res.Country, res.CountryCode, res.Region, res.City, res.Postal, res.Lat, res.Long, res.Timezone,
		)
		return strings.TrimSpace(out), nil
	} else {
		j, err := json.Marshal(res)
		if err != nil {
			return "", err
		}
		return string(j), nil
	}
}

// Scrapes info about an IP using whatsmyip.com.
func scrapeIPVerbose() (*Result, error) {
	//Get initial data
	html, err := HttpGet(epVerbose)
	if err != nil {
		return nil, err
	}

	//Parse the DOM
	doc, err := goquery.NewDocumentFromReader(bytes.NewBuffer(html))
	if err != nil {
		log.Fatal(err)
	}

	//Get data from the page
	//The other data points are had via spans with the same class, all in a row
	ip := doc.Find("#ipv4").First().Text()
	rest := doc.Find(".details .pull-right").Nodes
	fetcher := func(idx int) string {
		return strings.TrimSpace(rest[idx].FirstChild.Data)
	}

	//Parse out the country and country code string
	country := fetcher(1)
	parenIdx := strings.Index(country, " (")
	cname := country[:parenIdx]
	ccode := country[parenIdx+2 : len(country)-1]

	//Parse out the lat and long from the latlong string
	//Errors are ignored
	latlong := fetcher(5)
	slashIdx := strings.Index(latlong, "/")
	lat, _ := strconv.ParseFloat(latlong[:slashIdx], 32)
	long, _ := strconv.ParseFloat(latlong[slashIdx+1:], 32)

	//Build the result object
	res := Result{
		IP:          strings.TrimSpace(ip),
		Country:     cname,
		CountryCode: ccode,
		Region:      fetcher(2),
		City:        fetcher(3),
		Postal:      fetcher(4),
		Lat:         float32(lat),
		Long:        float32(long),
		Timezone:    fetcher(6),
	}

	return &res, nil
}
