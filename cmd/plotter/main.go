package main

import "github.com/marksaravi/go-imu-plotter/apps/plotter"

func main() {
	p := plotter.NewPlotter()
	p.StartPlotter()
}
