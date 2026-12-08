/*
SPDX-FileCopyrightText: 2025 Outscale SAS <opensource@outscale.com>

SPDX-License-Identifier: BSD-3-Clause
*/
package metadata

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"

	"github.com/outscale/osc-sdk-go/v3/pkg/logger"
	"github.com/outscale/osc-sdk-go/v3/pkg/middleware"
	"github.com/outscale/osc-sdk-go/v3/pkg/options"
	"github.com/outscale/osc-sdk-go/v3/pkg/version"
)

const (
	MetadataServer = "http://169.254.169.254/latest/meta-data/"

	Hostname         = "hostname"
	Subregion        = "placement/availability-zone"
	PlacementServer  = "placement/server"
	PlacementCluster = "placement/cluster"
	InstanceID       = "instance-id"
	OMIID            = "ami-id"
	InstanceType     = "instance-type"
	DeviceMapping    = "block-device-mapping/"
	MAC              = "mac"
	Tags             = "tags"

	// NIC metadata
	NicMetadataPrefix   = "network/interfaces/macs"
	NicDeviceNumber     = "device-number"          // The number of the Ethernet device for the network interface.
	NicGatewayIPv4      = "gateway-ipv4"           // The private IP for the gateway.
	NicInterfaceID      = "interface-id"           // The ID of the network interface.
	NicLocalHostname    = "local-hostname"         // The private DNS for the network interface.
	NicLocalIP4s        = "local-ip4s"             // One or several private IPs for the network interface.
	NicAccountID        = "owner-id"               // The OUTSCALE account ID of the owner of the network interface.
	NicPublicHostname   = "public-hostname"        // The public DNS, if any, for the network interface.
	NicPublicIPv4       = "public-ipv4s"           // One or several public IPs for the network interface.
	NicSecurityGroupIDs = "security-group-ids"     // A list of security group IDs for the network interface.
	NicSecurityGroups   = "security-groups"        // A list of security group names for the network interface.
	NicSubnetID         = "subnet-id"              // The ID of the Subnet for the network interface.
	NicSubnetCIDR       = "subnet-ipv4-cidr-block" // In a Net, a range of IPs for the Subnet, in CIDR notation.
	NicNetID            = "vpc-id"                 // In a Net, the ID of the Net for the network interface.
)

func getRegion(az string) string {
	if len(az) <= 1 {
		return ""
	}
	return az[0 : len(az)-1]
}

type Placement struct {
	Subregion string `json:"availability_zone"`
	Cluster   string `json:"cluster"`
	Server    string `json:"server"`
}

func (p *Placement) GetRegion() string {
	return getRegion(p.Subregion)
}

// Metadata is the metadata returned by the metadata server.
type Metadata struct {
	Hostname      string            `json:"hostname"`
	InstanceID    string            `json:"instance_id"`
	InstanceType  string            `json:"instance_type"`
	OMIID         string            `json:"ami_id"`
	MAC           string            `json:"mac"`
	Placement     Placement         `json:"placement"`
	DeviceMapping map[string]string `json:"block_device_mapping"`
	Tags          map[string]string `json:"tags"`
}

type ClientInterface interface {
	GetHostname(ctx context.Context) (string, error)
	GetSubregion(ctx context.Context) (string, error)
	GetRegion(ctx context.Context) (string, error)
	GetInstanceID(ctx context.Context) (string, error)
	GetOMIID(ctx context.Context) (string, error)
	GetInstanceType(ctx context.Context) (string, error)
	GetMAC(ctx context.Context) (string, error)
	GetNicMetadata(ctx context.Context, mac, name string) (string, error)
	GetPlacementCluster(ctx context.Context) (string, error)
	GetPlacementServer(ctx context.Context) (string, error)
	GetDeviceMappings(ctx context.Context) (map[string]string, error)
	GetDevices(ctx context.Context) ([]string, error)
	GetTags(ctx context.Context) (map[string]string, error)
	Fetch(ctx context.Context) (Metadata, error)
}

// Client is a metadata service.
type Client struct {
	// The endpoint of the server conforming to this interface, with scheme,
	// https://api.deepmap.com for example. This can contain a path relative
	// to the server, such as https://api.deepmap.com/dev-test, and all the
	// paths in the swagger spec will be appended to the server.
	Server string

	// RoundTripper for performing requests, typically a *http.Client with any
	// customized settings, such as certificate chains.
	Client *middleware.MiddlewareChain
}

// NewService builds a metadata service.
func NewClient(opts ...middleware.MiddlewareChainOption) (*Client, error) {
	opts = append([]middleware.MiddlewareChainOption{
		options.WithRatelimit(10),
		options.WithRetry(nil, nil, nil),
		options.WithLogging(logger.Default()),
		options.WithUseragent("osc-sdk-go/" + version.Version),
	}, opts...)

	m, err := middleware.NewMiddlewareChain(opts...)
	if err != nil {
		return nil, err
	}

	return &Client{
		Server: MetadataServer,
		Client: m,
	}, nil
}

