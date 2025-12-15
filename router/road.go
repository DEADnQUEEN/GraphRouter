package router

import (
	"fmt"
)

type Road struct {
	RoadID   int
	FromNode *Node
	ToNode   *Node

	visited bool
	isRoute bool

	weight float64
	cached bool
}

func (r *Road) IsShortestRoad() bool {
	return r == r.ToNode.shortestRoad
}
func (r *Road) SetVisit() {
	r.visited = true

	r.ToNode.SetShortestRoad(r)

	for _, road := range r.ToNode.upcomingRoads {
		if road.ToNode == r.FromNode {
			road.visited = true
			return
		}
	}
}

func (r *Road) String() string {
	var dx = int(r.dx()) + 1
	var dy = int(r.dy()) + 1

	var route = "x"

	if dy == 0 && dx == 0 {
		route = "\\"
	} else if dy == 2 && dx == 2 {
		route = "\\"
	} else if dy == 2 && dx == 0 {
		route = "/"
	} else if dy == 0 && dx == 2 {
		route = "/"
	} else if dy == 1 {
		route = "-"
	} else if dx == 1 {
		route = "|"
	}

	if r.isRoute {
		return White + route + Reset
	}

	if r.visited {
		return Red + route + Reset
	}

	return Gray + route + Reset
}

func (r *Road) ToString() string {
	return fmt.Sprintf("%s, %s, %d, %t", r.FromNode, r.ToNode, r.RoadID, r.visited)
}

func (r *Road) GetObjectWeight() float64 {
	if r.cached {
		return r.weight
	}
	r.weight = AbsoluteVector(
		r.ToNode.X,
		r.ToNode.Y,
		r.ToNode.end.X,
		r.ToNode.end.Y,
	) + r.FromNode.GetLengthToStart() + r.GetRoadLength()
	r.cached = true
	return r.weight
}

func (r *Road) GetUnique() int {
	return r.RoadID
}

func (r *Road) GetRoadLength() float64 {
	return AbsoluteVector(
		r.FromNode.X,
		r.FromNode.Y,
		r.ToNode.X,
		r.ToNode.Y,
	)
}

func NewRoad(ID int, fromNode *Node, toNode *Node) *Road {
	if fromNode == nil || toNode == nil {
		return nil
	}

	var road = &Road{
		RoadID:   ID,
		FromNode: fromNode,
		ToNode:   toNode,
	}

	fromNode.AddUpcomingRoad(road)
	toNode.AddIncomingRoad(road)

	return road
}

func (r *Road) dx() float64 {
	return r.ToNode.X - r.FromNode.X
}

func (r *Road) dy() float64 {
	return r.ToNode.Y - r.FromNode.Y
}
