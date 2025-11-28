package ledgerManager

import (
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// Rule slice index number
const (
    Speed = 0
    Geofencing = 1
    OutlierExclusion = 2
)

type LocCertificateManager struct{
    // using slices because maps are evil and cause non-determinism 
	Rules []Rule `json:"rules"`
}

// NewLocCertificateManager creates a new instance of LocCertificateManager with 3 predefined rules.
// Generates a new instance of LocCertificateManager every time it is needed. 
// It is either this, or saving one instance to the ledger and retrieving it everytime, or foregoing OOP completely. 
func GetLocCertificateManager() (*LocCertificateManager, error) {
    manager := &LocCertificateManager{
        Rules: make([]Rule, 3), 
    }
    // Adding predefined rules
    manager.Rules[Speed] = &SpeedRule{}
    manager.Rules[Geofencing] = &GeofencingRule{}
    manager.Rules[OutlierExclusion] = &OutlierRule{}

    return manager, nil
}

// AddCertificateToRoute evaluates the data against all rules and adds a RouteCertificate to the Route
func (m *LocCertificateManager) AddCertificateToRoute(ctx contractapi.TransactionContextInterface, route *Route) error {
    passedRules := []int{} 
    failedRules := []int{}

    for ruleID, rule := range m.Rules {
        passedRule, err := rule.Evaluate(ctx, route)
        if err != nil {
            return fmt.Errorf("error evaluating rule %v: %v", ruleID, err)
        } 

        if passedRule {
            passedRules = append(passedRules, ruleID)
        } else {
            failedRules = append(failedRules, ruleID)
        }
    }

    txID := ctx.GetStub().GetTxID()

    route.Certificate = &RouteCertificate{
                        PassedRules: passedRules,
                        FailedRules:failedRules,
                        TxID: txID,
                        }
    return nil
}

// GetCertificateDetails receives a Rule and returns an array of strings detailing which rules passed or failed
func (m *LocCertificateManager) GetCertificateDetails(ctx contractapi.TransactionContextInterface, route *Route) ([]string, error) {
	if m == nil || len(m.Rules) == 0 {
		return nil, fmt.Errorf("certificate manager is not initialized or has no rules")
	}

	var certificateDetails []string

	for _, failedRuleID := range route.Certificate.FailedRules {
			certificateDetails = append(certificateDetails, m.Rules[failedRuleID].GetFailDescription())
	}

	for _, passedRuleID := range route.Certificate.PassedRules {
			certificateDetails = append(certificateDetails, m.Rules[passedRuleID].GetPassDescription()) 
	}

	return certificateDetails, nil
}