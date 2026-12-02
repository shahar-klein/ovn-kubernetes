// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package app

import (
	"fmt"

	"github.com/urfave/cli/v2"

	"github.com/ovn-kubernetes/ovn-kubernetes/go-controller/pkg/config"
)

// ValidateCTZoneRangeCommand checks the range before ovn-controller writes it to OVS.
var ValidateCTZoneRangeCommand = cli.Command{
	Name:      "validate-ct-zone-range",
	Usage:     "Check an OVN allocation range against the local gateway conntrack zones",
	ArgsUsage: "MIN-MAX",
	Flags: []cli.Flag{
		&cli.IntFlag{Name: "conntrack-zone", Usage: "Base gateway conntrack zone", Value: config.Default.ConntrackZone},
	},
	Action: func(ctx *cli.Context) error {
		if ctx.NArg() != 1 {
			return fmt.Errorf("expected one conntrack allocation range in min-max format")
		}
		return config.ValidateCTZoneRange(ctx.Args().First(), ctx.Int("conntrack-zone"))
	},
}
