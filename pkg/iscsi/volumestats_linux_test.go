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
)

func TestGetVolumeStats(t *testing.T) {
	stats, err := getVolumeStats(t.TempDir())
	if err != nil {
		t.Fatalf("getVolumeStats: %v", err)
	}
	if stats.totalBytes <= 0 {
		t.Errorf("totalBytes = %d, want > 0", stats.totalBytes)
	}
	if stats.usedBytes < 0 || stats.usedBytes > stats.totalBytes {
		t.Errorf("usedBytes = %d, want within [0, %d]", stats.usedBytes, stats.totalBytes)
	}
	if stats.availableBytes < 0 || stats.availableBytes > stats.totalBytes {
		t.Errorf("availableBytes = %d, want within [0, %d]", stats.availableBytes, stats.totalBytes)
	}
	// Some filesystems report no inode limit, so only check consistency.
	if stats.totalInodes > 0 && (stats.usedInodes < 0 || stats.usedInodes > stats.totalInodes) {
		t.Errorf("usedInodes = %d, want within [0, %d]", stats.usedInodes, stats.totalInodes)
	}
}

func TestGetVolumeStatsMissingPath(t *testing.T) {
	if _, err := getVolumeStats(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected an error for a path that does not exist")
	}
}

func TestNodeGetVolumeStatsReturnsBytesAndInodes(t *testing.T) {
	ns := &nodeServer{}
	resp, err := ns.NodeGetVolumeStats(context.Background(), &csi.NodeGetVolumeStatsRequest{
		VolumeId:   "vol",
		VolumePath: t.TempDir(),
	})
	if err != nil {
		t.Fatalf("NodeGetVolumeStats: %v", err)
	}
	usage := resp.GetUsage()
	if len(usage) != 2 {
		t.Fatalf("got %d usage entries, want 2", len(usage))
	}
	if usage[0].GetUnit() != csi.VolumeUsage_BYTES || usage[0].GetTotal() <= 0 {
		t.Errorf("first entry = %v, want BYTES with a positive total", usage[0])
	}
	if usage[1].GetUnit() != csi.VolumeUsage_INODES {
		t.Errorf("second entry = %v, want INODES", usage[1])
	}
}
