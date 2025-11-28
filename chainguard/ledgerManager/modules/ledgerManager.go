package ledgerManager

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// LedgerManagerContract provides functions for managing basic data operations in the ledger
type LedgerManagerContract struct {
	contractapi.Contract
}

// GetCertificateDetails receives a routeID and returns a string with all details of the certificate (passed and failed rules)
func (s *LedgerManagerContract) GetCertificateDetails(ctx contractapi.TransactionContextInterface, routeID string) ([]string, error) {
	routeJSON, err := ctx.GetStub().GetState(routeID)
	if err != nil {
		return nil, fmt.Errorf("failed to read from world state: %v", err)
	}
	if routeJSON == nil {
		return nil, fmt.Errorf("route with ID %s does not exist", routeID)
	}

	// Unmarshal the JSON data into a Route struct
	var route Route
	err = json.Unmarshal(routeJSON, &route)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal route: %v", err)
	}

	certManager, err := GetLocCertificateManager()
	if err != nil {
		return nil, fmt.Errorf("failed to get LocCertificateManager: %v", err)
	}

	results, err := certManager.GetCertificateDetails(ctx, &route)
	if err != nil {
		return nil, fmt.Errorf("failed to get certificate details: %v", err)
	}

	return results, nil
}

// UpdateRouteID updates the RouteID of a point identified by the key
func (s *LedgerManagerContract) UpdateRouteID(ctx contractapi.TransactionContextInterface, key string, newRouteID string) error {
	// Retrieve the current state of the point
	pointJSON, err := ctx.GetStub().GetState(key)
	if err != nil {
		return fmt.Errorf("failed to read from world state: %v", err)
	}
	if pointJSON == nil {
		return fmt.Errorf("point with key %s does not exist", key)
	}

	// Unmarshal the current state into a Point struct
	var point Point
	err = json.Unmarshal(pointJSON, &point)
	if err != nil {
		return fmt.Errorf("failed to unmarshal point: %v", err)
	}

	// Update the RouteID
	point.RouteID = newRouteID

	// Marshal the updated point back to JSON
	updatedPointJSON, err := json.Marshal(point)
	if err != nil {
		return fmt.Errorf("failed to marshal updated point: %v", err)
	}

	// Write the updated state back to the ledger
	err = ctx.GetStub().PutState(key, updatedPointJSON)
	if err != nil {
		return fmt.Errorf("failed to update point in world state: %v", err)
	}

	return nil
}

// DeleteRoute deletes a given asset from the world state.
func (s *LedgerManagerContract) DeleteRoute(ctx contractapi.TransactionContextInterface, routeID string) error {
	exists, err := s.RouteExists(ctx, routeID)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("the asset %s does not exist", routeID)
	}

	return ctx.GetStub().DelState(routeID)
}

// RouteExists returns true when a Route with the given ID exists in the world state
func (s *LedgerManagerContract) RouteExists(ctx contractapi.TransactionContextInterface, routeID string) (bool, error) {
	routeJSON, err := ctx.GetStub().GetState(routeID)
	if err != nil {
		return false, fmt.Errorf("failed to read from world state: %v", err)
	}

	return routeJSON != nil, nil
}

// GetAllAssets returns all assets found in world state. 
func (s *LedgerManagerContract) GetAllRoutes(ctx contractapi.TransactionContextInterface) ([]*Route, error) {
	// range query with empty string for startKey and endKey does an
	// open-ended query of all assets in the chaincode namespace.
	resultsIterator, err := ctx.GetStub().GetStateByRange("", "")
	if err != nil {
		return nil, err
	}
	defer resultsIterator.Close()

	var routes []*Route
	for resultsIterator.HasNext() {
		queryResponse, err := resultsIterator.Next()
		if err != nil {
			return nil, fmt.Errorf("failed to iterate over points array: %v", err)
		}

		var route Route
		err = json.Unmarshal(queryResponse.Value, &route)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal point: %v", err)
		}
		routes = append(routes, &route)
	}

	return routes, nil
}

// GetRawHistoryForKey returns the raw history of transactions for a given key of a key-value pair.
func (s *LedgerManagerContract) GetRawHistoryForKey(ctx contractapi.TransactionContextInterface, key string) (string, error) {
	resultsIterator, err := ctx.GetStub().GetHistoryForKey(key)
	if err != nil {
		return "", fmt.Errorf("failed to retrieve history for key: %v", err)
	}
	defer resultsIterator.Close()

	var history []string
	for resultsIterator.HasNext() {
		response, err := resultsIterator.Next()
		if err != nil {
			return "", fmt.Errorf("failed to process history item: %v", err)
		}

		txDetails := fmt.Sprintf("TxID: %s, Timestamp: %s",
			response.TxId, response.Timestamp)

		history = append(history, txDetails)
	}

	historyJSON, err := json.Marshal(history)
	if err != nil {
		return "", fmt.Errorf("failed to encode history to JSON: %v", err)
	}

	return string(historyJSON), nil
}

// EraseAllLedger deletes all key-value pairs from the world state.
// ⚠️ WARNING: This operation is irreversible and will remove all data from the ledger.
func (s *LedgerManagerContract) EraseAllLedger(ctx contractapi.TransactionContextInterface) error {
    // Retrieve all keys in the world state
    resultsIterator, err := ctx.GetStub().GetStateByRange("", "")
    if err != nil {
        return fmt.Errorf("failed to get state by range: %v", err)
    }
    defer resultsIterator.Close()

    // Iterate over each key and delete it
    for resultsIterator.HasNext() {
        queryResponse, err := resultsIterator.Next()
        if err != nil {
            return fmt.Errorf("failed to iterate over keys: %v", err)
        }

        // Delete the current key
        err = ctx.GetStub().DelState(queryResponse.Key)
        if err != nil {
            return fmt.Errorf("failed to delete key %s: %v", queryResponse.Key, err)
        }
    }

    return nil
}
