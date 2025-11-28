package ledgerManager

// Certificate interface that all certificates must implement
type LocCertificate interface {
    GetPassedRules() []string
    GetFailedRules() []string
}

// RouteCertificate represents a certificate for a route, implementing the LocCertificate interface
// TODO: transaction reference
type RouteCertificate struct {
    PassedRules []int   `json:"passed_rules"` // List of rule IDs that passed (exported field with JSON tag)
    FailedRules []int   `json:"failed_rules"` // List of rule IDs that failed (exported field with JSON tag)
    TxID        string  `json:"tx_id"`
}
func (rc *RouteCertificate) GetPassedRules() []int {
    return rc.PassedRules
}
func (rc *RouteCertificate) GetFailedRules() []int {
    return rc.FailedRules
} 