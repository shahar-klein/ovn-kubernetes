// SPDX-FileCopyrightText: Copyright The OVN-Kubernetes Contributors
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/urfave/cli/v2"

	kexec "k8s.io/utils/exec"
)

func TestValidateOVNInstanceConfig(t *testing.T) {
	tests := []struct {
		name    string
		config  DefaultConfig
		wantErr string
	}{
		{name: "defaults"},
		{name: "named instance", config: DefaultConfig{OvnChassisName: "blue-node", OvnBridgeName: "br-blue"}},
		{name: "named instance requires bridge", config: DefaultConfig{OvnChassisName: "blue-node"}, wantErr: "ovn-bridge-name is required"},
		{name: "unnamed instance bridge override", config: DefaultConfig{OvnBridgeName: "br-other"}},
		{name: "bridge character set", config: DefaultConfig{OvnBridgeName: "br.A_9-"}},
		{name: "maximum bridge length", config: DefaultConfig{OvnBridgeName: strings.Repeat("b", 15)}},
		{name: "long bridge", config: DefaultConfig{OvnBridgeName: strings.Repeat("b", 16)}, wantErr: "invalid ovn-bridge-name"},
		{name: "dot bridge", config: DefaultConfig{OvnBridgeName: "."}, wantErr: "invalid ovn-bridge-name"},
		{name: "dot dot bridge", config: DefaultConfig{OvnBridgeName: ".."}, wantErr: "invalid ovn-bridge-name"},
		{name: "bridge with space", config: DefaultConfig{OvnBridgeName: "br blue"}, wantErr: "invalid ovn-bridge-name"},
		{name: "bridge with slash", config: DefaultConfig{OvnBridgeName: "br/blue"}, wantErr: "invalid ovn-bridge-name"},
		{name: "bridge with colon", config: DefaultConfig{OvnBridgeName: "br:blue"}, wantErr: "invalid ovn-bridge-name"},
		{name: "bridge with unicode", config: DefaultConfig{OvnBridgeName: "br-é"}, wantErr: "invalid ovn-bridge-name"},
		{name: "bridge with newline", config: DefaultConfig{OvnBridgeName: "br-blue\n"}, wantErr: "invalid ovn-bridge-name"},
		{name: "unnamed instance zone override", config: DefaultConfig{CTZoneRange: "1-5000", ConntrackZone: 64000}},
		{name: "range ends at gateway base", config: DefaultConfig{CTZoneRange: "1-64000", ConntrackZone: 64000}, wantErr: "overlaps gateway conntrack zones 64000-64005"},
		{name: "range starts at reassembly zone", config: DefaultConfig{CTZoneRange: "64005-65535", ConntrackZone: 64000}, wantErr: "overlaps gateway conntrack zones 64000-64005"},
		{name: "range inside gateway block", config: DefaultConfig{CTZoneRange: "64004-64004", ConntrackZone: 64000}, wantErr: "overlaps gateway conntrack zones 64000-64005"},
		{name: "range spans gateway block", config: DefaultConfig{CTZoneRange: "1-65535", ConntrackZone: 64000}, wantErr: "overlaps gateway conntrack zones 64000-64005"},
		{name: "range just below gateway block", config: DefaultConfig{CTZoneRange: "1-63999", ConntrackZone: 64000}},
		{name: "range just above gateway block", config: DefaultConfig{CTZoneRange: "64006-65535", ConntrackZone: 64000}},
		{name: "last possible gateway block", config: DefaultConfig{CTZoneRange: "65535-65535", ConntrackZone: 65530}, wantErr: "overlaps gateway conntrack zones 65530-65535"},
		{name: "gateway block exceeds zone space", config: DefaultConfig{CTZoneRange: "1-100", ConntrackZone: 65531}, wantErr: "invalid conntrack-zone"},
		{name: "negative gateway base", config: DefaultConfig{CTZoneRange: "1-100", ConntrackZone: -1}, wantErr: "invalid conntrack-zone"},
		{name: "unnamed instance both overrides", config: DefaultConfig{OvnBridgeName: "br-other", CTZoneRange: "100-200"}},
		{name: "single zone", config: DefaultConfig{CTZoneRange: "65535-65535"}},
		{name: "decimal leading zeros", config: DefaultConfig{CTZoneRange: "00008-00009"}},
		{name: "zero zone", config: DefaultConfig{CTZoneRange: "0-1"}, wantErr: "invalid ct-zone-range"},
		{name: "reversed range", config: DefaultConfig{CTZoneRange: "200-100"}, wantErr: "invalid ct-zone-range"},
		{name: "zone overflow", config: DefaultConfig{CTZoneRange: "1-65536"}, wantErr: "invalid ct-zone-range"},
		{name: "integer overflow", config: DefaultConfig{CTZoneRange: "1-18446744073709551617"}, wantErr: "invalid ct-zone-range"},
		{name: "missing max", config: DefaultConfig{CTZoneRange: "1-"}, wantErr: "invalid ct-zone-range"},
		{name: "missing min", config: DefaultConfig{CTZoneRange: "-100"}, wantErr: "invalid ct-zone-range"},
		{name: "no separator", config: DefaultConfig{CTZoneRange: "100"}, wantErr: "invalid ct-zone-range"},
		{name: "extra separator", config: DefaultConfig{CTZoneRange: "1-2-3"}, wantErr: "invalid ct-zone-range"},
		{name: "negative zone", config: DefaultConfig{CTZoneRange: "-1-100"}, wantErr: "invalid ct-zone-range"},
		{name: "explicit positive sign", config: DefaultConfig{CTZoneRange: "+1-100"}, wantErr: "invalid ct-zone-range"},
		{name: "nondecimal zone", config: DefaultConfig{CTZoneRange: "0x1-100"}, wantErr: "invalid ct-zone-range"},
		{name: "range whitespace", config: DefaultConfig{CTZoneRange: "1 - 100"}, wantErr: "invalid ct-zone-range"},
		{name: "trailing newline", config: DefaultConfig{CTZoneRange: "1-100\n"}, wantErr: "invalid ct-zone-range"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateOVNInstanceConfig(tt.config)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected validation error: %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestOVNInstanceConfigSources(t *testing.T) {
	tests := []struct {
		name       string
		fileConfig string
		args       []string
		wantBridge string
		wantRange  string
		wantErr    string
	}{
		{name: "defaults"},
		{name: "CLI named instance", args: []string{"--ovn-chassis-name=blue-node", "--ovn-bridge-name=br-blue"}, wantBridge: "br-blue"},
		{name: "CLI missing bridge", args: []string{"--ovn-chassis-name=blue-node"}, wantErr: "ovn-bridge-name is required"},
		{name: "file missing bridge", fileConfig: "ovn-chassis-name=blue-node\n", wantErr: "ovn-bridge-name is required"},
		{name: "CLI supplies file bridge", fileConfig: "ovn-chassis-name=blue-node\n", args: []string{"--ovn-bridge-name=br-blue"}, wantBridge: "br-blue"},
		{name: "file supplies CLI bridge", fileConfig: "ovn-bridge-name=br-blue\n", args: []string{"--ovn-chassis-name=blue-node"}, wantBridge: "br-blue"},
		{name: "CLI unnamed overrides", args: []string{"--ovn-bridge-name=br-other", "--ct-zone-range=100-200"}, wantBridge: "br-other", wantRange: "100-200"},
		{name: "file unnamed overrides", fileConfig: "ovn-bridge-name=br-other\nct-zone-range=100-200\n", wantBridge: "br-other", wantRange: "100-200"},
		{name: "invalid CLI bridge", args: []string{"--ovn-bridge-name=br/blue"}, wantErr: "invalid ovn-bridge-name"},
		{name: "invalid file bridge", fileConfig: "ovn-bridge-name=br/blue\n", wantErr: "invalid ovn-bridge-name"},
		{name: "invalid CLI range", args: []string{"--ct-zone-range=200-100"}, wantErr: "invalid ct-zone-range"},
		{name: "invalid file range", fileConfig: "ct-zone-range=1-65536\n", wantErr: "invalid ct-zone-range"},
		{name: "validate merged overrides", fileConfig: "ovn-chassis-name=blue-node\novn-bridge-name=br/blue\nct-zone-range=0-1\n", args: []string{"--ovn-bridge-name=br-blue", "--ct-zone-range=1-5000"}, wantBridge: "br-blue", wantRange: "1-5000"},
		{name: "CLI range overlaps file gateway", fileConfig: "conntrack-zone=5000\n", args: []string{"--ct-zone-range=5005-5100"}, wantErr: "overlaps gateway conntrack zones 5000-5005"},
		{name: "CLI gateway moves block away from file range", fileConfig: "ct-zone-range=64000-64005\n", args: []string{"--conntrack-zone=64010"}, wantRange: "64000-64005"},
		{name: "CLI can invalidate file", fileConfig: "ct-zone-range=100-200\n", args: []string{"--ct-zone-range=0-1"}, wantErr: "invalid ct-zone-range"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := PrepareTestConfig(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := PrepareTestConfig(); err != nil {
					t.Error(err)
				}
			})
			dir := t.TempDir()
			configPath := filepath.Join(dir, "ovn.conf")
			if err := os.WriteFile(configPath, []byte("[default]\n"+tt.fileConfig), 0600); err != nil {
				t.Fatal(err)
			}
			app := cli.NewApp()
			app.Flags = Flags
			app.Action = func(ctx *cli.Context) error {
				_, err := InitConfigSa(ctx, kexec.New(), dir, nil)
				return err
			}
			err := app.Run(append([]string{"test", "--config-file=" + configPath}, tt.args...))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected configuration error: %v", err)
			}
			if Default.OvnBridgeName != tt.wantBridge || Default.CTZoneRange != tt.wantRange {
				t.Fatalf("expected bridge %q and range %q, got %q and %q", tt.wantBridge, tt.wantRange, Default.OvnBridgeName, Default.CTZoneRange)
			}
		})
	}
}
