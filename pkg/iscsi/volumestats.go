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

import "github.com/container-storage-interface/spec/lib/go/csi"

// volumeStats is the space and inode usage of a mounted filesystem.
type volumeStats struct {
	totalBytes      int64
	usedBytes       int64
	availableBytes  int64
	totalInodes     int64
	usedInodes      int64
	availableInodes int64
}

// usage converts the statistics to the CSI response format: one entry for
// bytes and one for inodes.
func (s *volumeStats) usage() []*csi.VolumeUsage {
	return []*csi.VolumeUsage{
		{
			Unit:      csi.VolumeUsage_BYTES,
			Total:     s.totalBytes,
			Used:      s.usedBytes,
			Available: s.availableBytes,
		},
		{
			Unit:      csi.VolumeUsage_INODES,
			Total:     s.totalInodes,
			Used:      s.usedInodes,
			Available: s.availableInodes,
		},
	}
}
