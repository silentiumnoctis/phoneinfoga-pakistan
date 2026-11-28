package remote

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/sundowndev/phoneinfoga/v2/lib/number"
)

const Pakistan = "pakistan"

type pakistanScanner struct{}

type TruecallerData struct {
	Name      string `json:"name,omitempty"       console:"Name (Truecaller),omitempty"`
	Carrier   string `json:"tc_carrier,omitempty" console:"Carrier (Truecaller),omitempty"`
	City      string `json:"tc_city,omitempty"    console:"City (Truecaller),omitempty"`
	Country   string `json:"tc_country,omitempty" console:"Country (Truecaller),omitempty"`
	IsSpam    bool   `json:"is_spam"              console:"Spam Flag"`
	SpamScore int    `json:"spam_score,omitempty" console:"Spam Score,omitempty"`
	SpamType  string `json:"spam_type,omitempty"  console:"Spam Type,omitempty"`
	Email     string `json:"email,omitempty"      console:"Email (Truecaller),omitempty"`
}

type PakistanScannerResponse struct {
	// Offline carrier info
	Carrier      string `json:"carrier"       console:"Carrier"`
	CarrierShort string `json:"carrier_short" console:"Carrier Code"`
	NumberType   string `json:"number_type"   console:"Number Type"`
	Region       string `json:"region"        console:"Region"`
	City         string `json:"city,omitempty" console:"City,omitempty"`
	IsValid      bool   `json:"is_valid"      console:"Valid PK Number"`
	IsMobile     bool   `json:"is_mobile"     console:"Mobile"`
	Prefix       string `json:"prefix"        console:"Prefix"`
	// Truecaller live data
	Truecaller *TruecallerData `json:"truecaller,omitempty" console:"--- Truecaller Data ---,omitempty"`
	// Fallback URLs
	TruecallerURL string `json:"truecaller_url" console:"Truecaller URL"`
	SyncMeURL     string `json:"syncme_url"     console:"Sync.me URL"`
}

// ── Carrier prefix tables ─────────────────────────────────────

var pkCarrierMap = map[string]struct{ Name, Short string }{
	"0300": {"Jazz (Mobilink)", "JAZZ"},  "0301": {"Jazz (Mobilink)", "JAZZ"},
	"0302": {"Jazz (Mobilink)", "JAZZ"},  "0303": {"Jazz (Mobilink)", "JAZZ"},
	"0304": {"Jazz (Mobilink)", "JAZZ"},  "0305": {"Jazz (Mobilink)", "JAZZ"},
	"0306": {"Jazz (Mobilink)", "JAZZ"},  "0307": {"Jazz (Mobilink)", "JAZZ"},
	"0308": {"Jazz (Mobilink)", "JAZZ"},  "0309": {"Jazz (Mobilink)", "JAZZ"},
	"0310": {"Zong (China Mobile)", "ZONG"}, "0311": {"Zong (China Mobile)", "ZONG"},
	"0312": {"Zong (China Mobile)", "ZONG"}, "0313": {"Zong (China Mobile)", "ZONG"},
	"0314": {"Zong (China Mobile)", "ZONG"}, "0315": {"Zong (China Mobile)", "ZONG"},
	"0316": {"Zong (China Mobile)", "ZONG"}, "0317": {"Zong (China Mobile)", "ZONG"},
	"0318": {"Zong (China Mobile)", "ZONG"}, "0319": {"Zong (China Mobile)", "ZONG"},
	"0320": {"Warid / Jazz", "WARID"}, "0321": {"Warid / Jazz", "WARID"},
	"0322": {"Warid / Jazz", "WARID"}, "0323": {"Warid / Jazz", "WARID"},
	"0324": {"Warid / Jazz", "WARID"}, "0325": {"Warid / Jazz", "WARID"},
	"0326": {"Warid / Jazz", "WARID"}, "0327": {"Warid / Jazz", "WARID"},
	"0328": {"Warid / Jazz", "WARID"}, "0329": {"Warid / Jazz", "WARID"},
	"0330": {"Ufone (PTML)", "UFONE"}, "0331": {"Ufone (PTML)", "UFONE"},
	"0332": {"Ufone (PTML)", "UFONE"}, "0333": {"Ufone (PTML)", "UFONE"},
	"0334": {"Ufone (PTML)", "UFONE"}, "0335": {"Ufone (PTML)", "UFONE"},
	"0336": {"Ufone (PTML)", "UFONE"}, "0337": {"Ufone (PTML)", "UFONE"},
	"0338": {"Ufone (PTML)", "UFONE"}, "0339": {"Ufone (PTML)", "UFONE"},
	"0340": {"Telenor Pakistan", "TELENOR"}, "0341": {"Telenor Pakistan", "TELENOR"},
	"0342": {"Telenor Pakistan", "TELENOR"}, "0343": {"Telenor Pakistan", "TELENOR"},
	"0344": {"Telenor Pakistan", "TELENOR"}, "0345": {"Telenor Pakistan", "TELENOR"},
	"0346": {"Telenor Pakistan", "TELENOR"}, "0347": {"Telenor Pakistan", "TELENOR"},
	"0348": {"Telenor Pakistan", "TELENOR"}, "0349": {"Telenor Pakistan", "TELENOR"},
	"0370": {"SCO (SCOM) - AJK/GB", "SCO"}, "0371": {"SCO (SCOM) - AJK/GB", "SCO"},
	"0372": {"SCO (SCOM) - AJK/GB", "SCO"}, "0373": {"SCO (SCOM) - AJK/GB", "SCO"},
	"0374": {"SCO (SCOM) - AJK/GB", "SCO"}, "0375": {"SCO (SCOM) - AJK/GB", "SCO"},
	"0376": {"SCO (SCOM) - AJK/GB", "SCO"}, "0377": {"SCO (SCOM) - AJK/GB", "SCO"},
	"0378": {"SCO (SCOM) - AJK/GB", "SCO"}, "0379": {"SCO (SCOM) - AJK/GB", "SCO"},
}

