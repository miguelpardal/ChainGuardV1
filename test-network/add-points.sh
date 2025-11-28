#!/bin/bash

# -------------------------------------------------------------------
# Script Name: print_csv.sh
# Description: Loops through a CSV file from bottom to top, prints each row's values,
#              and invokes a chaincode command for each point. Optionally writes the 
#              runtime of each invoke command to a specified file.
# Usage: ./print_csv.sh [-m <metrics_file>] <path_to_csv_file>
# -------------------------------------------------------------------

# Exit immediately if a command exits with a non-zero status
set -e

# Function to display usage information
usage() {
    echo "Usage: $0 [-m <metrics_file>] <csv_file>"
    exit 1
}

# Variables for optional metrics file
metrics_file=""
csv_file=""

# Parse command-line arguments
while getopts ":m:" opt; do
    case ${opt} in
        m )
            metrics_file="$OPTARG"
            ;;
        \? )
            echo "Invalid option: -$OPTARG" 1>&2
            usage
            ;;
        : )
            echo "Invalid option: $OPTARG requires an argument" 1>&2
            usage
            ;;
    esac
done
shift $((OPTIND -1))

# Check if a CSV file is provided
if [ $# -ne 1 ]; then
    usage
fi

csv_file="$1"

# Check if the provided file exists and is readable
if [ ! -f "$csv_file" ]; then
    echo "Error: File '$csv_file' not found!"
    exit 1
fi

# Check if 'tac' is available
if ! command -v tac &> /dev/null; then
    echo "Error: 'tac' command not found. Please install it to proceed."
    exit 1
fi

# Read the CSV file
{
    # Read the header line first and display it
    read -r header
    echo "Header: $header"

    # Use 'tac' to reverse the remaining lines (excluding header)
    # 'tail -n +2' skips the header
    tail -n +2 "$csv_file" | tac | while IFS=";" read -r timestamp position country_code route_id
    do
        # Remove surrounding quotes from timestamp if present
        timestamp=$(echo "$timestamp" | sed 's/^"//;s/"$//')

        # Remove 'POINT (' and ')' from position and extract coordinates
        position=$(echo "$position" | sed 's/^POINT (//;s/)$//')

        # Convert position from "x y" to "[x, y]"
        position_formatted=$(echo "$position" | awk '{print "[" $1 ", " $2 "]"}')

        # Print the values in a formatted manner
        echo "-----------------------------"
        echo "Timestamp    : $timestamp"
        echo "Position     : $position_formatted"
        echo "Country Code : $country_code"
        echo "Route ID     : $route_id"

        # Construct the JSON payload for the chaincode invoke command
        json_payload=$(jq -n \
            --arg func "AddPointToLedger" \
            --arg arg1 "$route_id" \
            --arg arg2 "$timestamp" \
            --arg arg3 "$country_code" \
            --arg arg4 "$position_formatted" \
            '{
                "function": $func,
                "Args": [$arg1, $arg2, $arg3, $arg4]
            }')

        # Measure the runtime of the chaincode invoke command
        start_time=$(date +%s%3N)  # Capture start time in milliseconds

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
            -c "$json_payload" \
            --waitForEvent

        end_time=$(date +%s%3N)  # Capture end time in milliseconds
        runtime=$((end_time - start_time))  # Calculate runtime

        echo "Chaincode invoke command executed for Route ID: $route_id"

        # If metrics file is provided, append the runtime to the file
        if [ -n "$metrics_file" ]; then
            echo "Route ID: $route_id, Runtime: ${runtime}ms" >> "$metrics_file"
        fi

    done
} < "$csv_file"
