package ledgerManager

import "time"

type Position struct {
	Coordinates [2]float64  `json:"coordinates"`
}
	
// A point is a snapshot of the state of an edge node (ex: chip in box of cherries) at a certain point in time
// it should be treated as false information until a certificate confirms its veracity
type Point struct {
	RouteID		   	   string	 `json:"route_id"`		// works as key in ledger key-value pair (RouteID-Route)
	Timestamp          time.Time `json:"timestamp"`
	Position           Position  `json:"position"`
	CountryCode        string    `json:"country_code"`
}

// RouteID is key of ledger key-value pair 
type Route struct {
	Points []Point					`json:"points"`
	Certificate *RouteCertificate	`json:"certificate"`
}

