package main

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testRoute/router"
)

const (
	WIDTH  = 20
	HEIGHT = 10
)

func AddRoad(array []*router.Road, road *router.Road) []*router.Road {
	if road == nil {
		return array
	}

	return append(array, road)
}

func PrintNodes(nodes [][]*router.Node) {
	for _, nodeLine := range nodes {
		var str = make([][]string, 3)
		for i := 0; i < 3; i++ {
			str[i] = make([]string, 0)
		}

		for _, node := range nodeLine {
			if node == nil {
				for i := 0; i < 3; i++ {
					str[i] = append(str[i], "   ")
				}
				continue
			}

			for i, s := range node.RoadStrings() {
				str[i] = append(str[i], strings.Join(s, ""))
			}
		}

		for _, s := range str {
			fmt.Printf("%s\n", strings.Join(s, ""))
		}
	}
}

func GetRandomNode(nodes [][]*router.Node) *router.Node {
	var i = rand.IntN(len(nodes))
	var j = rand.IntN(len(nodes[i]))
	for nodes[i][j] == nil {
		i = rand.IntN(len(nodes))
		j = rand.IntN(len(nodes[i]))
	}

	return nodes[i][j]
}

func main() {
	var nodes = make([][]*router.Node, 0, HEIGHT)
	for i := 0; i < HEIGHT; i++ {
		var n = make([]*router.Node, 0, WIDTH)

		for j := 0; j < WIDTH; j++ {
			var node = &router.Node{ID: i*WIDTH + j, X: float64(j), Y: float64(i)}
			if rand.IntN(100) > 60 {
				node = nil
			}
			n = append(n, node)
		}

		nodes = append(nodes, n)
	}

	var roads = make([]*router.Road, 0, 4*2*(WIDTH-1)*(HEIGHT-1))
	for i := 0; i < len(nodes)-1; i++ {
		for j := 0; j < len(nodes[i])-1; j++ {
			roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i][j], nodes[i+1][j]))
			roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i][j], nodes[i][j+1]))
			roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i][j], nodes[i+1][j+1]))
			roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i+1][j], nodes[i][j+1]))

			roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i+1][j], nodes[i][j]))
			roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i][j+1], nodes[i][j]))
			roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i+1][j+1], nodes[i][j]))
			roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i][j+1], nodes[i+1][j]))
		}
	}
	for i := 0; i < len(nodes)-1; i++ {
		roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i][len(nodes[i])-1], nodes[i+1][len(nodes[i])-1]))
		roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i+1][len(nodes[i])-1], nodes[i][len(nodes[i])-1]))
	}
	for i := 0; i < len(nodes[len(nodes)-1])-1; i++ {
		roads = AddRoad(roads, router.NewRoad(len(roads), nodes[len(nodes)-1][i], nodes[len(nodes)-1][i+1]))
		roads = AddRoad(roads, router.NewRoad(len(roads), nodes[len(nodes)-1][i+1], nodes[len(nodes)-1][i]))
	}

	var from = GetRandomNode(nodes)
	var to = GetRandomNode(nodes)

	fmt.Println(from, to)

	for _, nAr := range nodes {
		for _, n := range nAr {
			if n != nil {
				n.SetOrients(from, to)
			}
		}
	}

	PrintNodes(nodes)

	var printer = func() {
		PrintNodes(nodes)
	}

	var l = router.NewRouter().FindRoute(from, to, &printer)

	fmt.Println("Length:", l)

	printer()
}
