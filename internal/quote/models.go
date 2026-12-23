package quote

type apiQuote struct{
	Qod   string   `json:"q"`
	Author string   `json:"a"`

}

type Quote struct {
	Qod  string `json:"quote"`
	Author string `json:"author"`
}
