#!/bin/bash

# Check if the first argument is "package", "install", "queryinstalled", or "approveformyorgs"
if [ "$1" != "package" ] && [ "$1" != "install" ] && 
    [ "$1" != "queryinstalled" ] && [ "$1" != "approveformyorgs" ] && 
    [ "$1" != "checkcommitreadiness" ] && [ "$1" != "commit" ] &&
    [ "$1" != "querycommitted" ] && [ "$1" != "fulldeploy" ] &&
    [ "$1" != "exportpaths" ] && [ "$1" != "loadorg1" ] &&
    [ "$1" != "loadorg2" ] && [ "$1" != "quickstart" ] &&
    [ "$1" != "restart" ]; then
    printf "%s\n" \
        "Usage:" \
        "$0 package <ZipFileName> <PathToChaincode> <Label>" \
        "$0 install <ZipFileName>" \
        "$0 queryinstalled" \
        "$0 approveformyorgs <Label> <SequenceNumber>" \
        "$0 checkcommitreadiness <Label> <SequenceNumber>" \
        "$0 commit <Label> <SequenceNumber>" \
        "$0 querycommitted <Label>" \
        "$0 fulldeploy <ZipFileName> <PathToChaincode> <Label> <SequenceNumber>" \
        "$0 exportpaths" \
        "$0 loadorg1" \
        "$0 loadorg2" \
        "$0 quickstart" \
        "$0 restart"
    exit 1
fi

# Assigning arguments to variables
Command="$1"
# Get the directory of the script
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Export necessary environment variables
export PATH=${SCRIPT_DIR}/../bin:$PATH
export FABRIC_CFG_PATH=${SCRIPT_DIR}/../config/
export CORE_PEER_TLS_ENABLED=true

