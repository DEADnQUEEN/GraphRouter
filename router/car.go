package router

import "fmt"

type Car struct {
	name string

	road *Road

	choiceFunc func([]*Road) *Road // choiceFunc function is getting array of IDs and return index of road to move
}

func (c *Car) Name() string {
	return c.name
}

func (c *Car) String() string {
	return fmt.Sprintf("Car: \"%s\"", c.name)
}

func (c *Car) MoveToRoad(roads []*Road) *Road {
	var road = c.choiceFunc(roads)
	c.road = road
	road.carQueue.Enqueue(c)
	return road
}
