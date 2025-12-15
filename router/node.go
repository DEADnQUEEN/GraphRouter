package router

import (
	"fmt"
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

	incomingRoads []*Road
	upcomingRoads []*Road

	shortestRoad *Road
	length       float64
	cachedLength bool
}

func (n *Node) IsStart() bool {
	if n.start == nil {
		panic("start node is nil")
	}
	return n == n.start
}

func (n *Node) IsEnd() bool {
	if n.end == nil {
		panic("end node is nil")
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
	}
	n.incomingRoads = append(n.incomingRoads, road)
}

func (n *Node) AddUpcomingRoad(road *Road) {
	if n.upcomingRoads == nil {
		n.upcomingRoads = make([]*Road, 0, 1)
	}
	n.upcomingRoads = append(n.upcomingRoads, road)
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

func (n *Node) RoadStrings() [][]string {
	var out = make([][]string, 0, 3)
	for i := 0; i < 3; i++ {
		out = append(out, make([]string, 3))
		for j := 0; j < 3; j++ {
			out[i][j] = " "
		}
	}
	for _, road := range n.upcomingRoads {
		out[int(road.dy())+1][int(road.dx())+1] = fmt.Sprintf("%s", road)
	}
	if n.IsStart() {
		out[1][1] = Green + "s" + Reset
	} else if n.IsEnd() {
		out[1][1] = Red + "e" + Reset
	} else {
		out[1][1] = Cyan + "n" + Reset
	}
	return out
}
