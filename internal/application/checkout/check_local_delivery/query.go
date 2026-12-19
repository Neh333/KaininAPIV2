package check_local_delivery

type Query struct {
	Address string
}

type Result struct {
	Eligible      bool     `json:"eligible"`
	DistanceMiles *float64 `json:"distanceMiles,omitempty"`
	Message       string   `json:"message"`
}
