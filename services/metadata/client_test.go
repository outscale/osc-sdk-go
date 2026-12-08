/*
SPDX-FileCopyrightText: 2025 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package metadata_test

import (
	"os"
	"strings"
	"testing"

	"github.com/outscale/osc-sdk-go/services/metadata/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_Fetch(t *testing.T) {
	c, err := metadata.NewClient()
	require.NoError(t, err)

	meta, err := c.Fetch(t.Context())
	require.NoError(t, err)
	assert.NotEmpty(t, meta.Hostname)
	assert.NotEmpty(t, meta.InstanceID)
	assert.True(t, strings.HasPrefix(meta.InstanceID, "i-"))
	assert.NotEmpty(t, meta.Placement.Subregion)
	assert.NotEmpty(t, meta.OMIID)
	assert.Truef(t, strings.HasPrefix(meta.OMIID, "ami-"), "%q should have an ami- prefix", meta.OMIID)
	assert.NotEmpty(t, meta.InstanceType)
	assert.Truef(t, strings.HasPrefix(meta.InstanceType, "tinav"), "%q should have an tinav prefix", meta.InstanceType)
	assert.NotEmpty(t, meta.MAC)
	assert.NotEmpty(t, meta.Placement.Cluster)
	assert.NotEmpty(t, meta.Placement.Server)
	assert.NotEmpty(t, meta.DeviceMapping)
	assert.NotEmpty(t, meta.Tags)
}

func TestGetHostname(t *testing.T) {
	c, err := metadata.NewClient()
	require.NoError(t, err)

	host, err := c.GetHostname(t.Context())
	require.NoError(t, err)
	assert.NotEmpty(t, host)
	oshost, err := os.Hostname()
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(host, oshost))
}

func TestGetRegion(t *testing.T) {
	c, err := metadata.NewClient()
	require.NoError(t, err)

	region, err := c.GetRegion(t.Context())
	require.NoError(t, err)
	assert.NotEmpty(t, region)
	assert.Contains(t, []string{"eu-west-2", "us-east-2"}, region)
}

func TestGetSubregion(t *testing.T) {
	c, err := metadata.NewClient()
	require.NoError(t, err)

	sr, err := c.GetSubregion(t.Context())
	require.NoError(t, err)
	assert.NotEmpty(t, sr)
	assert.Contains(t, []string{"eu-west-2", "us-east-2"}, sr[:len(sr)-1])
	assert.Contains(t, []string{"a", "b", "c", "d"}, sr[len(sr)-1:])
}

func TestGetInstanceType(t *testing.T) {
	c, err := metadata.NewClient()
	require.NoError(t, err)

	typ, err := c.GetInstanceType(t.Context())
	require.NoError(t, err)
	assert.NotEmpty(t, typ)
	assert.Truef(t, strings.HasPrefix(typ, "tinav"), "%q should have an tinav prefix", typ)
}

func TestGetOMIID(t *testing.T) {
	c, err := metadata.NewClient()
	require.NoError(t, err)

	omi, err := c.GetOMIID(t.Context())
	require.NoError(t, err)
	assert.NotEmpty(t, omi)
	assert.Truef(t, strings.HasPrefix(omi, "ami-"), "%q should have an ami- prefix", omi)
}

func TestGetPlacementCluster(t *testing.T) {
	c, err := metadata.NewClient()
	require.NoError(t, err)

	cluster, err := c.GetPlacementCluster(t.Context())
	require.NoError(t, err)
	assert.NotEmpty(t, cluster)
}

func TestGetPlacementServer(t *testing.T) {
	c, err := metadata.NewClient()
	require.NoError(t, err)

	server, err := c.GetPlacementServer(t.Context())
	require.NoError(t, err)
	assert.NotEmpty(t, server)
}

func TestGetDeviceMapping(t *testing.T) {
	c, err := metadata.NewClient()
	require.NoError(t, err)

	mapping, err := c.GetDeviceMappings(t.Context())
	require.NoError(t, err)
	assert.NotEmpty(t, mapping)
	assert.NotEmpty(t, mapping["root"])
	assert.NotEmpty(t, mapping["ami"])
	assert.Equal(t, mapping["root"], mapping["ami"])
}

func TestGetDevices(t *testing.T) {
	c, err := metadata.NewClient()
	require.NoError(t, err)

	mapping, err := c.GetDevices(t.Context())
	require.NoError(t, err)
	assert.NotEmpty(t, mapping)
	assert.Contains(t, mapping, "root")
	assert.Contains(t, mapping, "ami")
}

func TestNicMeta(t *testing.T) {
	c, err := metadata.NewClient()
	require.NoError(t, err)

	mac, err := c.GetMAC(t.Context())
	require.NoError(t, err)
	assert.NotEmpty(t, mac)
	net, err := c.GetNicMetadata(t.Context(), mac, metadata.NicNetID)
	require.NoError(t, err)
	assert.NotEmpty(t, net)
}
