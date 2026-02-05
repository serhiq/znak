package expire

// ExpireRequest запрос на проверку срока годности
type ExpireRequest struct {
	Code string `json:"code"`
}

// ExpireResponse ответ с информацией о сроке годности
type ExpireResponse struct {
	OK            bool  `json:"ok"`
	Expired       bool  `json:"expired,omitempty"`
	ExpireMs      int64 `json:"expire_ms,omitempty"`
	CheckMs       int64 `json:"check_ms,omitempty"`
	SecondsLeft   int64 `json:"seconds_left,omitempty"`
	HasExpiration bool  `json:"has_expiration,omitempty"`
}
