package main

import (
	"fmt"
	"time"
)

type Engine interface {
	distanceCoverable() float32
	canMakeIt(destinationDistance uint16)
}

type conbusionEngine struct {
	engineOwner
	fuel            float32
	mileagePerLiter float32
}

type electricEngine struct {
	engineOwner
	battery            float32
	mileagePerKiloWatt float32
}

type gasEngine struct {
	engineOwner
	gas              float32
	mileagePerGallon float32
}

type engineOwner struct {
	name   string
	dob    time.Time
	height float32 // in meter
}

func (c conbusionEngine) distanceCoverable() float32 {
	return c.fuel * c.mileagePerLiter
}

func (c conbusionEngine) canMakeIt(destinationDistance uint16) {
	if c.distanceCoverable() >= float32(destinationDistance) {
		fmt.Printf("%s's combustion engine can make the trip.\n", c.name)
	} else {
		fmt.Printf("%s's combustion engine cannot make the trip.\n", c.name)
	}
}

func (e electricEngine) distanceCoverable() float32 {
	return e.battery * e.mileagePerKiloWatt
}

func (e electricEngine) canMakeIt(destinationDistance uint16) {
	if e.distanceCoverable() >= float32(destinationDistance) {
		fmt.Printf("%s's electric engine can make the trip.\n", e.name)
	} else {
		fmt.Printf("%s's electric engine cannot make the trip.\n", e.name)
	}
}

func (g gasEngine) distanceCoverable() float32 {
	return g.gas * g.mileagePerGallon
}

func (g gasEngine) canMakeIt(destinationDistance uint16) {
	if g.distanceCoverable() >= float32(destinationDistance) {
		fmt.Printf("%s's gas engine can make the trip.\n", g.name)
	} else {
		fmt.Printf("%s's gas engine cannot make the trip.\n", g.name)
	}
}

func testEngine(e Engine, distance uint16) {
	fmt.Printf("Distance coverable: %.2f km\n", e.distanceCoverable())
	e.canMakeIt(distance)
	fmt.Println()
}

func interfaces() {
	combustion := conbusionEngine{
		engineOwner: engineOwner{name: "Shahed",
			dob:    time.Date(2005, time.March, 25, 0, 0, 0, 0, time.UTC),
			height: 1.72,
		},
		fuel:            20,
		mileagePerLiter: 15,
	}

	electric := electricEngine{
		engineOwner: engineOwner{name: "Rakin",
			dob:    time.Date(2003, time.November, 12, 0, 0, 0, 0, time.UTC),
			height: 1.85,
		},
		battery:            60,
		mileagePerKiloWatt: 4,
	}

	gas := gasEngine{
		engineOwner: engineOwner{name: "Ajwad",
			dob:    time.Date(2004, time.August, 15, 0, 0, 0, 0, time.UTC),
			height: 1.64,
		},
		gas:              10,
		mileagePerGallon: 30,
	}

	testEngine(combustion, 250)
	testEngine(electric, 250)
	testEngine(gas, 250)
}

func main() {
	interfaces()
}