var ptclCityMap = map[string]string{
	"021": "Karachi",              "022": "Hyderabad",    "023": "Mirpurkhas",
	"024": "Nawabshah",            "025": "Sukkur",       "026": "Larkana",
	"041": "Faisalabad",           "042": "Lahore",       "044": "Sheikhupura",
	"045": "Okara",                "046": "Sahiwal",      "047": "Sargodha",
	"048": "Gujrat",               "049": "Narowal",
	"051": "Islamabad/Rawalpindi", "052": "Sialkot",      "053": "Gujranwala",
	"054": "Hafizabad",            "055": "Gujranwala",
	"061": "Multan",               "062": "Bahawalpur",   "064": "Rahim Yar Khan",
	"066": "Dera Ghazi Khan",
	"081": "Quetta",               "083": "Khuzdar",
	"091": "Peshawar",             "092": "Mardan",       "093": "Swabi",
	"094": "Dir",                  "095": "Chitral",
}

// ── Truecaller API response structs ──────────────────────────

type tcPhone struct {
	Carrier string `json:"carrier"`
	Type    string `json:"numberType"`
}

type tcAddress struct {
	City        string `json:"city"`
	CountryCode string `json:"countryCode"`
}

type tcInternetAddr struct {
	ID      string `json:"id"`
	Service string `json:"service"`
}

type tcSpam struct {
	IsSpam    bool   `json:"isSpam"`
	SpamScore int    `json:"spamScore"`
	SpamType  string `json:"spamType"`
}

type tcEntry struct {
	Name              string           `json:"name"`
	Phones            []tcPhone        `json:"phones"`
	Addresses         []tcAddress      `json:"addresses"`
	InternetAddresses []tcInternetAddr `json:"internetAddresses"`
	SpamInfo          tcSpam           `json:"spamInfo"`
}

type tcResponse struct {
	Data []tcEntry `json:"data"`
}

// ── Scanner methods ───────────────────────────────────────────

func NewPakistanScanner() Scanner { return &pakistanScanner{} }

func (s *pakistanScanner) Name() string { return Pakistan }

func (s *pakistanScanner) Description() string {
	return "Pakistan scanner: carrier detection + Truecaller live lookup (set TRUECALLER_TOKEN in .env)"
}

func (s *pakistanScanner) DryRun(n number.Number, _ ScannerOptions) error {
	if n.Country != "PK" {
		return fmt.Errorf("not a Pakistani number (country: %s)", n.Country)
	}
	return nil
}

