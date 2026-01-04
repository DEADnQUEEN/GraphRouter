package router

import (
	"fmt"
	"math/rand"
)

const (
	Reset   = "\033[0m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	Gray    = "\033[37m"
	White   = "\033[97m"
)

type Node struct {
	ID int
	X  float64
	Y  float64

	start *Node
	end   *Node

	incomingRoads         []*Road
	cachedIncomingRoadIDs []int

	upcomingRoads         []*Road
	cachedUpcomingRoadIDs []int

	shortestRoad *Road
	length       float64
	cachedLength bool
}

func (n *Node) Tick() {
	for _, road := range n.incomingRoads {
		if road.light != nil {
			road.light.Tick()
		}
	}
}

func (n *Node) GetUpcomingRoadsIDs() []int {
	return n.cachedUpcomingRoadIDs
}

func (n *Node) IsStart() bool {
	if n.start == nil {
		return false
	}
	return n == n.start
}

func (n *Node) IsEnd() bool {
	if n.end == nil {
		return false
	}
	return n == n.end
}

func (n *Node) GetEndVector() float64 {
	return AbsoluteVector(
		n.X,
		n.Y,
		n.end.X,
		n.end.Y,
	)
}

func (n *Node) GetStartVector() float64 {
	return AbsoluteVector(
		n.X,
		n.Y,
		n.start.X,
		n.start.Y,
	)
}

func (n *Node) AddIncomingRoad(road *Road) {
	if n.incomingRoads == nil {
		n.incomingRoads = make([]*Road, 0, 1)
		n.cachedIncomingRoadIDs = make([]int, 0, 1)
	}
	n.incomingRoads = append(n.incomingRoads, road)
	n.cachedIncomingRoadIDs = append(n.cachedIncomingRoadIDs, road.RoadID)
}

func (n *Node) AddUpcomingRoad(road *Road) {
	if n.upcomingRoads == nil {
		n.upcomingRoads = make([]*Road, 0, 1)
		n.cachedUpcomingRoadIDs = make([]int, 0, 1)
	}
	n.upcomingRoads = append(n.upcomingRoads, road)
	n.cachedUpcomingRoadIDs = append(n.cachedUpcomingRoadIDs, road.RoadID)
}

func (n *Node) SetShortestRoad(road *Road) {
	if !(n.shortestRoad == nil || n.GetLengthToStart() > road.GetRoadLength()+road.FromNode.GetLengthToStart()) {
		return
	}

	n.shortestRoad = road
	n.cachedLength = false
}

func (n *Node) SetRoute() {
	if n.start == n {
		return
	}

	n.shortestRoad.isRoute = true
	for _, road := range n.upcomingRoads {
		if road.ToNode == n.shortestRoad.FromNode {
			road.isRoute = true
		}
	}
	n.shortestRoad.FromNode.SetRoute()
}

func (n *Node) GetLengthToStart() float64 {
	if n.cachedLength {
		return n.length
	}
	if n.start == nil {
		panic("start node is nil")
	}
	if n.IsStart() {
		return 0
	}
	if n.shortestRoad == nil {
		panic("shortest road is nil")
	}
	n.length = n.shortestRoad.GetRoadLength() + n.shortestRoad.FromNode.GetLengthToStart()
	n.cachedLength = true

	return n.length
}

func (n *Node) SetOrients(start *Node, end *Node) {
	n.start = start
	n.end = end
}

func (n *Node) String() string {
	return fmt.Sprintf("X: %5.2f; Y: %5.2f", n.X, n.Y)
}

func (n *Node) RoadStrings() [][]*string {
	var out = make([][]*string, 0, 3)
	for i := 0; i < 3; i++ {
		out = append(out, make([]*string, 3))
		for j := 0; j < 3; j++ {
			out[i][j] = nil
		}
	}

	for _, road := range n.incomingRoads {
		var text = fmt.Sprintf("%s", road)
		out[1-int(road.dy())][1-int(road.dx())] = &text
	}

	if n.IsStart() {
		var text = Green + "ss" + Reset + "\n" + Green + "ss" + Reset
		out[1][1] = &text
	} else if n.IsEnd() {
		var text = Red + "ee" + Reset + "\n" + Red + "ee" + Reset
		out[1][1] = &text
	} else {
		var text = Cyan + "nn" + Reset + "\n" + Cyan + "nn" + Reset
		out[1][1] = &text
	}

	return out
}

func (n *Node) SetLights() {
	var greenTimeout = rand.Intn(20) + 20
	var green = NewColor("green", Green, greenTimeout, true)
	var yellowTimeout = rand.Intn(3) + 1
	var yellow = NewColor("yellow", Yellow, yellowTimeout, false)
	var redTimeout = rand.Intn(20) + 20
	var red = NewColor("red", Red, redTimeout, false)

	var lights = []*LightColor{green, yellow, red, yellow}

	switch len(n.incomingRoads) {
	case 3:
		var rnd = rand.Int31n(3)
		for i, road := range n.incomingRoads {
			road.light = NewRoadLight(lights)

			if int(rnd) == i {
				road.light.currentColor = 2
			}
		}
	case 4:
		var rnd = rand.Int31n(2)
		for i, road := range n.incomingRoads {
			road.light = NewRoadLight(lights)

			if int(rnd) == i%2 {
				road.light.currentColor = 2
			}
		}
	}
}
