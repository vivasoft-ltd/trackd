#!/usr/bin/env bash

# Get environment variables
memberid=${MEMBER}
groupid=${GROUP}
host=${HOST}
appkey=${APPKEY}
interval=${INTERVAL:-2}

_usage() {
  printf "Usage:\n\tMEMBER=<member id> GROUP=<group id> HOST=<host> APPKEY=<app key> %s\n"
  printf "Optional:\n\tINTERVAL=<seconds>\t# default interval is 2s\n\n"
}

# Check required environment variables
if [[ -z "${memberid}" ]]; then
  echo "Error: Missing MEMBER environment variable"
  _usage
  exit 1
fi

if [[ -z "${groupid}" ]]; then
  echo "Error: Missing GROUP environment variable"
  _usage
  exit 1
fi

if [[ -z "${host}" ]]; then
  echo "Error: Missing HOST environment variable"
  _usage
  exit 1
fi

if [[ -z "${appkey}" ]]; then
  echo "Error: Missing APPKEY environment variable"
  _usage
  exit 1
fi

# Function to generate random coordinates
generate_random_coords() {
  # Generate random latitude between -90 and 90
  local lat=$(awk "BEGIN {printf \"%.6f\", (rand() * 180) - 90}")

  # Generate random longitude between -180 and 180
  local lng=$(awk "BEGIN {printf \"%.6f\", (rand() * 360) - 180}")

  echo "${lat}" "${lng}"
}
trap 'echo "Shutting down..."; exit 0' INT TERM

echo "Starting ping loop with random coordinates..."
echo "Member ID: ${memberid}"
echo "Group ID: ${groupid}"
echo "Host: ${host}"
echo "Interval: ${interval}s"

tmpfile=/tmp/ping_response.json

# Main ping loop
while true; do
  # Generate random coordinates for this request
  coords=($(generate_random_coords))
  lat=${coords[0]}
  lng=${coords[1]}

  echo "Sending ping at $(date) - Lat: ${lat}, Lng: ${lng}"

  response=$(curl -w "%{http_code}" -o $tmpfile --http1.1 -s \
    -X 'POST' \
    -H "Appkey: ${appkey}" \
    -H 'Content-Type: application/json' \
    --data-binary "{
  \"group_id\": \"${groupid}\",
  \"lat\": ${lat},
  \"lng\": ${lng},
  \"member_id\": \"${memberid}\"
}" "${host}/new/ping")

  # Check response status
  if [[ "${response}" == "200" ]]; then
    echo "Ping successful (HTTP 200)"
  else
    echo "Ping failed with HTTP status: ${response}"
    if [[ -f /tmp/ping_response.json ]]; then
      echo "Response body:"
      cat /tmp/ping_response.json
      echo ""
    fi
  fi

  # Wait before next ping (adjust as needed)
  sleep $interval
done

rm $tmpfile
