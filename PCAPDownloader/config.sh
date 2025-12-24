#!/bin/bash
# PCAPDownloader Constants and Configuration

# Script behavior constants
readonly SCRIPT_NAME="download_pcaps.sh"
readonly VERSION="1.0.0"

# File paths and names
readonly SINGLE_SERVER_LOG_FILE="single_server_logs.txt"
readonly MULTI_SERVER_LOG_FILE="aggregated_logs.txt"

# Default values
readonly DEFAULT_REMOTE_USER="admin"
readonly DEFAULT_BASE_PATH="/home/ashwinm/ProductionIssues"
readonly DEFAULT_REMOTE_DIR_PATTERN="/tcpdump/rotate"

# Network timeouts (in seconds)
readonly SSH_CONNECT_TIMEOUT=30
readonly SCP_TIMEOUT=300

# Logging
readonly LOG_PREFIX="[PCAP-DOWNLOADER]"

# Colors for output
readonly COLOR_RED='\033[0;31m'
readonly COLOR_GREEN='\033[0;32m'
readonly COLOR_YELLOW='\033[0;33m'
readonly COLOR_BLUE='\033[0;34m'
readonly COLOR_RESET='\033[0m'

# Emojis for better UX
readonly EMOJI_SUCCESS="✅"
readonly EMOJI_ERROR="❌"
readonly EMOJI_WARNING="⚠️"
readonly EMOJI_INFO="ℹ️"
readonly EMOJI_DOWNLOAD="⬇️"
readonly EMOJI_UPLOAD="⬆️"
readonly EMOJI_GLOBE="🌍"
readonly EMOJI_FOLDER="📂"
readonly EMOJI_FILE="📄"
readonly EMOJI_ROCKET="🚀"

# Function to print colored output
print_success() { echo -e "${COLOR_GREEN}${EMOJI_SUCCESS} $1${COLOR_RESET}"; }
print_error() { echo -e "${COLOR_RED}${EMOJI_ERROR} $1${COLOR_RESET}"; }
print_warning() { echo -e "${COLOR_YELLOW}${EMOJI_WARNING} $1${COLOR_RESET}"; }
print_info() { echo -e "${COLOR_BLUE}${EMOJI_INFO} $1${COLOR_RESET}"; }

# Validation functions
validate_env_file() {
    local env_file="$1"
    if [[ ! -f "$env_file" ]]; then
        print_error "Environment file not found: $env_file"
        return 1
    fi
    
    # Check if required variables are set in the file
    local required_vars=("ENV_NAME" "REMOTE_HOST" "REMOTE_USER" "BASE_PATH")
    for var in "${required_vars[@]}"; do
        if ! grep -q "^${var}=" "$env_file"; then
            print_error "Required variable $var not found in $env_file"
            return 1
        fi
    done
    return 0
}

validate_log_file() {
    local log_file="$1"
    if [[ ! -f "$log_file" ]]; then
        print_error "Log file not found: $log_file"
        return 1
    fi
    
    if [[ ! -s "$log_file" ]]; then
        print_warning "Log file is empty: $log_file"
        return 1
    fi
    return 0
}
