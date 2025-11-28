package ledgerManager

import "math"

// Earth radius in kilometers
const earthRadius = 6371.0 

// haversine calculates the distance between two points on the Earth given their latitude and longitude
func haversine(lon1, lat1, lon2, lat2 float64) float64 {
    // Convert degrees to radians
    lat1 = toRadians(lat1)
    lat2 = toRadians(lat2)
    lon1 = toRadians(lon1)
    lon2 = toRadians(lon2)

    // Haversine formula
    dlon := lon2 - lon1
    dlat := lat2 - lat1
    a := math.Pow(math.Sin(dlat/2), 2) + math.Cos(lat1)*math.Cos(lat2)*math.Pow(math.Sin(dlon/2), 2)
    c := 2 * math.Asin(math.Sqrt(a))
    return earthRadius * c // Distance in kilometers
}

// toRadians converts degrees to radians
func toRadians(degrees float64) float64 {
    return degrees * math.Pi / 180
}