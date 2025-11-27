package utils

// Uint16FromTwoBytes get an uint16 from two bytes. network byte order is big endian.
func Uint16FromTwoBytes(msb, lsb byte) uint16 {
	return uint16(msb)<<8 | uint16(lsb)
}
