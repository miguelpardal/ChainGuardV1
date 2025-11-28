[//]: # (SPDX-License-Identifier: CC-BY-4.0)

# ChainGuard Prototype 

A novel data certification arquitecture for blockchain data intake from single sources. 

![Alt text](ChainGuard-complete-architecture.png)

ChainGuard is a system designed to secure the intake of data into blockchain systems, specifically addressing vulnerabilities that arise from accepting information from single sources of information. Its purpose is to identify and flag suspicious or malicious data. The architecture is modular and implemented in Hyperledger Fabric. 

It consists of three main components:

### ChainGuard Smart Contract (CGSC):

Acts as the interface for data submission and querying.
Manages the addition of Points (location or status data) to the blockchain as part of Routes, representing product journeys.
Updates or creates Routes in the blockchain's world state while interacting with the other components.

### Certification Manager (CM):

Evaluates data using a set of agreed-upon Rules.
Generates GuardCertificates (GuardCerts), which document the success or failure of data against these Rules.
Ensures all data, even suspicious entries, are added to the blockchain with a certificate for later verification or analysis.

### Data Testing:

Implements customizable Rules to evaluate data integrity, such as speed limits or geofencing constraints.
Decentralized verification of the data is acchieved by allowing multiple blockchain peers to validate Rules independently. 

# Using ChainGuard

All possible commands are shown in usefull_commands.txt. 

To start the test blockchain and install the chaincode containing ChainGuard do: 

```bash
cd test-network/
. ultraDeployer.sh restart
```

To add test points to the ledger do: 

```bash
peer chaincode invoke \
-o localhost:7050 \
--ordererTLSHostnameOverride orderer.example.com \
--tls \
--cafile "${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem" \
-C mychannel \
-n ledgerManager \
--peerAddresses localhost:7051 \
--tlsRootCertFiles "${PWD}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt" \
--peerAddresses localhost:9051 \
--tlsRootCertFiles "${PWD}/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt" \
-c '{"function":"AddPointsToLedger","Args":[
    "[\"route1\", \"route2\", \"route3\"]",
    "[\"Jun 28, 2024 @ 13:52:44.264\", \"Jun 28, 2024 @ 14:00:00.000\", \"Jun 28, 2024 @ 14:05:00.000\"]",
    "[\"pt\", \"es\", \"fr\"]",
    "[[ -7.502301216125488, 40.13738250732422 ], [ -3.703790, 40.416775 ], [ 2.352222, 48.856613 ]]"
]}'
```

To see the contents of the entire ledger do: 

```bash
peer chaincode query -C mychannel -n ledgerManager -c '{"Args":["GetAllRoutes"]}'
```
