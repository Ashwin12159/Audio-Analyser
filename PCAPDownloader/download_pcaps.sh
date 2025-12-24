#!/bin/bash
set -e

# Source configuration and constants
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
source "${SCRIPT_DIR}/config.sh"

# Load unified environment configuration
ENV_FILE="${PROJECT_ROOT}/.env"
if [[ -f "$ENV_FILE" ]]; then
    source "$ENV_FILE"
    print_info "Loaded unified configuration from .env"
else
    print_error "Configuration file not found: $ENV_FILE"
    exit 1
fi

print_info "Starting PCAP Downloader v${VERSION}"

# Check for different usage patterns
if [[ $# -eq 1 ]]; then
  # Single server mode: ./download_pcaps.sh <issue-folder>
  ISSUE="$1"
  ENV=""
  LOG_FILE="$SINGLE_SERVER_LOG_FILE"
  print_info "Single server mode detected"
elif [[ $# -eq 2 ]]; then
  # Multi-server mode: ./download_pcaps.sh <env> <issue-folder>
  ENV="$1"
  ISSUE="$2"
  LOG_FILE="$MULTI_SERVER_LOG_FILE"
  print_info "Multi-server mode detected"
else
  print_error "Invalid number of arguments"
  echo "Usage:"
  echo "  Single server: $0 <issue-folder>"
  echo "  Multi-server:  $0 <env> <issue-folder>"
  echo "Example: $0 uk-csp Dec-23-Realgood-dental"
  exit 1
fi

# Declare global arrays for port and directory mappings
declare -A REMOTE_PORTS
declare -A REMOTE_DIRS

# Function to setup environment variables for a given environment
setup_environment() {
  local env_name="$1"
  
  case "$env_name" in
    "uat")
      ENV_NAME="UAT"
      BASE_PATH="/home/ashwinm/ProductionIssues/UAT"
      REMOTE_USER="$UAT_USER"
      REMOTE_HOST="$UAT_HOST"
      REMOTE_PORTS=(["proxy1"]="$UAT_PORT" ["proxy2"]="$UAT_PROXY2_PORT")
      REMOTE_DIRS=(["proxy1"]="$UAT_LOGS_PATH" ["proxy2"]="$UAT_PROXY2_LOGS_PATH")
      ;;
    "uk-csp")
      if [[ -z "$UK_CSP_HOST" ]]; then
        print_error "UK-CSP environment not configured (UK_CSP_HOST is empty)"
        return 1
      fi
      ENV_NAME="UK-CSP"
      BASE_PATH="/home/ashwinm/ProductionIssues/UK-CSP"
      REMOTE_USER="$UK_CSP_USER"
      REMOTE_HOST="$UK_CSP_HOST"
      REMOTE_PORTS=(["proxy1"]="$UK_CSP_PORT_PROXY1" ["proxy2"]="$UK_CSP_PORT_PROXY2")
      REMOTE_DIRS=(["proxy1"]="$UK_CSP_LOGS_PATH" ["proxy2"]="$UK_CSP_LOGS_PATH_PROXY2")
      ;;
    "uk-cs-vs")
      if [[ -z "$UK_CS_VS_HOST" ]]; then
        print_error "UK-CS-VS environment not configured (UK_CS_VS_HOST is empty)"
        return 1
      fi
      ENV_NAME="UK-CS-VS"
      BASE_PATH="/home/ashwinm/ProductionIssues/UK-CS-VS"
      REMOTE_USER="$UK_CS_VS_USER"
      REMOTE_HOST="$UK_CS_VS_HOST"
      REMOTE_PORTS=(["proxy1"]="$UK_CS_VS_PORT_PROXY1" ["proxy2"]="$UK_CS_VS_PORT_PROXY2")
      REMOTE_DIRS=(["proxy1"]="$UK_CS_VS_LOGS_PATH" ["proxy2"]="$UK_CS_VS_LOGS_PATH_PROXY2")
      ;;
    *)
      print_error "Unknown environment: $env_name"
      return 1
      ;;
  esac
  
  return 0
}

# Set environment configuration based on mode
if [[ -n "$ENV" ]]; then
  if ! setup_environment "$ENV"; then
    exit 1
  fi
  echo "${EMOJI_GLOBE} Environment : $ENV_NAME"
