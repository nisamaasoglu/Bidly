package openrtb

type BidRequest struct {
	ID     string  `json:"id"`
	Imp    []Imp   `json:"imp"`
	Device *Device `json:"device,omitempty"`
	User   *User   `json:"user,omitempty"`
	App    *App    `json:"app,omitempty"`
	TMax   int     `json:"tmax,omitempty"`
}

type Imp struct {
	ID          string  `json:"id"`
	BidFloor    float64 `json:"bidfloor,omitempty"`
	BidFloorCur string  `json:"bidfloorcur,omitempty"`
	Banner      *Banner `json:"banner,omitempty"`
}

type Banner struct {
	W int `json:"w"`
	H int `json:"h"`
}

type Device struct {
	OS  string `json:"os,omitempty"`
	Geo *Geo   `json:"geo,omitempty"`
}

type Geo struct {
	Country string `json:"country,omitempty"`
}

type User struct {
	ID string `json:"id,omitempty"`
}

type App struct {
	ID     string `json:"id,omitempty"`
	Bundle string `json:"bundle,omitempty"`
}

type BidResponse struct {
	ID      string    `json:"id"`
	SeatBid []SeatBid `json:"seatbid"`
	Cur     string    `json:"cur"`
}

type SeatBid struct {
	Bid  []Bid  `json:"bid"`
	Seat string `json:"seat,omitempty"`
}

type Bid struct {
	ID    string  `json:"id"`
	ImpID string  `json:"impid"`
	Price float64 `json:"price"`
	AdID  string  `json:"adid,omitempty"`
	CrID  string  `json:"crid,omitempty"`
	NURL  string  `json:"nurl,omitempty"`
	AdM   string  `json:"adm,omitempty"`
}
