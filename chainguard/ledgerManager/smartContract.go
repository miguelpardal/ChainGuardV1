package main

import (
	"log"

	ledgerManager "github.com/inesc-id/LocChainPrototype/locchain/ledgerManager/modules"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)
	
func main() {
	assetChaincode, err := contractapi.NewChaincode(&ledgerManager.LedgerManagerContract{})
	if err != nil {
		log.Panicf("Error creating asset-transfer-basic chaincode: %v", err)
	}

	if err := assetChaincode.Start(); err != nil {
		log.Panicf("Error starting asset-transfer-basic chaincode: %v", err)
	}
}