func (s *pakistanScanner) Run(n number.Number, _ ScannerOptions) (interface{}, error) {
	res := PakistanScannerResponse{}

	rawLocal := n.RawLocal
	if rawLocal == "" {
		return res, fmt.Errorf("no local number")
	}

	// ── Offline carrier detection ─────────────────────────────
	prefix4 := ""
	prefix3 := ""
	if len(rawLocal) >= 4 {
		prefix4 = rawLocal[:4]
	}
	if len(rawLocal) >= 3 {
		prefix3 = rawLocal[:3]
	}

	res.IsValid = (n.Country == "PK")

	if strings.HasPrefix(rawLocal, "03") && len(rawLocal) == 11 {
		res.IsMobile   = true
		res.NumberType = "Mobile"
		res.Region     = "Pakistan"
		res.Prefix     = prefix4
		if info, ok := pkCarrierMap[prefix4]; ok {
			res.Carrier      = info.Name
			res.CarrierShort = info.Short
		} else {
			res.Carrier      = "Unknown Pakistani Carrier"
			res.CarrierShort = "UNKNOWN"
		}
	} else {
		res.IsMobile   = false
		res.NumberType = "Landline (PTCL)"
		res.Prefix     = prefix3
		res.Carrier      = "PTCL / Landline"
		res.CarrierShort = "PTCL"
		if city, ok := ptclCityMap[prefix3]; ok {
			res.City   = city
			res.Region = city
		} else {
			res.Region = "Pakistan"
		}
	}

	// ── Fallback URLs ─────────────────────────────────────────
	rawNum := strings.TrimPrefix(n.E164, "+")
	res.TruecallerURL = fmt.Sprintf("https://www.truecaller.com/search/pk/%s", rawLocal)
	res.SyncMeURL     = fmt.Sprintf("https://sync.me/search/?number=%s", rawNum)

	// ── Truecaller live lookup ────────────────────────────────
	token := os.Getenv("TRUECALLER_TOKEN")
	if token == "" {
		// Try reading from .env file in current dir
		token = readEnvFile("TRUECALLER_TOKEN")
	}

	if token != "" {
		tcData, err := queryTruecaller(n.E164, token)
		if err == nil {
			res.Truecaller = tcData
		}
	}

	return res, nil
}

// queryTruecaller calls Truecaller search API and returns parsed data
func queryTruecaller(e164, token string) (*TruecallerData, error) {
	// Try both regional endpoints
	endpoints := []string{
		"https://search5-noneu.truecaller.com/v2/search",
		"https://search5.truecaller.com/v2/search",
	}

	countryCode := "PK"
	// Strip + for the query
	q := strings.TrimPrefix(e164, "+")

	var lastErr error
	for _, base := range endpoints {
		url := fmt.Sprintf("%s?q=%s&countryCode=%s&type=4&locAddr=&encoding=json", base, q, countryCode)

		client := &http.Client{Timeout: 10 * time.Second}
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			lastErr = err
			continue
		}

		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("User-Agent", "Truecaller/11.75.5 (Android; 10; Build/QP1A; en)")
		req.Header.Set("clientId", "android-app-v5")
		req.Header.Set("Accept-Encoding", "gzip")
		req.Header.Set("Accept", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == 401 || resp.StatusCode == 403 {
			return nil, fmt.Errorf("invalid/expired token (HTTP %d) — run: phoneinfoga-pk truecaller-login", resp.StatusCode)
		}
		if resp.StatusCode != 200 {
			lastErr = fmt.Errorf("truecaller HTTP %d", resp.StatusCode)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			lastErr = err
			continue
		}

		var tcResp tcResponse
		if err := json.Unmarshal(body, &tcResp); err != nil {
			lastErr = err
			continue
		}

		if len(tcResp.Data) == 0 {
			return nil, fmt.Errorf("no truecaller data found")
		}

		entry := tcResp.Data[0]
		data := &TruecallerData{
			Name:      entry.Name,
			IsSpam:    entry.SpamInfo.IsSpam,
			SpamScore: entry.SpamInfo.SpamScore,
			SpamType:  entry.SpamInfo.SpamType,
		}

		if len(entry.Phones) > 0 {
			data.Carrier = entry.Phones[0].Carrier
		}
		if len(entry.Addresses) > 0 {
			data.City    = entry.Addresses[0].City
			data.Country = entry.Addresses[0].CountryCode
		}
		for _, ia := range entry.InternetAddresses {
			if ia.Service == "email" && ia.ID != "" {
				data.Email = ia.ID
				break
			}
		}

		return data, nil
	}

	return nil, lastErr
}

// readEnvFile reads a key from a .env file in the current directory
func readEnvFile(key string) string {
	data, err := os.ReadFile(".env")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, key+"=") {
			val := strings.TrimPrefix(line, key+"=")
			return strings.Trim(val, `"'`)
		}
	}
	return ""
}
