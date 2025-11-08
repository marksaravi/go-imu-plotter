package utils

import (
	"encoding/binary"
	"math"
	"time"
)

func DeSerializeFloat64(littleEndianBytes []byte) float64 {
	bits := binary.LittleEndian.Uint32(littleEndianBytes)
	floatVal := math.Float32frombits(bits)
	return float64(floatVal)
}

func DeSerializeInt(data []byte) int16 {
	return int16(binary.LittleEndian.Uint16(data))
}

func DeSerializeDuration(data []byte) time.Duration {
	return time.Duration(int32(binary.LittleEndian.Uint32(data))) * time.Microsecond * 100
}
