package main

import (
	"fmt"
	"golang.org/x/term"
	"math/rand/v2"
	"os"
	"testRoute/router"
	"time"
)

var (
	WIDTH  int
	HEIGHT int
)

func AddRoad(array []*router.Road, road *router.Road) []*router.Road {
	if road == nil {
		return array
	}

	return append(array, road)
}

func PrintNodes(nodes [][]*router.Node) {
	for _, nodeLine := range nodes {
		var stringLines = make([][]string, 0, 3)
		for i := 0; i < 3; i++ {
			stringLines = append(stringLines, make([]string, 0, WIDTH*3))
		}

		for _, node := range nodeLine {
			if node == nil {
				for row := range stringLines {
					stringLines[row] = append(stringLines[row], "  \n  ")
					stringLines[row] = append(stringLines[row], "  \n  ")
					stringLines[row] = append(stringLines[row], "  \n  ")
				}
				continue
			}
			for row, roadString := range node.RoadStrings() {
				for _, road := range roadString {
					if road == nil {
						stringLines[row] = append(stringLines[row], "  \n  ")
					} else {
						stringLines[row] = append(stringLines[row], *road)
					}
				}
			}
		}
		for _, line := range stringLines {
			fmt.Println(router.Unite("\n", line))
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
	WIDTH, HEIGHT, err := term.GetSize(int(os.Stdin.Fd()))
	if err != nil {
		panic(err)
	}
	HEIGHT /= 6
	WIDTH /= 6
	var nodes = make([][]*router.Node, 0, HEIGHT)
	var nodeList = make([]*router.Node, 0, HEIGHT*WIDTH)
	for i := 0; i < HEIGHT; i++ {
		var n = make([]*router.Node, 0, WIDTH)

		for j := 0; j < WIDTH; j++ {
			var node = &router.Node{ID: i*WIDTH + j, X: float64(j), Y: float64(i)}
			if rand.IntN(100) > 80 {
				node = nil
			} else {
				nodeList = append(nodeList, node)
			}

			n = append(n, node)
		}

		nodes = append(nodes, n)
	}

	var _ = []*router.LightColor{
		router.NewColor("Green", router.Green, 10, true),
		router.NewColor("Yellow", router.Yellow, 2, false),
		router.NewColor("Red", router.Red, 15, false),
	}

	var roads = make([]*router.Road, 0, 4*2*(WIDTH-1)*(HEIGHT-1))
	for i := 0; i < len(nodes)-1; i++ {
		for j := 0; j < len(nodes[i])-1; j++ {
			roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i][j], nodes[i+1][j]))
			roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i][j], nodes[i][j+1]))
			//roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i][j], nodes[i+1][j+1]))
			//roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i+1][j], nodes[i][j+1]))

			roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i+1][j], nodes[i][j]))
			roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i][j+1], nodes[i][j]))
			//roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i+1][j+1], nodes[i][j]))
			//roads = AddRoad(roads, router.NewRoad(len(roads), nodes[i][j+1], nodes[i+1][j]))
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
	for _, node := range nodeList {
		(*node).SetLights()
	}

	for i := 0; i >= 0; i++ {

		PrintNodes(nodes)

		var start = time.Now()
		for _, node := range nodeList {
			node.Tick()
		}

		var diff = time.Second - time.Since(start)
		if diff < 0 {
			diff = 0
		}
		fmt.Printf("%d - %s\n\n", i, diff)
		time.Sleep(diff)
	}

	//var from = GetRandomNode(nodes)
	//var to = GetRandomNode(nodes)
	//
	//fmt.Println(from, to)
	//
	//for _, nAr := range nodes {
	//	for _, n := range nAr {
	//		if n != nil {
	//			n.SetOrients(from, to)
	//		}
	//	}
	//}

	for i, node := range nodes {
		fmt.Printf("%d, %s; ", i, node)
	}
	fmt.Println()

	PrintNodes(nodes)

	//var printer = func() {
	//	PrintNodes(nodes)
	//}
	//
	//var l = router.NewRouter().FindRoute(from, to, &printer)
	//
	//fmt.Println("Length:", l)
	//
	//printer()
}
