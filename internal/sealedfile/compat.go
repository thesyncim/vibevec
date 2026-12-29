package sealedfile

import "os"

// PageChecksum returns the Castagnoli CRC-32C checksum for data.
func PageChecksum(data []byte) uint32 {
	return CRC32C(data)
}

func dataSync(file *os.File) error {
	return file.Sync()
}
