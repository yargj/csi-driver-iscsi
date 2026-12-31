/*
Copyright 2026 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package iscsi

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestNodeGetCapabilitiesAdvertisesVolumeStats(t *testing.T) {
	ns := &nodeServer{}
	resp, err := ns.NodeGetCapabilities(context.Background(), &csi.NodeGetCapabilitiesRequest{})
	if err != nil {
		t.Fatalf("NodeGetCapabilities: %v", err)
	}
	for _, capability := range resp.GetCapabilities() {
		if capability.GetRpc().GetType() == csi.NodeServiceCapability_RPC_GET_VOLUME_STATS {
			return
		}
	}
	t.Fatalf("GET_VOLUME_STATS not advertised: %v", resp.GetCapabilities())
}

func TestNodeGetVolumeStatsRejectsBadRequests(t *testing.T) {
	ns := &nodeServer{}
	missing := filepath.Join(t.TempDir(), "missing")
	tests := []struct {
		name string
		req  *csi.NodeGetVolumeStatsRequest
		code codes.Code
	}{
		{"no volume ID", &csi.NodeGetVolumeStatsRequest{VolumePath: missing}, codes.InvalidArgument},
		{"no volume path", &csi.NodeGetVolumeStatsRequest{VolumeId: "vol"}, codes.InvalidArgument},
		{"volume path does not exist", &csi.NodeGetVolumeStatsRequest{VolumeId: "vol", VolumePath: missing}, codes.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, err := ns.NodeGetVolumeStats(context.Background(), tc.req)
			if resp != nil {
				t.Fatalf("unexpected response: %v", resp)
			}
			if got := status.Code(err); got != tc.code {
				t.Fatalf("code = %v, want %v (err: %v)", got, tc.code, err)
			}
		})
	}
}
