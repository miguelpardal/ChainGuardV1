package ledgerManager

import (
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// Rule Positive Results
const (
    R1_Pass = "AverageSpeedRule passed!"
    R2_Pass = "GeofencingRule passed!"
    R3_Pass = "OutlierRule passed!"
)

// Rule Negative Results
const (
    R1_Fail = "AverageSpeedRule failed :("
    R2_Fail = "GeofencingRule failed :("
    R3_Fail = "OutlierExclusionRule failed :("
)

const (
    PASS = true
    FAIL = false
)

// Rule interface that all rules must implement
type Rule interface {
    Evaluate(ctx contractapi.TransactionContextInterface, route *Route) (bool, error)
    GetPassDescription() string
    GetFailDescription() string
}

// Rule to check if movement speed between points is 120 km/h or less
type SpeedRule struct{}
// TODO TODO TODO - prepare for low distance - low time difference - high average speed points  
func (r *SpeedRule) Evaluate(ctx contractapi.TransactionContextInterface, route *Route) (bool, error) { 
    const speedLimitKmH = 120.0 // speed limit in km/h

    fmt.Println("Speed RULES")

    for i := 0; i < len(route.Points)-1; i++ {
        p1 := route.Points[i]
        p2 := route.Points[i+1]

        // Calculate distance between p1 and p2
        distance := haversine(p1.Position.Coordinates[0], p1.Position.Coordinates[1],
            p2.Position.Coordinates[0], p2.Position.Coordinates[1])

        // Calculate time difference in hours
        timeDiff := p2.Timestamp.Sub(p1.Timestamp).Hours()
        if timeDiff <= 0 { // Skip if time difference is zero or negative
            continue
        }

        // Calculate speed in km/h
        speed := distance / timeDiff
        
        fmt.Println("Speed is")
        fmt.Println(speed)
        fmt.Println("Distance is")
        fmt.Println(distance)
        fmt.Println("Time diference is")
        fmt.Println(timeDiff)

        // Check if speed exceeds limit
        if speed > speedLimitKmH {
            return FAIL, nil // Speed exceeded the limit
        }
    }

    return PASS, nil // All checked pairs are within speed limits
}
func (r *SpeedRule) GetPassDescription() string {
    return R1_Pass // Return the constant description for pass
}
func (r *SpeedRule) GetFailDescription() string {
    return R1_Fail // Return the constant description for fail
}

// Rule to check if movement speed between points is 120 km/h or less
type GeofencingRule struct{}

func (r *GeofencingRule) Evaluate(ctx contractapi.TransactionContextInterface, route *Route) (bool, error) { 
    const (
        PORTUGAL = "pt"
    )

    fmt.Println("GEOFENCES BLABLAB")

    for _, r := range route.Points {
        if r.CountryCode != PORTUGAL {
            return FAIL, nil
        }
    }

    return PASS, nil
}
func (r *GeofencingRule) GetPassDescription() string {
    return R2_Pass // Return the constant description for pass
}
func (r *GeofencingRule) GetFailDescription() string {
    return R2_Fail // Return the constant description for fail
}

// Rule to check for outliers in the route. 
// An outlier happens when, in three straight points:
// the first and third points are close to each other (within 50 km), 
// but the second point is far from both (more than 100 km away).
type OutlierRule struct{}

func (r *OutlierRule) Evaluate(ctx contractapi.TransactionContextInterface, route *Route) (bool, error) { 
    const (
		nearThresholdKm  = 50.0  // Distance threshold for the first and third points to be considered near each other
		outlierThresholdKm = 100.0 // Distance threshold for the second point to be considered an outlier
	)

	// Loop through all points in the route and evaluate consecutive triplets of points
	for i := 0; i < len(route.Points)-2; i++ {
		p1 := route.Points[i]     // First point
		p2 := route.Points[i+1]   // Second point (potential outlier)
		p3 := route.Points[i+2]   // Third point

		// Calculate distances between the points
		distanceP1P3 := haversine(p1.Position.Coordinates[0], p1.Position.Coordinates[1],
			p3.Position.Coordinates[0], p3.Position.Coordinates[1])

		distanceP1P2 := haversine(p1.Position.Coordinates[0], p1.Position.Coordinates[1],
			p2.Position.Coordinates[0], p2.Position.Coordinates[1])

		distanceP2P3 := haversine(p2.Position.Coordinates[0], p2.Position.Coordinates[1],
			p3.Position.Coordinates[0], p3.Position.Coordinates[1])


		// Check if the first and third points are within 50 km of each other
		if distanceP1P3 <= nearThresholdKm {
			// Check if the second point is more than 100 km away from both the first and third points
			if distanceP1P2 > outlierThresholdKm && distanceP2P3 > outlierThresholdKm {
				// Found an outlier point
				return FAIL, nil
			}
		}
	}

	// No outliers found
	return PASS, nil
}
func (r *OutlierRule) GetPassDescription() string {
    return R3_Pass // Return the constant description for pass
}
func (r *OutlierRule) GetFailDescription() string {
    return R3_Fail // Return the constant description for fail
}