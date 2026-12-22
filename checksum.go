// Copyright (c) Microsoft Corporation.
// Licensed under the MIT License.

package dcache

import (
	"fmt"
	"hash/crc32"
	"strconv"
)

const checksumMetadataKey = "CHUNK_CHECKSUM"

func metadataWithChecksum(metadata map[string][]byte, data []byte) map[string][]byte {
	result := make(map[string][]byte, len(metadata)+1)
	for key, value := range metadata {
		result[key] = value
	}
	result[checksumMetadataKey] = []byte(strconv.FormatUint(uint64(crc32.ChecksumIEEE(data)), 10))
	return result
}

// validateChecksum checks data against the checksum in metadata. It returns
// ErrChecksumMissing if there is no checksum, and ErrChecksumMismatch if the
// checksum is invalid or does not match.
func validateChecksum(data []byte, metadata map[string][]byte) error {
	receivedValue, ok := metadata[checksumMetadataKey]
	if !ok {
		return ErrChecksumMissing
	}
	received, err := strconv.ParseUint(string(receivedValue), 10, 32)
	if err != nil {
		return fmt.Errorf("%w: invalid checksum metadata", ErrChecksumMismatch)
	}
	calculated := crc32.ChecksumIEEE(data)
	if uint32(received) != calculated {
		return fmt.Errorf("%w: expected %d, calculated %d", ErrChecksumMismatch, received, calculated)
	}
	return nil
}
