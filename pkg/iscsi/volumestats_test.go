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
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
)

func TestVolumeStatsUsage(t *testing.T) {
	stats := &volumeStats{
		totalBytes:      100,
		usedBytes:       40,
		availableBytes:  55,
		totalInodes:     10,
		usedInodes:      3,
		availableInodes: 7,
	}
	usage := stats.usage()
	if len(usage) != 2 {
		t.Fatalf("got %d usage entries, want 2", len(usage))
	}
	want := []struct {
		unit                   csi.VolumeUsage_Unit
		total, used, available int64
	}{
		{csi.VolumeUsage_BYTES, 100, 40, 55},
		{csi.VolumeUsage_INODES, 10, 3, 7},
	}
	for i, w := range want {
		got := usage[i]
		if got.GetUnit() != w.unit || got.GetTotal() != w.total || got.GetUsed() != w.used || got.GetAvailable() != w.available {
			t.Errorf("entry %d = %v, want unit %v total %d used %d available %d", i, got, w.unit, w.total, w.used, w.available)
		}
	}
}