func (s *Client) fetch(ctx context.Context, path string) (res string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, MetadataServer+path, nil)
	if err != nil {
		return "", fmt.Errorf("get metadata: %w", err)
	}
	resp, err := s.Client.RoundTrip(req)
	if err != nil {
		return "", fmt.Errorf("get metadata: %w", err)
	}
	defer func() {
		cerr := resp.Body.Close()
		if cerr != nil {
			err = cerr
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get metadata: %v returned %s", req.URL, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("get metadata: %w", err)
	}
	return string(body), nil
}

func (s *Client) GetHostname(ctx context.Context) (string, error) {
	return s.fetch(ctx, Hostname)
}

func (s *Client) GetSubregion(ctx context.Context) (string, error) {
	return s.fetch(ctx, Subregion)
}

func (s *Client) GetRegion(ctx context.Context) (string, error) {
	subregion, err := s.GetSubregion(ctx)
	if err != nil {
		return "", err
	}
	return getRegion(subregion), nil
}

func (s *Client) GetInstanceID(ctx context.Context) (string, error) {
	return s.fetch(ctx, InstanceID)
}

func (s *Client) GetOMIID(ctx context.Context) (string, error) {
	return s.fetch(ctx, OMIID)
}

func (s *Client) GetInstanceType(ctx context.Context) (string, error) {
	return s.fetch(ctx, InstanceType)
}

func (s *Client) GetMAC(ctx context.Context) (string, error) {
	return s.fetch(ctx, MAC)
}

func (s *Client) GetNicMetadata(ctx context.Context, mac, name string) (string, error) {
	return s.fetch(ctx, path.Join(NicMetadataPrefix, mac, name))
}

func (s *Client) GetPlacementCluster(ctx context.Context) (string, error) {
	return s.fetch(ctx, PlacementCluster)
}

func (s *Client) GetPlacementServer(ctx context.Context) (string, error) {
	return s.fetch(ctx, PlacementServer)
}

func (s *Client) GetDeviceMappings(ctx context.Context) (map[string]string, error) {
	return s.fetchKeyValue(ctx, DeviceMapping)
}

func (s *Client) GetDevices(ctx context.Context) ([]string, error) {
	return s.fetchList(ctx, DeviceMapping)
}

func (s *Client) GetTags(ctx context.Context) (map[string]string, error) {
	return s.fetchKeyValue(ctx, Tags)
}

func (s *Client) fetchList(ctx context.Context, p string) ([]string, error) {
	res, err := s.fetch(ctx, p)
	if err != nil {
		return nil, err
	}
	var l []string
	scan := bufio.NewScanner(strings.NewReader(res))
	for scan.Scan() {
		l = append(l, scan.Text())
	}
	if scan.Err() != nil {
		return nil, scan.Err()
	}
	return l, nil
}

func (s *Client) fetchKeyValue(ctx context.Context, p string) (map[string]string, error) {
	ks, err := s.fetchList(ctx, p)
	if err != nil {
		return nil, err
	}
	kv := make(map[string]string)
	for _, k := range ks {
		res, err := s.fetch(ctx, path.Join(p, k))
		if err != nil {
			return nil, err
		}
		kv[k] = res
	}
	return kv, nil
}

// Fetch fetches metadata from the metadata server.
func (s *Client) Fetch(ctx context.Context) (Metadata, error) {
	hostname, err := s.GetHostname(ctx)
	if err != nil {
		return Metadata{}, err
	}
	instanceID, err := s.GetInstanceID(ctx)
	if err != nil {
		return Metadata{}, err
	}
	az, err := s.GetSubregion(ctx)
	if err != nil {
		return Metadata{}, err
	}
	omi, err := s.GetOMIID(ctx)
	if err != nil {
		return Metadata{}, err
	}
	instanceType, err := s.GetInstanceType(ctx)
	if err != nil {
		return Metadata{}, err
	}
	mac, err := s.GetMAC(ctx)
	if err != nil {
		return Metadata{}, err
	}
	cluster, err := s.GetPlacementCluster(ctx)
	if err != nil {
		return Metadata{}, err
	}
	server, err := s.GetPlacementServer(ctx)
	if err != nil {
		return Metadata{}, err
	}
	mapping, err := s.GetDeviceMappings(ctx)
	if err != nil {
		return Metadata{}, err
	}
	tags, err := s.GetTags(ctx)
	if err != nil {
		return Metadata{}, err
	}
	return Metadata{
		Hostname:     hostname,
		InstanceID:   instanceID,
		OMIID:        omi,
		InstanceType: instanceType,
		MAC:          mac,
		Placement: Placement{
			Subregion: az,
			Cluster:   cluster,
			Server:    server,
		},
		DeviceMapping: mapping,
		Tags:          tags,
	}, nil
}

var _ ClientInterface = (*Client)(nil)
