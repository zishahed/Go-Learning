package main

import (
	"fmt"
	"time"
)

type combusionEngine struct {
	sl_no   string
	cc      uint8
	mileage uint8
	fuel    uint8
	torq    float32
	owner
}

type owner struct {
	name   string
	dob    time.Time
	height float32 // in meter
}

// This function is a method and belongs to the engine struct
// calculates the total distace this engine can go with given fuel
func (e combusionEngine) coverable_distance() float32 {
	return float32(e.mileage) * float32(e.fuel)
}

func sTrucT() {
	// Init struct with values
	shahed := owner{
		name:   "Shahed",
		dob:    time.Date(2005, time.March, 25, 0, 0, 0, 0, time.UTC),
		height: 1.72,
	}

	TVS_engine := combusionEngine{
		sl_no:   "1",
		cc:      125,
		mileage: 50,
		fuel:    8,
		torq:    11.2,
		owner:   shahed,
	}
	fmt.Printf("TVS engine Serial Number: %v", TVS_engine.sl_no)
	fmt.Printf("\nTVS engine displacement: %v cubic centimeter", TVS_engine.cc)
	fmt.Printf("\nTVS engine mileage: %v liter per km", TVS_engine.mileage)
	fmt.Printf("\nTVS engine torq @6000 RPM: %v N/m", TVS_engine.torq)
	fmt.Printf("\nOwner name is %v who is %v years old", TVS_engine.name, int(time.Since(TVS_engine.dob).Hours()/24/365))
	// give special attention to the fact that `engine` struct can directly invoke `owner` values
	fmt.Printf("\nThe distance TVS engine can cover is %v\n", TVS_engine.coverable_distance())
}

// func main() {
// 	sTrucT()
// }
