package ledgerManager

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

func parseTimestamp(timestamp string) time.Time {
	const timeLayout = "Jan 2, 2006 @ 15:04:05.000"
	t, err := time.Parse(timeLayout, timestamp)
	if err != nil {
		fmt.Println("Error parsing timestamp:", err)
		return time.Time{}
	}
	return t
}

// AddPointsToLedger receives Points and saves them in the cooresponding Route. 
// Creates new Route if RouteID does not exist. 
// WARNING. Each new invocation needs different tx context for ledger to update. Do not invoke in loop with only one ctx being used. 
func (s *LedgerManagerContract) AddPointsToLedger(ctx contractapi.TransactionContextInterface, routeIDList, timestampList, countryCodeList []string, coordinatesList [][]float64) error {
    // Ensure all lists have the same length
    if len(routeIDList) != len(timestampList) || len(timestampList) != len(countryCodeList) || len(countryCodeList) != len(coordinatesList) {
        return fmt.Errorf("all input lists must have the same length")
    }

	// Group points by RouteID
    routePointsMap := make(map[string][]Point)
    for i := 0; i < len(routeIDList); i++ {
        point := Point{
            RouteID:    routeIDList[i],
            Timestamp:  parseTimestamp(timestampList[i]),
            Position: Position{
                Coordinates: [2]float64{coordinatesList[i][0], coordinatesList[i][1]},
            },
            CountryCode: countryCodeList[i],
        }
        routePointsMap[point.RouteID] = append(routePointsMap[point.RouteID], point)
    }

	// Iterate over each RouteID and update accordingly
    for routeID, points := range routePointsMap {

        // Retrieve the existing route
        routeJSON, err := ctx.GetStub().GetState(routeID)
        if err != nil {
            return fmt.Errorf("failed to read from world state for RouteID %s: %v", routeID, err)
        }

        var route Route
        if routeJSON != nil {
            fmt.Printf("Route %s exists, retrieving existing route\n", routeID)
            err = json.Unmarshal(routeJSON, &route)
            if err != nil {
                return fmt.Errorf("failed to unmarshal existing route JSON for RouteID %s: %v", routeID, err)
            }
        } else {
            fmt.Printf("Route %s does not exist, initializing a new route\n", routeID)
            route = Route{
                Points:  []Point{},
            }
        }

        // Ensure points were added in chronological order
        for _, point := range points {
            if len(route.Points) > 0 {
                mostRecentPoint := route.Points[len(route.Points)-1]
                if point.Timestamp.Before(mostRecentPoint.Timestamp) {
                    return fmt.Errorf("the new point's timestamp for RouteID %s is not more recent than the most recent point in the route", routeID)
                }
            }
            route.Points = append(route.Points, point)
        }

        // Generate certificates for the route
        certManager, err := GetLocCertificateManager()
        if err != nil {
            return fmt.Errorf("failed to get LocCertificateManager: %v", err)
        }

        err = certManager.AddCertificateToRoute(ctx, &route)
        if err != nil {
            return fmt.Errorf("failed to add certificate to route %s: %v", routeID, err)
        }

        // Marshal the updated route back to JSON
        updatedRouteJSON, err := json.Marshal(route)
        if err != nil {
            return fmt.Errorf("failed to marshal updated route JSON for RouteID %s: %v", routeID, err)
        }

        // Write the updated route back to the ledger
        err = ctx.GetStub().PutState(routeID, updatedRouteJSON)
        if err != nil {
            return fmt.Errorf("failed to write updated route to world state for RouteID %s: %v", routeID, err)
        }
    }

    return nil
}
