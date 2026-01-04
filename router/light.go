package router

import (
	"fmt"
	"time"
)

type LightColor struct {
	name     string
	color    string        // color string code to be injected in cmd
	duration time.Duration // duration time to elapse for next element

	canMove bool
}

func NewColor(name string, colorCode string, duration int, canMove bool) *LightColor {
	return &LightColor{
		name:     name,
		color:    colorCode,
		duration: time.Duration(duration) * time.Millisecond,
		canMove:  canMove,
	}
}

func (cl *LightColor) String() string {
	return cl.name
}

type RoadLight struct {
	colorArray   []*LightColor
	currentColor int
	elapsed      time.Duration
}

func (rl *RoadLight) GetColor() string {
	return rl.colorArray[rl.currentColor].color
}

func (rl *RoadLight) CanMove() bool {
	return rl.colorArray[rl.currentColor].canMove
}

func (rl *RoadLight) Tick() {
	rl.elapsed += time.Millisecond
	if rl.elapsed == rl.colorArray[rl.currentColor].duration {
		rl.elapsed = 0
		rl.currentColor = (rl.currentColor + 1) % len(rl.colorArray)
	}
}

func (rl *RoadLight) GetRemainTime() time.Duration {
	return rl.colorArray[rl.currentColor].duration - rl.elapsed
}

func (rl *RoadLight) GetStringState() string {
	var currentColor = rl.colorArray[rl.currentColor]
	return fmt.Sprintf("%s%s%s", currentColor.color, rl.GetRemainTime(), Reset)
}

func NewRoadLight(colors []*LightColor) *RoadLight {
	return &RoadLight{
		colorArray:   colors,
		currentColor: 0,
		elapsed:      0,
	}
}
