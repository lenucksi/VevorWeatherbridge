#!/usr/bin/with-contenv bashio
# SPDX-License-Identifier: GPL-3.0-or-later
# ==============================================================================
# Home Assistant Add-on: VEVOR Weather Station Bridge (Go)
# Starts the weather station bridge service
# ==============================================================================
#
# SPDX-License-Identifier: GPL-3.0-or-later
# Copyright (C) 2025 Lenucksi
#
# This program is free software: you can redistribute it and/or modify
# it under the terms of the GNU General Public License as published by
# the Free Software Foundation, either version 3 of the License, or
# (at your option) any later version.
#
# This program is distributed in the hope that it will be useful,
# but WITHOUT ANY WARRANTY; without even the implied warranty of
# MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
# GNU General Public License for more details.
#
# You should have received a copy of the GNU General Public License
# along with this program. If not, see <https://www.gnu.org/licenses/>.

set -e

bashio::log.info "Starting VEVOR Weather Station Bridge (Go)..."

# Read device configuration using bashio
DEVICE_NAME="$(bashio::config 'device_name')"; export DEVICE_NAME
DEVICE_MANUFACTURER="$(bashio::config 'device_manufacturer')"; export DEVICE_MANUFACTURER
DEVICE_MODEL="$(bashio::config 'device_model')"; export DEVICE_MODEL
UNITS="$(bashio::config 'units')"; export UNITS
MQTT_PREFIX="$(bashio::config 'mqtt_prefix')"; export MQTT_PREFIX
TZ="$(bashio::config 'timezone')"; export TZ
LOG_LEVEL="$(bashio::config 'log_level')"; export LOG_LEVEL
MULTI_STATION="$(bashio::config 'multi_station')"; export MULTI_STATION
STATION_PASSWORD="$(bashio::config 'station_password')"; export STATION_PASSWORD
ADOPT_STATION_ID="$(bashio::config 'adopt_station_id')"; export ADOPT_STATION_ID
export APP_DATA_DIR=/data

# Generate device ID from device name (lowercase, replace spaces with underscores)
DEVICE_ID="$(echo "${DEVICE_NAME}" | tr '[:upper:]' '[:lower:]' | tr ' ' '_')"; export DEVICE_ID

# Weather Underground forwarding (optional)
if bashio::config.true 'wu_forward'; then
    export WU_FORWARD="true"
    WU_USERNAME="$(bashio::config 'wu_username')"; export WU_USERNAME
    WU_PASSWORD="$(bashio::config 'wu_password')"; export WU_PASSWORD
    bashio::log.info "Weather Underground forwarding enabled"
else
    export WU_FORWARD="false"
fi

# MQTT Configuration
# Check if user provided manual MQTT configuration
CONFIGURED_HOST=$(bashio::config 'mqtt_host')
CONFIGURED_PORT=$(bashio::config 'mqtt_port')
CONFIGURED_USER=$(bashio::config 'mqtt_user')
CONFIGURED_PASSWORD=$(bashio::config 'mqtt_password')

if bashio::var.has_value "${CONFIGURED_HOST}"; then
    # Use user-provided MQTT configuration
    bashio::log.info "Using manually configured MQTT broker"
    export MQTT_HOST="${CONFIGURED_HOST}"
    export MQTT_PORT="${CONFIGURED_PORT}"
    export MQTT_USER="${CONFIGURED_USER}"
    export MQTT_PASSWORD="${CONFIGURED_PASSWORD}"
else
    # Try to auto-detect Home Assistant's internal MQTT broker
    bashio::log.info "Attempting to auto-detect MQTT broker via Supervisor..."
    bashio::log.debug "Checking if MQTT service is available..."

    # The provider registers itself with the Supervisor when it starts, which
    # can happen after this app: retry instead of giving up on the first check.
    MQTT_AVAILABLE=false
    for _attempt in 1 2 3 4 5 6 7 8 9 10; do
        if bashio::services.available "mqtt"; then
            MQTT_AVAILABLE=true
            break
        fi
        bashio::log.debug "MQTT service not registered yet, retrying in 3s (${_attempt}/10)"
        sleep 3
    done

    if bashio::var.true "${MQTT_AVAILABLE}"; then
        bashio::log.debug "MQTT service is available, fetching credentials..."
        MQTT_HOST="$(bashio::services "mqtt" "host")"; export MQTT_HOST
        MQTT_PORT="$(bashio::services "mqtt" "port")"; export MQTT_PORT
        MQTT_USER="$(bashio::services "mqtt" "username")"; export MQTT_USER
        MQTT_PASSWORD="$(bashio::services "mqtt" "password")"; export MQTT_PASSWORD

        bashio::log.info "Using Home Assistant MQTT broker from Supervisor"
        bashio::log.info "MQTT Host: ${MQTT_HOST}:${MQTT_PORT}"
        bashio::log.info "MQTT User: ${MQTT_USER}"
    else
        bashio::log.warning "MQTT auto-detection failed!"
        bashio::log.warning "The Supervisor MQTT service is not available."
        bashio::log.warning ""
        bashio::log.warning "Note: Auto-detection only works with the Mosquitto broker addon."
        bashio::log.warning "If using an external MQTT broker or the MQTT integration,"
        bashio::log.warning "you must configure MQTT manually in the addon settings."
        bashio::log.warning ""
        bashio::log.warning "Required settings for manual configuration:"
        bashio::log.warning "  - mqtt_host: your MQTT broker hostname/IP"
        bashio::log.warning "  - mqtt_port: MQTT port (default: 1883)"
        bashio::log.warning "  - mqtt_user: MQTT username (if required)"
        bashio::log.warning "  - mqtt_password: MQTT password (if required)"
        bashio::log.fatal "Cannot start without MQTT configuration."
        exit 1
    fi
fi

bashio::log.info "Device: ${DEVICE_NAME} (${DEVICE_ID})"
bashio::log.info "MQTT Broker: ${MQTT_HOST}:${MQTT_PORT}"
bashio::log.info "Units: ${UNITS}"
bashio::log.info "Timezone: ${TZ}"

# Start the weather station bridge
bashio::log.info "Starting weather station service on port 80..."
exec /weatherbridge
