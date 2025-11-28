package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// CallerContract provides functions for interacting with the Asset chaincode
type UserContract struct {
	contractapi.Contract
}

// A claim is a snapshot of the state of an edge node (ex: chip in box of cherries) at a certain point in time
// 		it should be treated as false information until a certificate confirms its veracity
// Insert struct field in alphabetic order => to achieve determinism across languages
// golang keeps the order when marshal to json but doesn't order automatically

type Claim struct {
	ClaimID   string   `json:"claimId"`
	Location  Location `json:"location"`
	ProverID  string   `json:"proverId"`
	Timestamp string   `json:"timestamp"` //FIXME use &time.Time instead
}

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// GetAllAssetsFromMFC calls the GetAllAssets function from the Asset chaincode (mfc.go)
func (c *UserContract) GetAllAssetsFromInterface(ctx contractapi.TransactionContextInterface) ([]*Claim, error) {
	// Invoke the GetAllAssets function from the Asset chaincode
	results := ctx.GetStub().InvokeChaincode("interface", [][]byte{[]byte("GetAllAssets")}, "mychannel")

	// Unmarshal the payload directly into assets
	var assets []*Claim
	if err := json.Unmarshal([]byte(results.Payload), &assets); err != nil {
		return nil, fmt.Errorf("error unmarshalling assets: %v", err)
	}

	return assets, nil
}

func main() {
	callerChaincode, err := contractapi.NewChaincode(&UserContract{})

	if err != nil {
		log.Panicf("Error creating caller chaincode: %v", err)
	}

	if err := callerChaincode.Start(); err != nil {
		log.Panicf("Error starting caller chaincode: %v", err)
	}
}