else
  # For single server, try to detect environment from first entry
  if ! validate_log_file "$LOG_FILE"; then
    exit 1
  fi
  
  FIRST_LINE=$(head -n 1 "$LOG_FILE")
  if [[ $FIRST_LINE == *"["*"]"* ]]; then
    # Extract environment from [env-proxy] format
    DETECTED_ENV=$(echo "$FIRST_LINE" | sed -E 's/\[([^-]+)-.*\].*/\1/')
    if ! setup_environment "$DETECTED_ENV"; then
      print_error "Could not setup environment for detected environment: $DETECTED_ENV"
      exit 1
    fi
    echo "${EMOJI_GLOBE} Environment : $ENV_NAME (auto-detected from: $DETECTED_ENV)"
  else
    print_error "Could not detect environment from log file format"
    exit 1
  fi
fi

echo "${EMOJI_FOLDER} Issue       : $ISSUE"
echo "${EMOJI_FILE} Log file    : $LOG_FILE"

# Debug: Show configured proxies
print_info "Configured proxies:"
for proxy in "${!REMOTE_PORTS[@]}"; do
  echo "  $proxy: port=${REMOTE_PORTS[$proxy]}, dir=${REMOTE_DIRS[$proxy]}"
done

echo "${EMOJI_DOWNLOAD} Starting downloads..."

while IFS= read -r line; do
  (
    # Both single and multi-server now use the same format: [env-proxy]filename
    if [[ $line == *"["*"]"* ]]; then
      # Format: [env-proxy]filename
      PROXY=$(echo "$line" | sed -E 's/\[.*-(proxy[0-9]+)\].*/\1/')
      FILE=$(echo "$line" | sed -E 's/\[.*\](.*)/\1/')
    else
      # Legacy fallback: plain filename (shouldn't happen with new code)
      print_warning "Plain filename detected (legacy format): $line"
      # Use the first available proxy from the config as fallback
      for proxy_key in "${!REMOTE_PORTS[@]}"; do
        PROXY="$proxy_key"
        break
      done
      FILE="$line"
    fi

    if [[ -z "$PROXY" || -z "$FILE" ]]; then
      print_error "Invalid line: $line"
      exit 1
    fi

    REMOTE_PORT="${REMOTE_PORTS[$PROXY]}"
    REMOTE_DIR="${REMOTE_DIRS[$PROXY]}"
    
    if [[ -z "$REMOTE_PORT" || -z "$REMOTE_DIR" ]]; then
      print_error "No config for $PROXY (available: ${!REMOTE_PORTS[*]})"
      exit 1
    fi

    LOCAL_DIR="${BASE_PATH}/${ISSUE}/${PROXY}"
    mkdir -p "$LOCAL_DIR"

    print_info "[$PROXY] Downloading $FILE"

    if scp -P "$REMOTE_PORT" \
      "${REMOTE_USER}@${REMOTE_HOST}:${REMOTE_DIR}/${FILE}" \
      "$LOCAL_DIR/"; then
      print_success "[$PROXY] Downloaded $FILE"
    else
      print_error "[$PROXY] Download failed for $FILE"
      exit 1
    fi
  ) &
done < "$LOG_FILE"

wait

print_success "Verifying & unzipping..."

while IFS= read -r line; do
  # Both single and multi-server now use the same format: [env-proxy]filename
  if [[ $line == *"["*"]"* ]]; then
    # Format: [env-proxy]filename
    PROXY=$(echo "$line" | sed -E 's/\[.*-(proxy[0-9]+)\].*/\1/')
    FILE=$(echo "$line" | sed -E 's/\[.*\](.*)/\1/')
  else
    # Legacy fallback: plain filename (shouldn't happen with new code)
    print_warning "Plain filename detected during verification (legacy format): $line"
    # Use the first available proxy from the config as fallback
    for proxy_key in "${!REMOTE_PORTS[@]}"; do
      PROXY="$proxy_key"
      break
    done
    FILE="$line"
  fi
  
  FILEPATH="${BASE_PATH}/${ISSUE}/${PROXY}/${FILE}"

  if gunzip -t "$FILEPATH"; then
    gunzip -k "$FILEPATH"
    print_success "[$PROXY] Unzipped $FILE"
  else
    print_error "[$PROXY] Corrupted gzip: $FILE"
    exit 1
  fi
done < "$LOG_FILE"

print_success "All downloads validated and unzipped successfully! ${EMOJI_ROCKET}"
