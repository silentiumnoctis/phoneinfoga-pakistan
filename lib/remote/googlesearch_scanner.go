package remote

import (
	"github.com/sundowndev/dorkgen"
	"github.com/sundowndev/dorkgen/googlesearch"
	"github.com/sundowndev/phoneinfoga/v2/lib/number"
)

const Googlesearch = "googlesearch"

type googlesearchScanner struct{}

// GoogleSearchDork is the common format for dork requests
type GoogleSearchDork struct {
	Number string `json:"number" console:"-"`
	Dork   string `json:"dork" console:"-"`
	URL    string `json:"url" console:"URL"`
}

// GoogleSearchResponse is the output of Google search scanner.
// It contains all dorks created ordered by types.
type GoogleSearchResponse struct {
	SocialMedia         []*GoogleSearchDork `json:"social_media" console:"Social media,omitempty"`
	DisposableProviders []*GoogleSearchDork `json:"disposable_providers" console:"Disposable providers,omitempty"`
	Reputation          []*GoogleSearchDork `json:"reputation" console:"Reputation,omitempty"`
	Individuals         []*GoogleSearchDork `json:"individuals" console:"Individuals,omitempty"`
	General             []*GoogleSearchDork `json:"general" console:"General,omitempty"`
	PakistanSites       []*GoogleSearchDork `json:"pakistan_sites" console:"Pakistan Sites,omitempty"`
}

func NewGoogleSearchScanner() Scanner {
	return &googlesearchScanner{}
}

func (s *googlesearchScanner) Name() string {
	return Googlesearch
}

func (s *googlesearchScanner) Description() string {
	return "Generate several Google dork requests for a given phone number (Pakistan optimized)."
}

func (s *googlesearchScanner) DryRun(_ number.Number, _ ScannerOptions) error {
	return nil
}

func (s *googlesearchScanner) Run(n number.Number, _ ScannerOptions) (interface{}, error) {
	res := GoogleSearchResponse{
		SocialMedia:         getSocialMediaDorks(n),
		DisposableProviders: getDisposableProvidersDorks(n),
		Reputation:          getReputationDorks(n),
		Individuals:         getIndividualsDorks(n),
		General:             getGeneralDorks(n),
		PakistanSites:       getPakistanDorks(n),
	}

	return res, nil
}