# Function to show loading bar
function loading_bar() {
    local pid=$!
    local delay=0.75
    local spinstr='|/-\'
    echo -n "$1"
    while [ "$(ps a | awk '{print $1}' | grep $pid)" ]; do
        local temp=${spinstr#?}
        printf "[%c]" "$spinstr"
        local spinstr=$temp${spinstr%"$temp"}
        sleep $delay
        printf "\b\b\b"
    done
    printf "    \b\b\b\b"
    echo ""
}

function loadOrg1() {
    export CORE_PEER_TLS_ENABLED=true
    export CORE_PEER_LOCALMSPID="Org1MSP"
    export CORE_PEER_TLS_ROOTCERT_FILE=${PWD}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt
    export CORE_PEER_MSPCONFIGPATH=${PWD}/organizations/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp
    export CORE_PEER_ADDRESS=localhost:7051
    echo "Working as org 1 admin"
}

function loadOrg2() {
    export CORE_PEER_TLS_ENABLED=true
    export CORE_PEER_LOCALMSPID="Org2MSP"
    export CORE_PEER_TLS_ROOTCERT_FILE=${PWD}/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt
    export CORE_PEER_MSPCONFIGPATH=${PWD}/organizations/peerOrganizations/org2.example.com/users/Admin@org2.example.com/msp
    export CORE_PEER_ADDRESS=localhost:9051
    echo "Working as org 2 admin"
}

function packageRoutine() {
    ZipFileName="$1"
    PathToChaincode="$2"
    Label="$3"

    # Change directory to chaincode directory
    cd "$PathToChaincode" || exit

    # Set GO111MODULE to on and go mod vendor
    GO111MODULE=on go mod vendor
    
    # Change directory to test-network
    cd "$SCRIPT_DIR" || exit

    # Package the chaincode
    peer lifecycle chaincode package "$ZipFileName".tar.gz --path "$PathToChaincode" --lang golang --label "$Label" & loading_bar "Creating Package"

    # Inform about successful completion
    echo "Chaincode package created successfully."
}

function installRoutine() {
    ZipFileName="$1"

    # Install chaincode for Org1
    loadOrg1

    echo "Installing chaincode for Org1..."
    peer lifecycle chaincode install "$ZipFileName".tar.gz & loading_bar "Installing Chaincode"

    # Install chaincode for Org2
    loadOrg2

    echo "Installing chaincode for Org2..."
    peer lifecycle chaincode install "$ZipFileName".tar.gz & loading_bar "Installing Chaincode"
}

function queryinstalledRoutine() {
    # Query installed chaincode
    peer lifecycle chaincode queryinstalled
}

function approveformyorgsRoutine() {
    Label="$1"
    SequenceNumber="$2"

    # Query installed chaincode to get the Package ID associated with the Label
    query_result=$(peer lifecycle chaincode queryinstalled)
    package_id=$(echo "$query_result" | grep "Label: $Label" | awk '{print $3}')

    # Remove comma from the end of Package ID
    package_id=${package_id%,}
    
    if [ -z "$package_id" ]; then
        echo "Error: Package ID not found for label '$Label'."
        exit 1
    fi
    
    # Export the Package ID
    export CC_PACKAGE_ID=$package_id

    # Set environment for Org1
    loadOrg1

    # Approve chaincode for Org1
    peer lifecycle chaincode approveformyorg -o localhost:7050 --ordererTLSHostnameOverride orderer.example.com --channelID mychannel --name "$Label" --version "$SequenceNumber".0 --package-id $CC_PACKAGE_ID --sequence "$SequenceNumber" --tls --cafile "${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem" & loading_bar "Approving Chaincode for Org1"

    # Set environment for Org2
    loadOrg2

    # Approve chaincode for Org2
    peer lifecycle chaincode approveformyorg -o localhost:7050 --ordererTLSHostnameOverride orderer.example.com --channelID mychannel --name "$Label" --version "$SequenceNumber".0 --package-id $CC_PACKAGE_ID --sequence "$SequenceNumber" --tls --cafile "${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem" & loading_bar "Approving Chaincode for Org2"
}

function checkcommitreadinessRoutine() {
    Label="$1"
    SequenceNumber="$2"
    
    peer lifecycle chaincode checkcommitreadiness --channelID mychannel --name "$Label" --version "$SequenceNumber".0 --sequence "$SequenceNumber" --tls --cafile "${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem" --output json
}

function commitRoutine() {
    Label="$1"
    SequenceNumber="$2"

    echo "Committing chaincode..."
    peer lifecycle chaincode commit -o localhost:7050 --ordererTLSHostnameOverride orderer.example.com --channelID mychannel --name "$Label" --version "$SequenceNumber".0 --sequence "$SequenceNumber" --tls --cafile "${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem" --peerAddresses localhost:7051 --tlsRootCertFiles "${PWD}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt" --peerAddresses localhost:9051 --tlsRootCertFiles "${PWD}/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt" 
}

function querycommittedRoutine() {
    Label="$1"

    peer lifecycle chaincode querycommitted --channelID mychannel --name "$Label" --cafile "${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem"
}


if [ "$Command" == "package" ]; then
    # Check if all required arguments are provided
    if [ "$#" -ne 4 ]; then
        echo "Usage: $0 package <ZipFileName> <PathToChaincode> <Label>"
        exit 1
    fi

    packageRoutine $2 $3 $4 

elif [ "$Command" == "install" ]; then
    # Check if the required argument is provided
    if [ "$#" -ne 2 ]; then
        echo "Usage: $0 install <ZipFileName>"
        exit 1
    fi

    installRoutine $2

elif [ "$Command" == "queryinstalled" ]; then
    
    queryinstalledRoutine
    
elif [ "$Command" == "approveformyorgs" ]; then
    # Check if the required argument is provided
    if [ "$#" -ne 3 ]; then
        echo "Usage: $0 approveformyorgs <Label> <SequenceNumber>"
        exit 1
    fi
    
    approveformyorgsRoutine $2 $3 
    
elif [ "$Command" == "checkcommitreadiness" ]; then
    # Check if the required argument is provided
    if [ "$#" -ne 3 ]; then
        echo "Usage: $0 checkcommitreadiness <Label> <SequenceNumber>"
        exit 1
    fi

    checkcommitreadinessRoutine $2 $3

elif [ "$Command" == "commit" ]; then
    # Check if the required argument is provided
    if [ "$#" -ne 3 ]; then
        echo "Usage: $0 commit <Label> <SequenceNumber>"
        exit 1
    fi

    commitRoutine $2 $3 

elif [ "$Command" == "querycommitted" ]; then
    # Check if the required argument is provided
    if [ "$#" -ne 2 ]; then
        echo "Usage: $0 querycommitted <Label> "
        exit 1
    fi

    querycommittedRoutine $2


elif [ "$Command" == "fulldeploy" ]; then
    # Check if the required argument is provided
    if [ "$#" -ne 5 ]; then
        echo "Usage: $0 fulldeploy <ZipFileName> <PathToChaincode> <Label> <SequenceNumber>"
        exit 1
    fi

    packageRoutine $2 $3 $4 
    installRoutine $2
    queryinstalledRoutine
    approveformyorgsRoutine $4 $5
    checkcommitreadinessRoutine $4 $5
    commitRoutine $4 $5 
    querycommittedRoutine $4

elif [ "$Command" == "exportpaths" ]; then
    # Check if the required argument is provided
    if [ "$#" -ne 1 ]; then
        echo "Usage: $0 exportpaths"
        exit 1
    fi

    export PATH=${PWD}/../bin:$PATH 
    export FABRIC_CFG_PATH=$PWD/../config/

elif [ "$Command" == "loadorg1" ]; then
    # Check if the required argument is provided
    if [ "$#" -ne 1 ]; then
        echo "Usage: $0 loadorg1"
        exit 1
    fi

    loadOrg1

elif [ "$Command" == "loadorg2" ]; then
    # Check if the required argument is provided
    if [ "$#" -ne 1 ]; then
        echo "Usage: $0 loadorg2"
        exit 1
    fi

    loadOrg2

elif [ "$Command" == "quickstart" ]; then
    # Check if the required argument is provided
    if [ "$#" -ne 1 ]; then
        echo "Usage: $0 quickstart"
        exit 1
    fi

    ./network.sh up createChannel
    . ultraDeployer.sh fulldeploy ledgerManager ../chainguard/ledgerManager/ ledgerManager 1


elif [ "$Command" == "restart" ]; then
    # Check if the required argument is provided
    if [ "$#" -ne 1 ]; then
        echo "Usage: $0 restart"
        exit 1
    fi

    ./network.sh down
    ./network.sh up createChannel
    . ultraDeployer.sh fulldeploy ledgerManager ../chainguard/ledgerManager/ ledgerManager 1







fi