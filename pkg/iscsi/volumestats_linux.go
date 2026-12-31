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

import "golang.org/x/sys/unix"

// getVolumeStats returns the usage of the filesystem mounted at path, with the
// same meaning as df: used is total minus free, available is what an
// unprivileged user can still allocate (free blocks minus the reserved ones).
func getVolumeStats(path string) (*volumeStats, error) {
	var st unix.Statfs_t
	if err := unix.Statfs(path, &st); err != nil {
		return nil, err
	}
	// The explicit conversions keep this correct on 32-bit architectures,
	// where some of these fields are narrower than int64.
	blockSize := int64(st.Frsize)
	if blockSize == 0 {
		blockSize = int64(st.Bsize)
	}
	totalBytes := int64(st.Blocks) * blockSize
	freeBytes := int64(st.Bfree) * blockSize
	return &volumeStats{
		totalBytes:      totalBytes,
		usedBytes:       totalBytes - freeBytes,
		availableBytes:  int64(st.Bavail) * blockSize,
		totalInodes:     int64(st.Files),
		usedInodes:      int64(st.Files) - int64(st.Ffree),
		availableInodes: int64(st.Ffree),
	}, nil
}
