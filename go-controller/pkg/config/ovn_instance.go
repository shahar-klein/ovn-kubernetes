// SPDX-FileCopyrightText: Copyright The OVN-Kubernetes Contributors
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"fmt"
	"regexp"
	"strconv"
)

// The bridge also names a Linux interface, whose name is limited to 15 bytes.
const maxOVNBridgeNameLength = 15

var (
	ovnBridgeNamePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	ctZoneRangePattern   = regexp.MustCompile(`^([0-9]+)-([0-9]+)$`)
)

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
		bounds := ctZoneRangePattern.FindStringSubmatch(cfg.CTZoneRange)
		if bounds != nil {
			min, minErr := strconv.ParseUint(bounds[1], 10, 16)
			max, maxErr := strconv.ParseUint(bounds[2], 10, 16)
			if minErr == nil && maxErr == nil && min >= 1 && min <= max {
				return nil
			}
		}
		return fmt.Errorf("invalid ct-zone-range %q: expected decimal min-max with 1 <= min <= max <= 65535", cfg.CTZoneRange)
	}
	return nil
}
