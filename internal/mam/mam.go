package mam

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
)

const (
	baseURL   = "https://www.myanonamouse.net"
	searchURL = baseURL + "/tor/js/loadSearchJSONbasic.php"
)

type SearchRequest struct {
	Tor       SearchRequestTor `json:"tor"`
	Thumbnail string           `json:"thumbnail"`
}

type SearchRequestTor struct {
	Text                  string   `json:"text"`
	SrchIn                []string `json:"srchIn"`
	SearchType            string   `json:"searchType"`
	SearchIn              string   `json:"searchIn"`
	Cat                   []string `json:"cat"`
	BrowseFlagsHideVsShow string   `json:"browseFlagsHideVsShow"`
	StartDate             string   `json:"startDate"`
	EndDate               string   `json:"endDate"`
	Hash                  string   `json:"hash"`
	SortType              string   `json:"sortType"`
	StartNumber           string   `json:"startNumber"`
}

type SearchResponse struct {
	Data       []TorrentItem `json:"data"`
	Total      int           `json:"total"`       // total number of results loaded for your search
	TotalFound int           `json:"total_found"` // total results found
}

type TorrentItem struct {
	Added             string  `json:"added"`
	AuthorInfo        string  `json:"author_info"` // JSON object of id:name pairs
	Bookmarked        *string `json:"bookmarked"`
	Browseflags       int     `json:"browseflags"`
	Cat               string  `json:"cat"` // html string for category
	Category          int     `json:"category"`
	Catname           string  `json:"catname"`
	Comments          int     `json:"comments"` // number of comments
	DL                string  `json:"dl"`
	Filetypes         string  `json:"filetypes"`
	FlVIP             int     `json:"fl_vip"`
	Free              int     `json:"free"`
	ID                int     `json:"id"`
	LangCode          string  `json:"lang_code"` // 3 letter ISO code for language
	Language          int     `json:"language"`
	Leechers          int     `json:"leechers"`
	MainCat           int     `json:"main_cat"`
	MySnatched        int     `json:"my_snatched"`
	NarratorInfo      string  `json:"narrator_info"` // JSON object of id:name pairs
	Numfiles          int     `json:"numfiles"`
	Owner             int     `json:"owner"`              // userid of the uploader
	OwnerName         string  `json:"owner_name"`         // username of the uploader
	PersonalFreeleech int     `json:"personal_freeleech"` // whether or not you have bought a torrent as a personal freeleech
	Seeders           int     `json:"seeders"`            // number of seeders
	SeriesInfo        string  `json:"series_info"`        // JSON object of id:name pairs
	Size              string  `json:"size"`
	Tags              string  `json:"tags"`
	TimesCompleted    int     `json:"times_completed"` // number of users who have fully snatched the torrent
	Title             string  `json:"title"`
	VIP               int     `json:"vip"`
}

func Search(query string) (SearchResponse, error) {
	var resp SearchResponse

	req := SearchRequest{
		Tor: SearchRequestTor{
			Text:                  query,
			SrchIn:                []string{"title", "author", "narrator"},
			SearchType:            "all",
			SearchIn:              "torrents",
			Cat:                   []string{"0"},
			BrowseFlagsHideVsShow: "0",
			StartDate:             "",
			EndDate:               "",
			Hash:                  "",
			SortType:              "default",
			StartNumber:           "0",
		},
		Thumbnail: "true",
	}

	jsonBody, err := json.Marshal(req)
	if err != nil {
		return resp, fmt.Errorf("error marshalling JSON: %w", err)
	}

	httpReq, err := http.NewRequest("POST", searchURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return resp, fmt.Errorf("error creating HTTP request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("User-Agent", "Mozilla/5.0")

	u, err := url.Parse(searchURL)
	if err != nil {
		log.Fatalf("error parsing URL: %v", err)
	}
	httpReq.AddCookie(&http.Cookie{
		Name:     "mam_id",
		Value:    os.Getenv("MAM_COOKIE"),
		Domain:   u.Hostname(),
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
	})

	httpClient := &http.Client{}
	httpResp, err := httpClient.Do(httpReq)
	if err != nil {
		return resp, fmt.Errorf("error sending HTTP request: %w", err)
	}

	defer httpResp.Body.Close()

	b, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return resp, fmt.Errorf("error reading response body: %w", err)
	}

	if err = json.Unmarshal(b, &resp); err != nil {
		return resp, fmt.Errorf("error decoding JSON response: %w", err)
	}

	return resp, nil
}
