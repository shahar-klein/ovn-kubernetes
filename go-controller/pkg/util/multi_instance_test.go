// SPDX-FileCopyrightText: Copyright The OVN-Kubernetes Contributors
// SPDX-License-Identifier: Apache-2.0

package util

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ovn-kubernetes/ovn-kubernetes/go-controller/pkg/config"
)

func TestMultiInstanceNames(t *testing.T) {
	originalBridge := config.Default.OvnBridgeName
	originalChassis := config.Default.OvnChassisName
	t.Cleanup(func() {
		config.Default.OvnBridgeName = originalBridge
		config.Default.OvnChassisName = originalChassis
	})

	config.Default.OvnBridgeName = ""
	config.Default.OvnChassisName = ""
	assert.Equal(t, "br-int", GetOVSIntegrationBridgeName())
	assert.Equal(t, "ovn-remote", OvnExternalIDKey("ovn-remote"))
	assert.Equal(t, "patch-br-ex_node-a-to-br-int", GetPatchPortName("br-ex", "node-a"))

	config.Default.OvnBridgeName = "br-int-dpu"
	config.Default.OvnChassisName = "dpu-node-a"
	assert.Equal(t, "br-int-dpu", GetOVSIntegrationBridgeName())
	assert.Equal(t, "ovn-remote-dpu-node-a", OvnExternalIDKey("ovn-remote"))
	assert.Equal(t, "patch-br-ex_node-a-to-br-int-dpu", GetPatchPortName("br-ex", "node-a"))
}
