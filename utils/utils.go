package utils

import (
	"time"

	"github.com/marksaravi/go-imu-plotter/constants"
	"github.com/marksaravi/go-imu-plotter/models"
)

func DeSerializeHeader(packet []byte) (packetSize, dataPerPacket int) {
	packetSize = int(DeSerializeInt(packet[0:constants.PLOTTER_INT_DATA_LEN]))
	// fmt.Println("packetSize:", packetSize)
	dataPerPacket = int(DeSerializeInt(packet[constants.PLOTTER_INT_DATA_LEN : 2*constants.PLOTTER_INT_DATA_LEN]))
	return
}

func DeSerializeDroneData(dataPacket []byte) (dur time.Duration, rotations, accelerometer, gyroscope models.Rotations) {
	dur = DeSerializeDuration(dataPacket[0:constants.PLOTTER_DUR_DATA_LEN])
	floats := make([]float64, 9)
	for i := 0; i < 9; i++ {
		floats[i] = DeSerializeFloat64(dataPacket[constants.PLOTTER_DUR_DATA_LEN+constants.PLOTTER_FLOAT_DATA_LEN*i : constants.PLOTTER_DUR_DATA_LEN+constants.PLOTTER_FLOAT_DATA_LEN*(i+1)])
	}
	rotations = models.Rotations{
		Roll:  floats[0],
		Pitch: floats[1],
		Yaw:   floats[2],
	}
	accelerometer = models.Rotations{
		Roll:  floats[3],
		Pitch: floats[4],
		Yaw:   floats[5],
	}
	gyroscope = models.Rotations{
		Roll:  floats[6],
		Pitch: floats[7],
		Yaw:   floats[8],
	}
	return
}
