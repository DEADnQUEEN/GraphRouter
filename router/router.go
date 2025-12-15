package router

import (
	"fmt"
	"testRoute/utils"
)

type Router struct {
	visitedRoads map[int]*Road
	loadedNodes  map[int]*Node

	from *Node
	to   *Node
}

func NewRouter() *Router {
	return &Router{
		visitedRoads: make(map[int]*Road),
		loadedNodes:  make(map[int]*Node),
	}
}

func (r *Router) FindRoute(from *Node, to *Node, printFunc *func()) float64 {
	r.to = to
	r.from = from

	r.loadedNodes[from.ID] = r.from
	r.loadedNodes[to.ID] = r.to

	r.from.SetOrients(r.from, r.to)
	r.to.SetOrients(r.from, r.to)

	var order = utils.OrderedList[*Road]{}

	for _, road := range from.upcomingRoads {
		if (*road).ToNode == r.to {
			return (*road).GetRoadLength()
		}

		order.AddInOrder(&(*road))
	}

	for order.GetLength() > 0 {
		road, err := order.GetFromOrder()
		if err != nil {
			panic(err)
		}

		(*road).SetVisit()
		r.visitedRoads[(*road).RoadID] = *road

		if (*road).ToNode == r.to {
			(*road).ToNode.SetRoute()

			fmt.Println(from.upcomingRoads)

			return (*road).ToNode.GetLengthToStart()
		}

		if printFunc != nil {
			(*printFunc)()
		}

		for _, nextRoad := range (*road).ToNode.upcomingRoads {
			var _, visited = r.visitedRoads[nextRoad.RoadID]
			if !visited {
				order.RemoveItem(&(nextRoad))
				order.AddInOrder(&(*nextRoad))
			}
		}

		order = *utils.Reorder(order)
	}

	panic("Unable to find route")
}
