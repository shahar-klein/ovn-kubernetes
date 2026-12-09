// SPDX-FileCopyrightText: Copyright The OVN-Kubernetes Contributors
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// The bridge also names a Linux interface, whose name is limited to 15 bytes.
const maxOVNBridgeNameLength = 15

const reassemblyConntrackZoneOffset = 5

var ovnBridgeNamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

func validateOVNInstanceConfig(cfg DefaultConfig) error {
	// An explicit bridge prevents a named instance from accidentally sharing br-int.
	if cfg.OvnChassisName != "" && cfg.OvnBridgeName == "" {
		return fmt.Errorf("ovn-bridge-name is required when ovn-chassis-name is set")
	}
	if name := cfg.OvnBridgeName; name != "" {
		if len(name) > maxOVNBridgeNameLength || name == "." || name == ".." || !ovnBridgeNamePattern.MatchString(name) {
			return fmt.Errorf("invalid ovn-bridge-name %q: use 1-%d ASCII letters, digits, _, ., or -; . and .. are not allowed", name, maxOVNBridgeNameLength)
		}
	}
	if cfg.CTZoneRange != "" {
		return ValidateCTZoneRange(cfg.CTZoneRange, cfg.ConntrackZone)
	}
	return nil
}

// ValidateCTZoneRange checks that OVN's allocation range excludes the local gateway zones.
func ValidateCTZoneRange(zoneRange string, gatewayBase int) error {
	lower, upper, ok := strings.Cut(zoneRange, "-")
	min, minErr := strconv.ParseUint(lower, 10, 16)
	max, maxErr := strconv.ParseUint(upper, 10, 16)
	if !ok || minErr != nil || maxErr != nil || min == 0 || min > max {
		return fmt.Errorf("invalid ct-zone-range %q: expected decimal min-max with 1 <= min <= max <= 65535", zoneRange)
	}
	if gatewayBase < 0 || gatewayBase > math.MaxUint16-reassemblyConntrackZoneOffset {
		return fmt.Errorf("invalid conntrack-zone %d: gateway zone block must fit within 0-65535", gatewayBase)
	}
	gatewayLast := gatewayBase + reassemblyConntrackZoneOffset
	if int(min) <= gatewayLast && int(max) >= gatewayBase {
		return fmt.Errorf("ct-zone-range %q overlaps gateway conntrack zones %d-%d", zoneRange, gatewayBase, gatewayLast)
	}
	return nil
}