func getDisposableProvidersDorks(number number.Number) (results []*GoogleSearchDork) {
	var dorks = []*googlesearch.GoogleSearch{
		dorkgen.NewGoogleSearch().
			Site("hs3x.com").
			InText(number.International),
		dorkgen.NewGoogleSearch().
			Site("receive-sms-now.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("smslisten.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("smsnumbersonline.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("freesmscode.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("catchsms.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("smstibo.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("smsreceiving.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("getfreesmsnumber.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("sellaite.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("receive-sms-online.info").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("receivesmsonline.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("receive-a-sms.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("sms-receive.net").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("receivefreesms.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("receive-sms.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("receivetxt.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("freephonenum.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("freesmsverification.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("receive-sms-online.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("smslive.co").
			InText(number.International).
			Or().
			InText(number.RawLocal),
	}

	for _, dork := range dorks {
		results = append(results, &GoogleSearchDork{
			Number: number.E164,
			Dork:   dork.String(),
			URL:    dork.URL(),
		})
	}

	return results
}

func getIndividualsDorks(number number.Number) (results []*GoogleSearchDork) {
	var dorks = []*googlesearch.GoogleSearch{
		dorkgen.NewGoogleSearch().
			Site("numinfo.net").
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("sync.me").
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("whocallsyou.de").
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("pastebin.com").
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("whycall.me").
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("locatefamily.com").
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("spytox.com").
			InText(number.RawLocal),
	}

	for _, dork := range dorks {
		results = append(results, &GoogleSearchDork{
			Number: number.E164,
			Dork:   dork.String(),
			URL:    dork.URL(),
		})
	}

	return results
}

func getSocialMediaDorks(number number.Number) (results []*GoogleSearchDork) {
	var dorks = []*googlesearch.GoogleSearch{
		// International Social Media - Pakistan mein bhi popular
		dorkgen.NewGoogleSearch().
			Site("facebook.com").
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("twitter.com").
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("instagram.com").
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("linkedin.com").
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal),
		// Pakistan mein popular: TikTok
		dorkgen.NewGoogleSearch().
			Site("tiktok.com").
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal),
		// YouTube - Pakistan ka #1 video platform
		dorkgen.NewGoogleSearch().
			Site("youtube.com").
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal),
		// WhatsApp groups/channels leaks
		dorkgen.NewGoogleSearch().
			Site("chat.whatsapp.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		// IMO - Pakistan mein bht popular
		dorkgen.NewGoogleSearch().
			Site("imo.im").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		// Snapchat
		dorkgen.NewGoogleSearch().
			Site("snapchat.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		// Telegram channels/groups
		dorkgen.NewGoogleSearch().
			Site("t.me").
			InText(number.International).
			Or().
			InText(number.RawLocal),
	}

	for _, dork := range dorks {
		results = append(results, &GoogleSearchDork{
			Number: number.E164,
			Dork:   dork.String(),
			URL:    dork.URL(),
		})
	}

	return results
}

func getReputationDorks(number number.Number) (results []*GoogleSearchDork) {
	var dorks = []*googlesearch.GoogleSearch{
		dorkgen.NewGoogleSearch().
			Site("whosenumber.info").
			InText(number.E164).
			InTitle("who called"),
		dorkgen.NewGoogleSearch().
			InTitle("Phone Fraud").
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("findwhocallsme.com").
			InText(number.E164).
			Or().
			InText(number.International),
		dorkgen.NewGoogleSearch().
			Site("yellowpages.ca").
			InText(number.E164),
		dorkgen.NewGoogleSearch().
			Site("phonenumbers.ie").
			InText(number.E164),
		dorkgen.NewGoogleSearch().
			Site("who-calledme.com").
			InText(number.E164),
		dorkgen.NewGoogleSearch().
			Site("usphonesearch.net").
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("whocalled.us").
			InURL(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("quinumero.info").
			InText(number.RawLocal).
			Or().
			InText(number.International),
		dorkgen.NewGoogleSearch().
			Site("uk.popularphotolook.com").
			InURL(number.RawLocal),
	}

	for _, dork := range dorks {
		results = append(results, &GoogleSearchDork{
			Number: number.E164,
			Dork:   dork.String(),
			URL:    dork.URL(),
		})
	}

	return results
}

func getGeneralDorks(number number.Number) (results []*GoogleSearchDork) {
	var dorks = []*googlesearch.GoogleSearch{
		dorkgen.NewGoogleSearch().
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal).
			Or().
			InText(number.Local),
		dorkgen.NewGoogleSearch().
			Group(dorkgen.NewGoogleSearch().
				Ext("doc").
				Or().
				Ext("docx").
				Or().
				Ext("odt").
				Or().
				Ext("pdf").
				Or().
				Ext("rtf").
				Or().
				Ext("sxw").
				Or().
				Ext("psw").
				Or().
				Ext("ppt").
				Or().
				Ext("pptx").
				Or().
				Ext("pps").
				Or().
				Ext("csv").
				Or().
				Ext("txt").
				Or().
				Ext("xls")).
			InText(number.International).
			Or().
			InText(number.E164).
			Or().
			InText(number.RawLocal),
	}

	for _, dork := range dorks {
		results = append(results, &GoogleSearchDork{
			Number: number.E164,
			Dork:   dork.String(),
			URL:    dork.URL(),
		})
	}

	return results
}

// getPakistanDorks - Pakistan specific sites aur directories
func getPakistanDorks(number number.Number) (results []*GoogleSearchDork) {
	var dorks = []*googlesearch.GoogleSearch{

		// ===== PAKISTAN DIRECTORIES & PHONE LOOKUP =====
		dorkgen.NewGoogleSearch().
			Site("pakdirectory.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("listpak.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("pakbiz.com.pk").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("hamariweb.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("yellowpages.com.pk").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("pakdestinations.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),

		// ===== PAKISTAN CLASSIFIEDS / ADS =====
		dorkgen.NewGoogleSearch().
			Site("olx.com.pk").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("zameen.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("pakwheels.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("rozee.pk").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("jang.com.pk").
			InText(number.International).
			Or().
			InText(number.RawLocal),

		// ===== PAKISTAN NEWS SITES =====
		dorkgen.NewGoogleSearch().
			Site("geo.tv").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("dawn.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("thenews.com.pk").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("arynews.tv").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("express.pk").
			InText(number.International).
			Or().
			InText(number.RawLocal),

		// ===== PAKISTAN FORUMS & COMMUNITIES =====
		dorkgen.NewGoogleSearch().
			Site("pkforum.net").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("siasat.pk").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("pakgamers.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),

		// ===== PAKISTAN SOCIAL - BIGO LIVE, SNACKVIDEO =====
		dorkgen.NewGoogleSearch().
			Site("bigo.tv").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("snackvideo.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),

		// ===== PAKISTAN E-COMMERCE =====
		dorkgen.NewGoogleSearch().
			Site("daraz.pk").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("shophive.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),

		// ===== TELECOM PAKISTAN =====
		// Jazzcash/Easypaisa leaks
		dorkgen.NewGoogleSearch().
			Site("jazzcash.com.pk").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("easypaisa.com.pk").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		// PTCL
		dorkgen.NewGoogleSearch().
			Site("ptcl.com.pk").
			InText(number.International).
			Or().
			InText(number.RawLocal),

		// ===== PASTEBIN / DATA LEAKS PAKISTAN =====
		dorkgen.NewGoogleSearch().
			Site("paste.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			Site("ghostbin.com").
			InText(number.International).
			Or().
			InText(number.RawLocal),
		dorkgen.NewGoogleSearch().
			InText(number.International).
			InText("pakistan").
			Or().
			InText(number.RawLocal).
			InText("pakistan"),
		dorkgen.NewGoogleSearch().
			InText(number.International).
			InText("karachi").
			Or().
			InText(number.RawLocal).
			InText("lahore").
			Or().
			InText(number.RawLocal).
			InText("islamabad"),
	}

	for _, dork := range dorks {
		results = append(results, &GoogleSearchDork{
			Number: number.E164,
			Dork:   dork.String(),
			URL:    dork.URL(),
		})
	}

	return results
}
