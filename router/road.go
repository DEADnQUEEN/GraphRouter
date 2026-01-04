package router

import (
	"fmt"
	"testRoute/utils"
	"time"
)

type Road struct {
	RoadID   int
	FromNode *Node
	ToNode   *Node

	visited bool
	isRoute bool

	weight float64
	cached bool

	carQueue utils.Queue[*Car]
	light    *RoadLight
}

func (r *Road) Tick() {
	if r.light != nil {
		r.light.Tick()

		if !r.light.CanMove() {
			return
		}
	}

	car, ok := r.carQueue.Dequeue()
	if !ok {
		return
	}

	(*car).MoveToRoad(r.ToNode.upcomingRoads)
}

func (r *Road) GetStringState() string {
	return fmt.Sprintf("%d", r.carQueue.Count())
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

func (r *Road) ToString() string {
	var route = fmt.Sprintf("%d", r.carQueue.Count())

	if r.light == nil {
		var dx = int(r.dx()) + 1
		var dy = int(r.dy()) + 1

		route = "x"

		if dy == 1 {
			route = "-"
		} else if dx == 1 {
			route = "|"
		}

		return Gray + route + Reset
	}

	return r.light.GetColor() + route + Reset
}

func (r *Road) String() string {
	if r.light == nil {
		var dx = int(r.dx()) + 1
		var dy = int(r.dy()) + 1

		var route = "xx"

		if dy == 1 {
			route = "--"
		} else if dx == 1 {
			route = "||"
		}

		route = fmt.Sprintf("%s%s%s", Gray, route, Reset)

		return fmt.Sprintf("%s\n%s", route, route)
	}

	return fmt.Sprintf("%s%2d\n%2d%s", r.light.GetColor(), r.light.GetRemainTime()/time.Millisecond, r.carQueue.Count(), Reset)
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
