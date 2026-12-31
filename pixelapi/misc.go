package pixelapi

// Captcha stores the hCaptcha site keys for the registration form and for
// hotlink protection. A key is empty when that captcha is disabled
type Captcha struct {
	HCaptchaSiteKey        string `json:"hcaptcha_site_key"`
	HCaptchaHotlinkSiteKey string `json:"hcaptcha_hotlink_site_key"`
}

// GetMiscCaptcha gets the hCaptcha site keys from the pixelapi server
func (p *PixelAPI) GetMiscCaptcha() (resp Captcha, err error) {
	return resp, p.jsonRequest("GET", "misc/recaptcha", &resp)
}

// SiaPrice is the price of one siacoin
type SiaPrice struct {
	Price float64 `json:"price"`
}

// GetSiaPrice gets the price of one siacoin
func (p *PixelAPI) GetSiaPrice() (resp float64, err error) {
	var sp SiaPrice
	return sp.Price, p.jsonRequest("GET", "misc/sia_price", &sp)
}

type RateLimits struct {
	ServerOverload    bool `json:"server_overload"`
	SpeedLimit        int  `json:"speed_limit"`
	DownloadLimit     int  `json:"download_limit"`
	DownloadLimitUsed int  `json:"download_limit_used"`
	TransferLimit     int  `json:"transfer_limit"`
	TransferLimitUsed int  `json:"transfer_limit_used"`
}

func (p *PixelAPI) GetMiscRateLimits() (rl RateLimits, err error) {
	return rl, p.jsonRequest("GET", "misc/rate_limits", &rl)
}

type ClusterSpeed struct {
	ServerTX  int64 `json:"server_tx"`
	ServerRX  int64 `json:"server_rx"`
	CacheTX   int64 `json:"cache_tx"`
	CacheRX   int64 `json:"cache_rx"`
	StorageTX int64 `json:"storage_tx"`
	StorageRX int64 `json:"storage_rx"`
}

func (p *PixelAPI) GetMiscClusterSpeed() (s ClusterSpeed, err error) {
	return s, p.jsonRequest("GET", "misc/cluster_speed", &s)
}
